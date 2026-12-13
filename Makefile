.PHONY: server web build-linux

server:
	cd server && go run .

web:
	cd web && pnpm dev

build-linux:
	cd server && GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o ../bin/suricata-console-linux-amd64 .

build-web:
	cd web && pnpm build
