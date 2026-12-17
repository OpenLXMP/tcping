VERSION ?= 1.0.0
LDFLAGS := -s -w -X main.version=$(VERSION)
OUT := bin
export CGO_ENABLED=0

.PHONY: all build test release clean

all: build

build:
	mkdir -p $(OUT)
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping .

test:
	go test ./...
	go vet ./...

release:
	mkdir -p $(OUT)
	GOOS=linux   GOARCH=amd64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-linux-amd64 .
	GOOS=linux   GOARCH=arm64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-linux-arm64 .
	GOOS=linux   GOARCH=386     go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-linux-386 .
	GOOS=linux   GOARCH=arm     go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-linux-arm .
	GOOS=linux   GOARCH=loong64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-linux-loong64 .
	GOOS=windows GOARCH=amd64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-windows-amd64.exe .
	GOOS=windows GOARCH=arm64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-windows-arm64.exe .
	GOOS=windows GOARCH=386     go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-windows-386.exe .
	GOOS=darwin  GOARCH=amd64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64   go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/tcping-darwin-arm64 .

clean:
	rm -rf $(OUT)
