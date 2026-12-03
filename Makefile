VERSION=1.0.0

build:
	go mod vendor
	rm -f customize/MailHog-UI/assets/assets.go
	make -C customize/MailHog-UI/ bindata
	cp customize/MailHog-UI/assets/assets.go vendor/github.com/mailhog/MailHog-UI/assets/assets.go
	cp customize/MailHog-UI/web/web.go vendor/github.com/mailhog/MailHog-UI/web/web.go
	cp customize/MailHog-Server/config/config.go vendor/github.com/mailhog/MailHog-Server/config/config.go
	cp customize/data/message.go vendor/github.com/mailhog/data/message.go
	cp customize/data/summary.go vendor/github.com/mailhog/data/summary.go
	cp customize/MailHog-Server/api/v2.go vendor/github.com/mailhog/MailHog-Server/api/v2.go
	cp customize/storage/maildir.go vendor/github.com/mailhog/storage/maildir.go
	cp customize/storage/memory.go vendor/github.com/mailhog/storage/memory.go
	cp customize/storage/searchtext.go vendor/github.com/mailhog/storage/searchtext.go
	go build -o MailTrap
	