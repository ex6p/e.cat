BINARY := e.cat
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)

.PHONY: all build clean install logo

all: build

build: logo
	go build -trimpath -ldflags="-s -w -X main.commit=$(COMMIT)" -o $(BINARY) ./cmd/e.cat

clean:
	rm -f $(BINARY)

logo:
	bash logo > internal/logo/logo.txt

install: build
	install -Dm755 $(BINARY) /usr/local/bin/$(BINARY)