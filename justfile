set shell := ["bash", "-uc"]

# BoomBoomPaste (Drop. Fix. Paste) task runner

default:
    @just --list

# Check mise toolchain and Windows runtime prerequisites
doctor:
    #!/usr/bin/env bash
    ok() { printf "  \033[32mok\033[0m    %s\n" "$1"; }
    no() { printf "  \033[31mFAIL\033[0m  %s\n" "$1"; }
    echo "Toolchain:"
    command -v go >/dev/null && ok "Go $(go version | awk '{print $3}')" || no "Go"
    command -v just >/dev/null && ok "just $(just --version | awk '{print $2}')" || no "just"
    command -v mise >/dev/null && ok "mise $(mise --version | awk '{print $1}')" || no "mise"
    echo "Assets:"
    [ -f assets/upscayl/upscayl-bin.exe ] && ok "upscayl-bin.exe present" || no "upscayl-bin.exe missing"
    [ -f assets/models/upscayl-lite-4x.bin ] && ok "upscayl-lite-4x model present" || no "upscayl-lite-4x model missing"
    echo "Build:"
    [ -f dist/BoomBoomPaste.exe ] && ok "dist/BoomBoomPaste.exe built" || echo "  info  Not built yet (run: just build)"

# Run unit tests
test:
    go test -count=1 -v ./...

# Compile and run Windows 11 integration tests (GPU Upscayl + clipboard + pipeline)
win-test:
    #!/usr/bin/env bash
    set -euo pipefail
    win_tmp=$(cmd.exe /c "echo %TEMP%" 2>/dev/null | tr -d '\r' | tail -n 1)
    wsl_tmp=$(wslpath -u "$win_tmp")
    GOOS=windows GOARCH=amd64 go test -c -o "$wsl_tmp/bbp_clip_test.exe" ./internal/clipboard
    GOOS=windows GOARCH=amd64 go test -c -o "$wsl_tmp/bbp_pipe_test.exe" ./internal/pipeline
    GOOS=windows GOARCH=amd64 go test -c -o "$wsl_tmp/bbp_upscayl_test.exe" ./internal/upscayl
    trap 'rm -f "$wsl_tmp"/bbp_*_test.exe' EXIT
    "$wsl_tmp/bbp_clip_test.exe" -test.v
    "$wsl_tmp/bbp_pipe_test.exe" -test.v
    "$wsl_tmp/bbp_upscayl_test.exe" -test.v

# Build native Windows 11 BoomBoomPaste.exe
build:
    mkdir -p dist
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/BoomBoomPaste.exe ./cmd/boomboompaste
    ls -lh dist/BoomBoomPaste.exe

# Install to %LOCALAPPDATA%\BoomBoomPaste and launch on Windows 11
run: build
    #!/usr/bin/env bash
    set -euo pipefail
    win_local=$(cmd.exe /c "echo %LOCALAPPDATA%" 2>/dev/null | tr -d '\r' | tail -n 1)
    wsl_dir="$(wslpath -u "$win_local")/BoomBoomPaste"
    mkdir -p "$wsl_dir"
    cp dist/BoomBoomPaste.exe "$wsl_dir/BoomBoomPaste.exe"
    powershell.exe -NoProfile -Command "Start-Process '$win_local\\BoomBoomPaste\\BoomBoomPaste.exe'" >/dev/null 2>&1

# Remove build output
clean:
    rm -rf dist
