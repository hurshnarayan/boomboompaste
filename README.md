# BoomBoomPaste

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

Output binary: `dist/BoomBoomPaste.exe`

## Launch on Windows 11

```bash
just run
```

This copies `dist/BoomBoomPaste.exe` into `%LOCALAPPDATA%\BoomBoomPaste\` and launches it on Windows 11. You can also run `just win-test` to verify Windows clipboard and GPU Upscayl execution directly.

## Extra Upscayl Models

`ultrasharp-4x` (the default) and `upscayl-lite-4x` are embedded inside `BoomBoomPaste.exe`. 4x-UltraSharp by Kim2091 is licensed CC BY-NC-SA 4.0, so it is non-commercial only (see `assets/models/ULTRASHARP-LICENSE.md`). To add extra NCNN models (such as `upscayl-standard-4x` or `remacri-4x`), place `.bin` and `.param` files in a `models` folder next to `BoomBoomPaste.exe` or inside `%LOCALAPPDATA%\BoomBoomPaste\runtime\models\`.
