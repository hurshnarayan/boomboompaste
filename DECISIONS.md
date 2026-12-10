# DECISIONS.md

Important choices and why. Append new entries at the bottom; don't rewrite
old ones — if a decision is reversed, log the reversal with its reason.

## App renamed to Sizzie; repo/module stay `boomboompaste`

Commit `491bca8` ("chore: rename app to Sizzie throughout"). Product, binary,
and app bundle are Sizzie; Go module and repo name kept for continuity.

## Embedded vanilla-JS UI for the desktop app, not a JS framework

`internal/ui/` (index.html, styles.css, app.js, fonts, components) is
embedded into the binary via `go:embed` and bridged by the Go backend
(`internal/app`: local HTTP server + JS eval). Keeps the desktop app
lightweight, offline, and build-free. The React app in `web/` is only the
marketing site.

## External Upscayl binary for AI upscaling

Real-ESRGAN NCNN Vulkan runs as a separate GPU process
(`assets/upscayl/upscayl-bin[.exe]`). Avoids bundling a GPU runtime in Go;
users can drop extra models (`.bin`/`.param`) next to the binary or in
`%LOCALAPPDATA%\Sizzie\runtime\models\`. `upscayl-lite-4x` is embedded.

## One-line rule DSL instead of config forms

`200x230 20-50kb jpg`, `512x512 <=200kb webp`, presets like `passport` —
parsed in `internal/rules`, validated live in the UI. Faster to type than
filling forms and easy to verify.

## Local-first: no cloud, no network dependency

All processing happens on-device. Account/billing/plans
(`internal/app/account.go`) are local demo state: sign-in uses a 6-digit
email challenge generated and stored locally, with demo plan/invoice data.
Any future real auth/billing must be discussed first (SAFETY RULES).

## Platform split by build-tag filename suffix

`_windows.go` / `_darwin.go` / `_other.go` / `_stub.go` for clipboard,
window, face restore, bg remove, process handling. Each OS compiles only
what it needs; no cgo runtime switching.

## `just` + `mise` for tooling

`just` runs all tasks (doctor/test/build/install/run/win-test/web-*);
`mise` (.mise.toml) pins Go/Node/pnpm. Windows builds and integration tests
are driven from WSL/PowerShell interop.

## UI motion direction: calm, not bouncy

Recent commits (`9911956`, `ccb901c`, `5a5b9d9`) deliberately replaced
bounce/shake/glitter effects with calm ripple, follow-through, and neutral
"ocean glass" styling. Keep new UI motion in that register.