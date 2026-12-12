# Sizzie

Drop. Fix. Paste

Local desktop image utility for Windows 11 built with Go, WebView2, and Upscayl (Real-ESRGAN NCNN Vulkan).

## What it does

- Accepts dropped files, file picker selections, or clipboard images (`Ctrl+V` screenshots or copied files).
- Parses one-line rules such as `200x230 20-50kb jpg`, `140x60 10-20kb jpg`, `512x512 <=200kb webp`, or presets like `passport`.
- Runs `upscayl-bin.exe` locally on your GPU first when an image needs enlargement or sharpening, then crops, downsamples with Catmull-Rom, and targets the requested KB range.
- Verifies output dimensions, file size, and format, and copies the finished file (`CF_HDROP`) to your Windows clipboard so you can paste directly into upload forms.

## Build from WSL Ubuntu

```bash
just doctor
just test
just build
```

Output binary: `dist/Sizzie.exe`

## Launch on Windows 11

```bash
just run
```

This copies `dist/Sizzie.exe` into `%LOCALAPPDATA%\Sizzie\` and launches it on Windows 11. You can also run `just win-test` to verify Windows clipboard and GPU Upscayl execution directly.

## Web UI

```bash
just web-install
just web-dev
```

Uses `pnpm` (managed via `.mise.toml`). Other tasks: `just web-build`, `just web-lint`, `just web-preview`.

## Dodo Payments sandbox

Create a Pro subscription product in Dodo Payments test mode with a yearly payment frequency and a subscription period longer than one year (the default 20-year period is suitable). Also create a separate one-time Pro Lifetime product. Copy `.env.example` to `.env` and fill in your test API key and product IDs. The `.env` file is gitignored; use your own test key and never commit it:

```bash
mise exec -- just run
```

The `just` runner loads `.env` and launches the installed app with those settings. Sign in to Sizzie, open **Settings → Billing**, and choose either plan. Dodo redirects back to the app's local loopback server (`127.0.0.1`); Sizzie verifies the checkout payment and, for annual Pro, confirms the active subscription is billed yearly before activation. This verifies initial test-mode purchases only. Renewal, cancellation, and failed-renewal access must be synchronized by a hosted backend receiving signed Dodo webhooks; live payments remain disabled in the desktop app. No public domain or inbound webhook is needed for local test purchases.

## Extra Upscayl Models

`upscayl-lite-4x` is embedded inside `Sizzie.exe`. To add extra NCNN models (such as `upscayl-standard-4x` or `ultrasharp-4x`), place `.bin` and `.param` files in a `models` folder next to `Sizzie.exe` or inside `%LOCALAPPDATA%\Sizzie\runtime\models\`.
