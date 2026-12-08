.SILENT:
.PHONY: start connect

start:
	air start

connect:
	go run ./cmd/broadcast-server connect
