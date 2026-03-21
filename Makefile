BINARY=humancli
VERSION=0.1.0
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

.PHONY: build install clean

build:
	go build $(LDFLAGS) -o $(BINARY) ./cmd/humancli

install:
	go install $(LDFLAGS) ./cmd/humancli

# cross-compile para os três sistemas
release:
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o dist/humancli-linux-amd64   ./cmd/humancli
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o dist/humancli-darwin-amd64  ./cmd/humancli
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o dist/humancli-darwin-arm64  ./cmd/humancli
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/humancli-windows-amd64.exe ./cmd/humancli

clean:
	rm -f $(BINARY)
	rm -rf dist/
