# PROGRESS.md

Source of truth for work state. Update BEFORE editing and AFTER each step
(see MEMORY RULES in QWEN.md). Move finished/old entries to HISTORY.md.

## Current task

- (none logged yet) Branch `settings-billing-auth-ui`: settings / billing /
  auth UI work. Working tree clean at `40f1fa9`, in sync with origin.
- Confirm the exact next task with the user, then log task + plan + files
  here before any edit.

## Next step

- Ask the user what to pick up on this branch.

## Half-finished (with files)

- None. Working tree clean as of 2026-12-10 (`git status`).

## Done recently

- 2026-12-10 — Project memory setup: created QWEN.md, PROGRESS.md,
  DECISIONS.md; replaced GEMINI.md's stale `web-ui` branch rule with the
  ask-before-branch-switch rule. No app code changed. Committed as
  `7ba464a` on settings-billing-auth-ui (no push).
- Branch history (newest first, from `git log`):
  - `40f1fa9` 2026-12-09 ui: keep context menu open on hover-out until click or dismiss
  - `fc9abbb` 2026-12-09 ui: hide scrollbars globally across desktop app
  - `aa61cd2` 2026-12-09 ui: remove redundant AI Model header; GPU scale+fade menu
  - `9911956` 2026-12-09 ui: calm receding shoreline ripple motion
  - `ccb901c` 2026-12-09 ui: 12-principles follow-through + submerge catch feedback
  - `6bfe167` 2026-12-09 ui: reusable MorphMenu with fluid notch submerge animation
  - `f530786` ui: Liquid Glass settings, account, billing, and sign-in flow
  - `491bca8` chore: rename app to Sizzie throughout

## Failed attempts

- (none logged)

## Known issues

- `internal/app/account.go` account/billing is local demo state only — no
  real auth/billing backend yet.
- Windows-only paths (`just win-test`, `win-build`, Windows clipboard) can't
  run on macOS; verify Windows changes on a Windows/WSL machine.