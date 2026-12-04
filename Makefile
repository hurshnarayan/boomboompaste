BINARY := BoomBoomPaste.exe
BUILD_DIR := dist

.PHONY: all build test vet clean

all: test build

build:
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o $(BUILD_DIR)/$(BINARY) ./cmd/boomboompaste
	@ls -lh $(BUILD_DIR)/$(BINARY)

test:
	go test -v ./...

vet:
	go vet ./...
	GOOS=windows GOARCH=amd64 go vet ./...

clean:
	rm -rf $(BUILD_DIR)
