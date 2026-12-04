set shell := ["bash", "-uc"]

# BoomBoomPaste (Drop. Fix. Paste) task runner

default:
    @just --list

# Check mise toolchain and runtime prerequisites
doctor:
    #!/usr/bin/env bash
    ok() { printf "  \033[32mok\033[0m    %s\n" "$1"; }
    no() { printf "  \033[31mFAIL\033[0m  %s\n" "$1"; }
    echo "Toolchain:"
    command -v go >/dev/null && ok "Go $(go version | awk '{print $3}')" || no "Go"
    command -v just >/dev/null && ok "just $(just --version | awk '{print $2}')" || no "just"
    command -v mise >/dev/null && ok "mise $(mise --version | awk '{print $1}')" || no "mise"
    command -v node >/dev/null && ok "Node $(node -v)" || no "Node"
    command -v pnpm >/dev/null && ok "pnpm $(pnpm --version)" || no "pnpm"
    echo "Assets:"
    if [ "$(uname -s)" = "Darwin" ]; then
        [ -x assets/upscayl/upscayl-bin ] && ok "upscayl-bin (macOS) present" || no "upscayl-bin (macOS) missing"
    else
        [ -f assets/upscayl/upscayl-bin.exe ] && ok "upscayl-bin.exe present" || no "upscayl-bin.exe missing"
    fi
    [ -f assets/models/upscayl-lite-4x.bin ] && ok "upscayl-lite-4x model present" || no "upscayl-lite-4x model missing"
    echo "Build:"
    if [ "$(uname -s)" = "Darwin" ]; then
        [ -d dist/BoomBoomPaste.app ] && ok "dist/BoomBoomPaste.app built" || echo "  info  Not built yet (run: just build)"
    else
        [ -f dist/BoomBoomPaste.exe ] && ok "dist/BoomBoomPaste.exe built" || echo "  info  Not built yet (run: just build)"
    fi

# Run unit and platform tests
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

# Build native BoomBoomPaste app for the current OS (macOS .app or Windows .exe)
build:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ "$(uname -s)" = "Darwin" ]; then
        just mac-build
    else
        just win-build
    fi

# Build native macOS BoomBoomPaste.app bundle
mac-build:
    #!/usr/bin/env bash
    set -euo pipefail
    app_dir="dist/BoomBoomPaste.app"
    rm -rf "$app_dir"
    mkdir -p "$app_dir/Contents/MacOS" "$app_dir/Contents/Resources"
    go build -trimpath -ldflags="-s -w" -o "$app_dir/Contents/MacOS/BoomBoomPaste" ./cmd/boomboompaste
    cp assets/AppIcon.icns "$app_dir/Contents/Resources/AppIcon.icns"
    cat > "$app_dir/Contents/Info.plist" <<'PLIST'
    <?xml version="1.0" encoding="UTF-8"?>
    <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
    <plist version="1.0">
    <dict>
        <key>CFBundleDevelopmentRegion</key>
        <string>en</string>
        <key>CFBundleDisplayName</key>
        <string>BoomBoomPaste</string>
        <key>CFBundleExecutable</key>
        <string>BoomBoomPaste</string>
        <key>CFBundleIconFile</key>
        <string>AppIcon</string>
        <key>CFBundleIdentifier</key>
        <string>com.boomboompaste.app</string>
        <key>CFBundleInfoDictionaryVersion</key>
        <string>6.0</string>
        <key>CFBundleName</key>
        <string>BoomBoomPaste</string>
        <key>CFBundlePackageType</key>
        <string>APPL</string>
        <key>CFBundleShortVersionString</key>
        <string>1.0.0</string>
        <key>CFBundleVersion</key>
        <string>1</string>
        <key>LSMinimumSystemVersion</key>
        <string>12.0</string>
        <key>NSHighResolutionCapable</key>
        <true/>
        <key>NSAppTransportSecurity</key>
        <dict>
            <key>NSAllowsLocalNetworking</key>
            <true/>
        </dict>
    </dict>
    </plist>
    PLIST
    codesign --force --deep --sign - "$app_dir"
    ls -lh "$app_dir/Contents/MacOS/BoomBoomPaste"

# Build native Windows 11 BoomBoomPaste.exe
win-build:
    mkdir -p dist
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/BoomBoomPaste.exe ./cmd/boomboompaste
    ls -lh dist/BoomBoomPaste.exe

# Install BoomBoomPaste onto the system
install: build
    #!/usr/bin/env bash
    set -euo pipefail
    if [ "$(uname -s)" = "Darwin" ]; then
        target_dir="/Applications"
        if [ ! -w "$target_dir" ]; then
            target_dir="$HOME/Applications"
            mkdir -p "$target_dir"
        fi
        rm -rf "$target_dir/BoomBoomPaste.app"
        cp -R "dist/BoomBoomPaste.app" "$target_dir/BoomBoomPaste.app"
        echo "Installed: $target_dir/BoomBoomPaste.app"
    else
        win_local=$(cmd.exe /c "echo %LOCALAPPDATA%" 2>/dev/null | tr -d '\r' | tail -n 1)
        wsl_dir="$(wslpath -u "$win_local")/BoomBoomPaste"
        mkdir -p "$wsl_dir"
        cp dist/BoomBoomPaste.exe "$wsl_dir/BoomBoomPaste.exe"
        echo "Installed: $wsl_dir/BoomBoomPaste.exe"
    fi

# Install and launch BoomBoomPaste
run: install
    #!/usr/bin/env bash
    set -euo pipefail
    if [ "$(uname -s)" = "Darwin" ]; then
        if [ -d "/Applications/BoomBoomPaste.app" ]; then
            open -a "/Applications/BoomBoomPaste.app"
        else
            open -a "$HOME/Applications/BoomBoomPaste.app"
        fi
    else
        win_local=$(cmd.exe /c "echo %LOCALAPPDATA%" 2>/dev/null | tr -d '\r' | tail -n 1)
        powershell.exe -NoProfile -Command "Start-Process '$win_local\\BoomBoomPaste\\BoomBoomPaste.exe'" >/dev/null 2>&1
    fi

# Install web UI dependencies with pnpm
web-install:
    pnpm --dir web install

# Run React/Vite web UI dev server with pnpm
web-dev:
    pnpm --dir web dev

# Build React/Vite web UI with pnpm
web-build:
    pnpm --dir web build

# Lint React/Vite web UI with pnpm
web-lint:
    pnpm --dir web lint

# Preview built React/Vite web UI with pnpm
web-preview:
    pnpm --dir web preview

# Remove build output
clean:
    rm -rf dist web/dist
