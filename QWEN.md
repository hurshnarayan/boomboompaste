# QWEN.md — Sizzie (repo: boomboompaste)

Local desktop image utility: "Drop. Fix. Paste." Accepts an image (drop,
picker, or clipboard), applies a one-line rule (`200x230 20-50kb jpg`) or a
preset like `passport`, enhances via Upscayl GPU upscaling when needed,
crops/resizes/compresses to the target, verifies dimensions/size/format, and
copies the result to the clipboard. Everything runs locally; no cloud.

## Stack

- Go 1.27 (module `boomboompaste`); binary/app named **Sizzie**
- App UI: vanilla HTML/CSS/JS embedded from `internal/ui/` (no build step),
  shown in a native window (WebView2 on Windows, native on macOS)
- `web/`: separate React 19 + Vite 8 **marketing site** (pnpm, oxlint) — NOT
  the app UI
- GPU upscaling: external Upscayl binary (Real-ESRGAN NCNN Vulkan) in
  `assets/upscayl/`; `upscayl-lite-4x` model embedded in the binary
- Toolchain: `mise` (.mise.toml); tasks: `just` (justfile)

## Key folders

- `cmd/boomboompaste/` — entrypoint, per-OS main files
- `internal/app/` — glue: JS/HTTP bridge, bootstrap, batch, account/billing/
  settings (local demo state)
- `internal/pipeline/` — image processing: crop, resize, KB-target
  compression, bg remove, face restore, EXIF, A4 stitch, JPEG 4:4:4
- `internal/rules/` — one-line rule parser + presets
- `internal/upscayl/` — runs the Upscayl binary, model discovery
- `internal/clipboard/`, `internal/winui/`, `internal/ui/` — platform + UI
- `assets/` — icon, models, upscayl binary; `dist/` — build output (gitignored)

## Commands

- `just doctor` — check toolchain + assets
- `just test` — unit/platform tests (`go test -count=1 -v ./...`)
- `just build` — native build (macOS `dist/Sizzie.app`, Windows `dist/Sizzie.exe`)
- `just install` / `just run` — install and launch
- `just win-test` — Windows integration tests from WSL (clipboard, pipeline, upscayl)
- `just web-dev` / `web-build` / `web-lint` / `web-preview` — marketing site
- `just clean` — remove dist + web/dist

## Conventions

- Platform code split by filename suffix: `_windows.go`, `_darwin.go`,
  `_other.go` — keep it that way for new OS-specific code.
- Verify with `just test`; run `just build` when UI/assets change.

## Git rules

See `AGENTS.md` for the single source of truth on commits, branch usage,
remote operations, and destructive Git commands. Keep related iterations of
one feature set on the same branch; use a different branch only for unrelated
work.

## MEMORY RULES (mandatory, every task)

1. Chat memory is temporary. PROGRESS.md is the source of truth.
2. At session start, read PROGRESS.md and check git status and git diff. If
   they disagree, trust the code and tell me.
3. BEFORE editing, write in PROGRESS.md: the task, the plan, the files
   involved and the next step. AFTER each step, update it. A task isn't
   done until it's logged.
4. Rewrite PROGRESS.md in place and keep it under 80 lines. Never append a
   diary and never create HISTORY.md — drop finished/old entries.
5. Never mark something done or tested unless you ran it. Record the command
   and the result.
6. Log failed attempts and why, so we don't repeat them.

## SAFETY RULES

- One small task at a time. No unrelated changes.
- Ask before: new dependencies, auth, billing, database changes, deleting
  files, git commit/push/reset/checkout.
- Never write secrets or keys into code or these files.
- If the same fix fails twice, stop and ask me.