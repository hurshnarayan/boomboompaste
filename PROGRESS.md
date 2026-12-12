# PROGRESS.md — Sizzie (boomboompaste)

Single source of truth. Rewrite in place, keep under 80 lines, never append
a diary (no HISTORY.md). Update BEFORE editing and AFTER each step.

## Repo state (checked 2026-12-12)

- Repo renamed on GitHub: origin is now `github.com/hurshnarayan/sizzie`.
- Branch: `feat/dodopayments-integration` at `844b4c8`, synced with origin.
- Billing implementation and tests are committed and pushed.

## Done: Dodo billing and invoice flow (committed, pushed)

- `844b4c8` adds Dodo customer-portal sessions, invoice PDF downloads through
  the native save dialog, billing identity persistence, and account-switch
  cleanup. Billing access is gated on sign-in; provider errors are presented
  in plain English.
- Billing feedback auto-dismisses with a slide-down animation. Invoice save
  shows a 3-second notch toast and should leave Billing collapsed.
- Latest fix prevents settings-mode interaction locking from reopening the
  notch after a successful save, and suppresses hover reopening until the
  pointer leaves the notch. Build installed at `/Applications/Sizzie.app`;
  this final behavior still needs user verification.
- Verified with `go test ./internal/app`, Windows cross-build,
  `node --check internal/ui/app.js`, `git diff --check`, and macOS build/install.

## Done: AI co-author trailer cleanup

- Stripped `Co-authored-by:` AI trailers (Qwen-Coder/Claude/Copilot) from all
  local branches via `git filter-branch --msg-filter`; 9 branches
  force-pushed to origin.
- Deleted `refs/original/*` backups and `refs/notes/ai-attribution` (old
  hashes); stash verified clean; 3 worktrees verified on rewritten tips.
- Skipped on purpose (local was behind; force-push would drop remote work):
  `origin/docs/update-agent-explicit-approval`, `origin/settings-billing-auth-ui`,
  `origin/fix/notch-transparency` — still carry trailers on GitHub.

### Do not redo

- Glass-ocean studio restyle — `c6a0b43`. Top-bar/billing restyle —
  `3cc6856`. Google auth backend — `1e30c7b`. Billing/sidebar redesign:
  no plan logged, untouched.
- Deploy target is `/Applications/Sizzie.app`; after `just build`: copy,
  pkill, relaunch.

### Failed attempts

- Glass chip for the billing error — user: "ugly AI-looking pill", too boxy.
  Replaced by boxless inline icon+text; that one then had wrong proportions
  and a too-loud red. Final: plain muted inline text, no container.

### Known issues

- The Dodo test API key previously lacked `customers:write`; Manage billing
  requires that scope. Confirm the key was updated.
- Older invoice records without a stored payment ID may still fail Dodo's
  invoice lookup; the current invoice downloaded successfully.
- Windows-only paths can't run on macOS.

### Exact next step

- Verify a successful invoice save shows only the notch toast, does not reopen
  Billing, and the inline success message slides down on dismissal. Confirm
  Manage billing after adding `customers:write` to the test API key.