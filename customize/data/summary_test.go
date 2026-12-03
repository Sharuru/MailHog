package data

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSummarizeOmitsBodiesAndKeepsListFields(t *testing.T) {
	const bodyMarker = "BODY-MARKER-not-in-headers"
	const partMarker = "PART-MARKER-not-in-headers"
	created := time.Date(2026, 12, 3, 8, 8, 9, 0, time.UTC)
	original := Message{
		ID: "abc@MailTrap.Internal",
		From: &Path{
			Relays:  []string{"relay"},
			Mailbox: "from",
			Domain:  "example.com",
		},
		To: []*Path{{Mailbox: "to", Domain: "example.com"}},
		Content: &Content{
			Headers: map[string][]string{
				"Subject":                   {"列表体积"},
				"From":                      {"发件人 <from@example.com>"},
				"To":                        {"收件人 <to@example.com>"},
				"Cc":                        {"抄送 <cc@example.com>"},
				"Date":                      {"Thu, 03 Dec 2026 16:08:09 +0800"},
				"DKIM-Signature":            {strings.Repeat("x", 4000)},
				"Content-Type":              {"text/html; charset=utf-8"},
				"Content-Transfer-Encoding": {"8bit"},
			},
			Body: strings.Repeat(bodyMarker+" <b>你好</b> ", 80),
			Size: 999,
		},
		Created: created,
		MIME: &MIMEBody{Parts: []*Content{
			{Headers: map[string][]string{"Content-Type": {"text/plain"}}, Body: partMarker, Size: len(partMarker)},
		}},
		Raw: &SMTPMessage{
			From: "from@example.com",
			To:   []string{"to@example.com", "cc@example.com", "hidden@example.com"},
			Data: "raw-" + bodyMarker + " 😀",
			Helo: "client",
		},
	}

	summary := SummarizeMessage(original)
	if original.Content.Body == "" || original.Raw.Data == "" || original.MIME.Parts[0].Body != partMarker {
		t.Fatal("summarize mutated the stored message")
	}
	if summary.Content.Headers["DKIM-Signature"] != nil || summary.Content.Headers["Content-Type"] != nil || summary.Content.Headers["Date"] != nil {
		t.Fatalf("list headers = %#v", summary.Content.Headers)
	}
	if summary.Content.Headers["Subject"][0] != "列表体积" {
		t.Fatalf("subject = %#v", summary.Content.Headers["Subject"])
	}
	if summary.Content.Headers["Cc"][0] != "抄送 <cc@example.com>" {
		t.Fatalf("cc = %#v", summary.Content.Headers["Cc"])
	}
	if got, want := summary.Raw.To, []string{"to@example.com", "cc@example.com", "hidden@example.com"}; len(got) != len(want) {
		t.Fatalf("envelope = %#v", got)
	}
	if summary.From.Mailbox != "from" || summary.From.Relays[0] != "relay" {
		t.Fatalf("from = %#v", summary.From)
	}
	if !summary.Created.Equal(created) {
		t.Fatalf("created = %s", summary.Created)
	}
	// "raw-"+marker+" 😀": the emoji is one rune and two UTF-16 code units.
	wantSize := jsStringLength(original.Raw.Data)
	if summary.Content.Size != wantSize {
		t.Fatalf("size = %d, want js length %d (go bytes %d)", summary.Content.Size, wantSize, len(original.Raw.Data))
	}
	if summary.Content.Size == len(original.Raw.Data) {
		t.Fatal("size matched Go byte length; emoji should make UTF-16 length differ")
	}

	encoded, err := json.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, forbidden := range []string{bodyMarker, partMarker, "DKIM-Signature", "text/html", `"Body"`, `"MIME"`, `"Data"`, `"Helo"`} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("summary JSON contains %q\n%s", forbidden, text)
		}
	}
	if len(encoded) > 2000 {
		t.Fatalf("summary is %d bytes, want a short row", len(encoded))
	}

	// Header slices are copies.
	summary.Content.Headers["Subject"][0] = "changed"
	if original.Content.Headers["Subject"][0] != "列表体积" {
		t.Fatal("header slice was aliased")
	}
}

func TestSummarizeMessagesOrderAndEmpty(t *testing.T) {
	messages := []Message{
		{ID: "a", Raw: &SMTPMessage{Data: "你好"}},
		{ID: "b"},
	}
	out := SummarizeMessages(messages)
	if len(out) != 2 || out[0].ID != "a" || out[1].ID != "b" {
		t.Fatalf("summaries = %#v", out)
	}
	if out[0].Content.Size != 2 {
		t.Fatalf("size of 你好 = %d, want 2", out[0].Content.Size)
	}
	if out[1].Content.Size != 0 || out[1].From != nil {
		t.Fatalf("empty summary = %#v", out[1])
	}
	if out[1].Raw.To == nil || len(out[1].Raw.To) != 0 {
		t.Fatalf("empty envelope = %#v", out[1].Raw.To)
	}
	if out[1].Content.Headers == nil {
		t.Fatal("headers map is nil")
	}
}

func TestSummaryMuchSmallerThanFullMessage(t *testing.T) {
	body := strings.Repeat("<div>标签 &amp; 你好</div>\n", 800)
	msg := Message{
		ID:      "big@host",
		From:    &Path{Mailbox: "a", Domain: "b"},
		Created: time.Now(),
		Content: &Content{
			Headers: map[string][]string{
				"Subject": {"s"},
				"From":    {"a <a@b>"},
				"To":      {"t <t@b>"},
			},
			Body: body,
			Size: len(body),
		},
		Raw: &SMTPMessage{From: "a@b", To: []string{"t@b"}, Data: body},
	}
	full, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	short, err := json.Marshal(SummarizeMessage(msg))
	if err != nil {
		t.Fatal(err)
	}
	if len(short) >= len(full)/10 {
		t.Fatalf("summary %d bytes is not much smaller than full %d bytes", len(short), len(full))
	}
	if !strings.Contains(string(full), "标签") || strings.Contains(string(short), "标签") {
		t.Fatal("body text should exist only on the full message")
	}
}
