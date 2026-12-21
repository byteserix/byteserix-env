BINARY := serixenv
INSTALL_DIR := $(HOME)/.local/bin

.PHONY: build test test-race vet install clean

build:
	go build -ldflags "-s -w" -o bin/$(BINARY) ./cmd/serixenv

test:
	go test -v ./...

test-race:
	go test -v -race ./...

vet:
	go vet ./...

install: build
	mkdir -p $(INSTALL_DIR)
	cp bin/$(BINARY) $(INSTALL_DIR)/$(BINARY)

clean:
	rm -rf bin
