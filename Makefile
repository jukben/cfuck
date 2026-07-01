BINARY := cfuck
PREFIX ?= /usr/local

.PHONY: build test install clean
build:
	go build -ldflags "-s -w" -o bin/$(BINARY) .

test:
	go test ./...

install: build
	install -m 0755 bin/$(BINARY) $(PREFIX)/bin/$(BINARY)

clean:
	rm -rf bin
