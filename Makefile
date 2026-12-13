VERSION ?= $(shell cat VERSION 2>/dev/null || echo 0.1.0)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS  = -s -w -X main.Version=$(VERSION) -X main.Commit=$(COMMIT)

.PHONY: server web build-linux build-web release-assets

server:
	cd server && go run .

web:
	cd web && pnpm dev

build-linux:
	cd server && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -ldflags "$(LDFLAGS)" -o ../bin/suricata-console-linux-amd64 .

build-darwin:
	cd server && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -mod=vendor -ldflags "$(LDFLAGS)" -o ../bin/suricata-console-darwin-arm64 .

build-web:
	cd web && pnpm build

release-assets: build-linux build-web
	mkdir -p dist-release
	cp bin/suricata-console-linux-amd64 dist-release/suricata-console-linux-amd64
	chmod +x dist-release/suricata-console-linux-amd64
	COPYFILE_DISABLE=1 tar -czf dist-release/suricata-console-web-$(VERSION).tar.gz -C web/dist .
	cd dist-release && shasum -a 256 suricata-console-linux-amd64 suricata-console-web-$(VERSION).tar.gz > SHA256SUMS
	@echo "VERSION=$(VERSION)"
	@ls -lh dist-release/
