VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X github.com/edwardsung/shipwright/daemon/handlers.Version=$(VERSION)"

.PHONY: all build shipwright shipwrightd linux clean install

all: build

build: shipwright shipwrightd

shipwright:
	go build $(LDFLAGS) -o bin/shipwright ./cmd/shipwright

shipwrightd:
	go build $(LDFLAGS) -o bin/shipwrightd ./cmd/shipwrightd

linux:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/shipwright-linux ./cmd/shipwright
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/shipwrightd-linux ./cmd/shipwrightd

clean:
	rm -rf bin/

install: build
	install -m 755 bin/shipwright /usr/local/bin/
	install -m 755 bin/shipwrightd /usr/local/bin/

test:
	go test ./...

lint:
	golangci-lint run ./...

.PHONY: fmt
fmt:
	gofmt -s -w .
