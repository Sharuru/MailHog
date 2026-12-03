package data

import (
	"strings"
	"time"
)

// MessageSummary is one row of GET /api/v2/messages.
// The inbox list renders the subject, participants, time, and size.
// Raw SMTP data, the content body, and MIME part bodies stay on the
// stored message and are returned by GET /api/v1/messages/{id}.
// Search still reads those stored bodies; it does not use this payload.
type MessageSummary struct {
	ID      MessageID
	From    *Path
	Created time.Time
	Content SummaryContent
	Raw     SummaryEnvelope
}

// SummaryContent keeps the headers the list row prints, plus Size.
// Size is the JavaScript length of Raw.Data (UTF-16 code units). That is
// the number fileSize(message.Raw.Data.length) showed before the body was
// removed from the list response. It is not the Go byte length.
type SummaryContent struct {
	Headers map[string][]string
	Size    int
}

// SummaryEnvelope keeps SMTP recipients so the row can still tell BCC
// (envelope recipients that are not in To or Cc) apart from the headers.
// Data, Helo, and the envelope sender are not included.
type SummaryEnvelope struct {
	To []string
}

// SummarizeMessages returns list rows in the same order as messages.
func SummarizeMessages(messages []Message) []MessageSummary {
	out := make([]MessageSummary, len(messages))
	for i := range messages {
		out[i] = SummarizeMessage(messages[i])
	}
	return out
}

// SummarizeMessage copies the fields the inbox row reads.
// It does not modify m, so stored mail and search keep the full body.
func SummarizeMessage(m Message) MessageSummary {
	return MessageSummary{
		ID:      m.ID,
		From:    clonePath(m.From),
		Created: m.Created,
		Content: SummaryContent{
			Headers: listHeaders(m.Content),
			Size:    listSize(m),
		},
		Raw: SummaryEnvelope{
			To: listEnvelope(m.Raw),
		},
	}
}

func clonePath(p *Path) *Path {
	if p == nil {
		return nil
	}
	cp := *p
	if p.Relays != nil {
		cp.Relays = append([]string(nil), p.Relays...)
	}
	return &cp
}

func listHeaders(content *Content) map[string][]string {
	out := make(map[string][]string)
	if content == nil || content.Headers == nil {
		return out
	}
	for key, values := range content.Headers {
		if !listHeader(key) {
			continue
		}
		out[key] = append([]string(nil), values...)
	}
	return out
}

func listHeader(key string) bool {
	switch strings.ToLower(key) {
	case "subject", "from", "to", "cc":
		return true
	default:
		return false
	}
}

func listEnvelope(raw *SMTPMessage) []string {
	if raw == nil || len(raw.To) == 0 {
		return []string{}
	}
	return append([]string(nil), raw.To...)
}

func listSize(m Message) int {
	if m.Raw != nil {
		return jsStringLength(m.Raw.Data)
	}
	if m.Content != nil {
		return m.Content.Size
	}
	return 0
}

// jsStringLength is the length JavaScript reports for s after JSON decoding.
// A code point above U+FFFF becomes a surrogate pair.
func jsStringLength(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r > 0xFFFF {
			n++
		}
	}
	return n
}
