BINARY_NAME=with
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

.PHONY: build install uninstall clean test

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY_NAME) .

install: build
	install -m 755 $(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)

uninstall:
	rm -f /usr/local/bin/$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/

test:
	go test -v ./...
