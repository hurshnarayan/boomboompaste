# PROGRESS.md — Sizzie (boomboompaste)

Single source of truth. Rewrite in place, keep under 80 lines, never append
a diary (no HISTORY.md). Update BEFORE editing and AFTER each step.

## Repo state (checked 2026-12-12)

- Branch: `feat/dodopayments-integration` at `49ca3f1`, two commits ahead
  of `origin/feat/dodopayments-integration`.
- The existing `75a3b7e` and `49ca3f1` commits and pending Dodo fixes now
  remain together on this integration branch. Source branch ref is preserved.
- Kept stashes as recovery copies; did not inspect or copy either `.env`.

## CURRENT task: consolidate related Dodo work

Keep the ongoing Dodo feature set on the existing integration branch and
revise the agent rules so new branches are only for unrelated feature sets.

Files: `AGENTS.md`, `QWEN.md`, `PROGRESS.md`, and pending Dodo changes in both
worktrees.

Plan:
1. Update `AGENTS.md`/`QWEN.md` branch guidance. DONE.
2. Preserve pending work and fast-forward existing Dodo commits onto
   `feat/dodopayments-integration`. DONE.
3. Transfer pending changes and resolve overlapping edits. DONE.
4. `go test ./...`, `node --check internal/ui/app.js`,
   `mise exec -- just build`, and `git diff --check` — PASS.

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

- Commit and push this branch after explicit user authorization.