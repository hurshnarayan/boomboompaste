# PROGRESS.md — Sizzie (boomboompaste)

Single source of truth. Rewrite in place, keep under 80 lines, never append
a diary (no HISTORY.md). Update BEFORE editing and AFTER each step.

## Repo state (checked 2026-12-12)

- Branch: `feat/dodopayments-integration` at `3cc6e09`, synced with origin.
- Worktree was clean before this task.

## CURRENT task: keep billing feedback out of workspace

Payment errors and confirmations belong in Billing, not beneath the workspace
rule input; remove the unrelated red rule-field highlight as requested.

Files: `internal/ui/app.js`, `internal/ui/styles.css`, `PROGRESS.md`.

Plan:
1. Keep Dodo checkout messages in the Billing pane, not workspace feedback. DONE.
2. Remove the red invalid-rule outline. DONE.
3. Run `mise exec -- just test`, `mise exec -- just build`,
   `node --check internal/ui/app.js`, and `git diff --check` — PASS.

### Do not redo

- Glass-ocean studio restyle — `c6a0b43`. Top-bar/billing restyle —
  `3cc6856`. Google auth backend — `1e30c7b`. Billing/sidebar redesign:
  no plan logged, untouched.
- Deploy target is `/Applications/Sizzie.app`; after `just build`: copy,
  pkill, relaunch.

### Failed attempts

- Glass chip for the billing error (step 4) — user: "ugly AI-looking pill",
  still too boxy. Replaced by boxless inline icon+text (step 5).
- Step 5 look — user: icon not proportional to font, #FF9A9E too loud for
  the ocean palette. Superseded by step 6.

### Known issues

- `internal/app/account.go` account/billing is local demo state only.
- Windows-only paths can't run on macOS.

### Exact next step

- Good point to commit: `internal/ui/app.js`, `internal/ui/styles.css`,
  `PROGRESS.md`; suggested message: `app-ui: keep billing feedback in Billing`.