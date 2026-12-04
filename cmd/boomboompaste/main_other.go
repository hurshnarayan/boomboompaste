//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "BoomBoomPaste GUI targets Windows 11. Build with: GOOS=windows GOARCH=amd64 go build ./cmd/boomboompaste")
	os.Exit(1)
}
