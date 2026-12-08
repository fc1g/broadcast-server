.SILENT:
.PHONY: start connect test

start:
	air start

connect:
	go run ./cmd/broadcast-server connect

test:
	go test ./...
