# PROGRESS.md — Sizzie (boomboompaste)

Single source of truth. Rewrite in place, keep under 80 lines, never append
a diary (no HISTORY.md). Update BEFORE editing and AFTER each step.

## Repo state (checked 2026-12-12)

- Origin `github.com/hurshnarayan/sizzie`. Branch
  `feat/dodopayments-integration` at `390586c`, clean.
- Dodo billing/invoice flow committed and pushed; checkout env fix verified.

## Current task: "Manage billing" must collapse the notch

- User: clicking "Manage billing" (Account tab, Pro) opens the Dodo portal
  but the expanded UI stays open. It should collapse back to the pill first,
  like checkout does.
- Diagnosis: `btnAccPrimaryCta` handler (app.js ~4005) calls
  `openDodoCustomerPortal` directly; `startDodoCheckout` (~3927) does the
  collapse first via `state.expanded` guard → `__setNotchExpanded(false)` →
  `bbpSetExpanded(false)` → `waitForCollapseFlush()`.
- Plan: replicate that collapse block in the Pro branch before awaiting the
  portal call; handler is already async.
- Files: `internal/ui/app.js`. Edit applied (collapse block added before
  `openDodoCustomerPortal`); `node --check internal/ui/app.js` passed.
- Deployed: killed old instance, `just run` → Sizzie PID 40967 from
  /Applications with all 4 DODO vars (`ps eww`). Awaiting user verify.

## Done: checkout env fix (verified 2026-12-12)

- Root cause: Sizzie launched from `dist/` directly, so no `DODO_*` env —
  just's `dotenv-load` only injects `.env` into processes just launches.
  Relaunching via `just run` fixed it (curl checkout → HTTP 200).
- Open follow-up (needs approval): load `.env` inside the binary so any
  launch path keeps working.

## Done: Dodo billing and invoice flow (committed, pushed)

- `844b4c8`: customer-portal sessions, invoice PDF downloads via native save
  dialog, billing identity persistence, account-switch cleanup. Billing
  gated on sign-in; provider errors in plain English.
- Invoice save shows a 3-second notch toast; settings-mode interaction lock
  no longer reopens the notch after save. Still needs user verification.
- Verified with `go test ./internal/app`, Windows cross-build,
  `node --check internal/ui/app.js`, macOS build/install.

### Do not redo

- Glass-ocean studio restyle — `c6a0b43`. Top-bar/billing restyle —
  `3cc6856`. Google auth backend — `1e30c7b`. Billing/sidebar redesign:
  no plan logged, untouched.
- Deploy target is `/Applications/Sizzie.app` (system-wide); `just run`
  rebuilds, installs, and relaunches with env.

### Failed attempts

- Glass chip for the billing error — user: "ugly AI-looking pill", too boxy.
  Final: plain muted inline icon+text, no container.

### Known issues

- Dodo test API key may lack `customers:write`; Manage billing needs it.
- Older invoice records without a stored payment ID may fail Dodo lookup.
- Windows-only paths can't run on macOS.

### Exact next step

- Finish the manage-billing collapse fix and deploy; user verifies visually.
- Confirm invoice-save notch toast behavior still holds.
- Then decide on the in-binary `.env` fallback.