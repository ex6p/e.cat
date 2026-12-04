BINARY := e.cat
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)

.PHONY: all build clean install

all: build

build:
	go build -trimpath -ldflags="-s -w -X main.commit=$(COMMIT)" -o $(BINARY) ./cmd/e.cat

clean:
	rm -f $(BINARY)

install: build
	install -Dm755 $(BINARY) /usr/local/bin/$(BINARY)