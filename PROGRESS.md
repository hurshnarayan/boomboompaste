# PROGRESS.md

Source of truth for work state. Update BEFORE editing and AFTER each step
(see MEMORY RULES in QWEN.md). Move finished/old entries to HISTORY.md.

## Current task

**Glass-ocean studio restyle: seamless expanded workspace** (planned
2026-12-11)

Goal (user request 2026-12-11): replicate the Settings/Billing/Accounts
glassy ocean aesthetic (the `.glass-card` treatment) across the expanded
Fix & Crop studio view:
1. `.studio-topbar` solid `#08090C` → translucent glass, softer divider
   (seamless with notch card, no hard bar).
2. `.studio-sidebar` solid `#131417` → translucent glass.
3. `.studio-main` `#191A1D` + own dot grid → transparent over the notch
   base (removes double dots, one continuous water surface).
4. `.studio-canvas` (the drop zone) → full `.glass-card` treatment.
5. Glass hover effects (faint top-light gradient + inset light, subtle):
   `.icon-btn`, `.seg-btn.active`, `.corner-chip`, `.expand-circle-btn`,
   `.nav-pill` hover/active, `.sidebar-preset-btn` hover/active,
   `.sidebar-model-card`, `.morph-menu-row:hover`, `.studio-compact-pill`.
6. Check `index.html` for redundant wrapper divs to flatten.
Reference: `.glass-card` (~line 3345) — top-light gradient, hairline
border, inset top light + soft blue-tinted shadow. Keep subtle per
feedback memory (faint shadows, clean).

Files: `internal/ui/styles.css` (main), `internal/ui/index.html` (only if
redundant wrappers found).

Plan:
1. Log task here.
2. Panel backgrounds (topbar/sidebar/main) → translucent glass.
3. Canvas drop zone → glass-card treatment (+ drag/processing states
   checked).
4. Buttons/chips/nav/model-card/menu-row glass hovers.
5. Check index.html for redundant divs.
6. `just build`, deploy `~/Applications/Sizzie.app`, restart, log.
7. User visual verification.

Progress log:
- **Step 2 DONE (2026-12-11):** panel backgrounds → glass.
  `.studio-topbar` `#08090C` → translucent top-light gradient
  (`rgba(255,255,255,0.032→0.014)`) + `backdrop-filter: blur(22px)
  saturate(1.25)`, divider softened to `rgba(255,255,255,0.055)`.
  `.studio-sidebar` `#131417` → same glass gradient (`0.028→0.012`) +
  blur(22px), divider `0.055`. `.studio-main` opaque `#191A1D` + its own
  duplicate 16px dot grid → `background: transparent` so the notch base
  (`--notch-bg` + identical 16px dots) shows through as one continuous
  surface (removes double dots / boxy seam).
- **Step 3 DONE (2026-12-11):** `.studio-canvas` drop zone → full
  `.glass-card` treatment — top-light gradient (`0.045→0.026@42%→0.02`),
  border `rgba(255,255,255,0.055)`, `box-shadow: inset 0 1px 0
  rgba(255,255,255,0.035), 0 10px 26px -20px rgba(43,134,255,0.14)`.
  Kept `border-radius:14px`, `overflow:hidden`, layout. Verified
  `.studio-canvas.is-processing-img` (line ~1007) is a more-specific rule
  that overrides `border-color`/`box-shadow` with the `canvasCookGlow`
  animation, so the processing glow is preserved.

- **Step 4 DONE (2026-12-11):** glass hover recipe applied — faint
  top-light gradient + `inset 0 1px 0` top light + `box-shadow` added to
  each transition list: `.expand-circle-btn`, `.corner-chip`,
  `.studio-compact-pill`, `.nav-pill` (hover+active),
  `.sidebar-preset-btn` (hover+active), `.sidebar-model-card`,
  `.morph-menu-row`, `.action-pill` (white `.primary` CTA left solid).
  `.icon-btn:hover`/`.active` and `.seg-btn.active` already carried the
  recipe from the settings pass — untouched. `.glass-pill` (settings-only)
  and `.preset-chip` (compact view only) out of scope. Two ambiguous
  `old_string` matches (`.expand-circle-btn`, `.studio-compact-pill`
  transition lines) resolved by matching the full selector block.
- **Step 5 DONE (2026-12-11):** `index.html` audited — no redundant
  wrapper divs in studio topbar/nav/canvas; markup already flat. No
  changes needed.

- **Step 6 DONE (2026-12-11):** `just build` → exit 0 (214M binary,
  signature replaced). Deployed: `rm -rf ~/Applications/Sizzie.app &&
  cp -R dist/Sizzie.app ~/Applications/Sizzie.app`, `pkill -x Sizzie`,
  `open ~/Applications/Sizzie.app` → launched.

- **Committed (2026-12-11):** `c6a0b43` — `ui: glass-ocean overhaul of
  the expanded studio workspace` on `settings-billing-auth-ui` (not
  pushed).

Next step: step 7 — user visual verification of the glass-ocean pass in
the expanded studio view (hover buttons, chips, nav pills, model card,
context-menu rows, result-bar action pills).

---

### Previous task (done — committed in `3cc6856`)

**Top-bar polish: solid-glass CTA, intuitive nav order, plain help button**
(planned 2026-12-10)

Goal (user request 2026-12-10):
1. `.glossy-pill-btn` (Upgrade CTA) → clear solid blue like the reference
   "Upgrade now", but glassy, keeping the whitish sheen, and no dark
   background bleeding through.
2. Reorder `studio-topbar-right` buttons into an intuitive order.
3. Kill the shiny animated "?" guide button (`.guide-shine-btn`) — plain
   icon button like the rest.

Files: `internal/ui/styles.css` (`.glossy-pill-btn` ~line 658;
`.guide-shine-btn` block ~2360-2397 + `guideHalo`/`guideSweep` keyframes),
`internal/ui/index.html` (top bar ~292-310; compact-notch guide btn line 64).

Plan:
1. `styles.css`: raise blue-tint layer alphas to ~0.88-0.92 so the dark bg
   barely bleeds (clear solid blue), keep the white sheen gradient +
   backdrop blur for glassiness; brighter border.
2. `index.html`: drop `guide-shine-btn` class from `btnGuideCompact` and
   `btnGuideStudio` (they keep base `.icon-btn`); reorder top-right group to
   Settings → Sound → Guide → Compact → Upgrade → Quit (prefs first, view
   toggle, CTA near the right, close pinned far right).
3. `styles.css`: delete `.guide-shine-btn` rules + both keyframes.
4. `just build` → redeploy `~/Applications/Sizzie.app` → restart → log here.

**DONE (2026-12-10):** all edits applied —
`.glossy-pill-btn` blue-tint layer now `rgba(125,180,252,0.92) →
rgba(76,146,248,0.88) → rgba(43,118,235,0.92)` (clear solid blue, dark bg
barely bleeds) under a stronger white sheen (0.32→0.04) + brighter border
`rgba(191,219,254,0.55)`; glassiness kept via blur(8px) saturate(1.2) +
inset top light + blue halo. `guide-shine-btn` class dropped from
`btnGuideCompact` + `btnGuideStudio`; top-right group reordered to
Settings → Sound → Guide → Compact → Upgrade → Quit. `.guide-shine-btn`
rules + `guideHalo`/`guideSweep` keyframes deleted (grep confirms no code
references remain). `just build` OK (binary 19:55), redeployed to
`~/Applications/Sizzie.app`, app restarted (PID 55062). Awaiting user
eyeball.

User visually checked and asked to commit. Committed as `3cc6856` on
settings-billing-auth-ui; user then asked to push — branch pushed to
origin 2026-12-10 (`40f1fa9..d296a48`, upstream tracking set) — includes
the billing restyle too, since both tasks share `index.html`/`styles.css`.
Task complete.

Next step: none — awaiting next user request.

---

### Previous task (done — committed in `3cc6856`)

**Billing page restyle: clean, proportionate, ocean-calm spacing** (planned
2026-12-10; plan refined 2026-12-10 after the reference image became visible
in-session. All 6 steps implemented, built, deployed, and `just test` green
2026-12-10 — pending user's visual sign-off.)

Goal: make the Billing tab feel as clean and proportionate as the reference
screenshot — generous, consistent padding/margins, real breathing room —
using ONLY our existing palette (dark ocean-glass, blue accents
#60A5FA/#2B86FF, calm easing cubic-bezier(0.22,1,0.36,1)). No new colors,
no new deps. The reference is a different app (HeyClicky); we match its
proportions/structure, not its content or brand.

### What the reference shows (HeyClicky 1.1.7, Billing tab)

- Floating dark settings window; top bar has a blue "Upgrade" pill + gear
  button. (We already have `#btnTopUpgrade` + sidebar gear — parity OK.)
- Left sidebar: icon+label nav, selected item in a pill highlight, small
  muted section labels, version string at bottom.
- Main pane: header = rounded icon tile + title + one-line subtitle
  (ours already matches structurally via `.settings-pane-head`).
- Content column is narrow (~540-560px), centered with generous gutters
  (~24-32px). Cards are slightly-lighter slabs on near-black, radius
  ~14-16px, very soft borders, no heavy shadows.
- Section labels ("Plan", "Payment", "Invoices"): small, muted, sentence
  case, generous space above (~24px), tight below (~8px).
- Plan card: split row — left "Pro plan" + amber uppercase "PAYMENT FAILED"
  chip + muted sub-line; right big bold price with muted "/mo" unit. Divider
  inside the card, then a muted footer line ("Next bill … on <date>").
- Separate alert card under the plan card: failure copy left, two pill
  buttons right (blue primary "Pay now", dark secondary "Update card").
- Payment card: 2 rows, subtle dividers; bold value line + muted sub-line;
  small dark ghost pills ("Update", "Edit") right-aligned. Muted footnote
  sits below the card (we already have this pattern).
- Invoice row: date + amber "DUE" chip left; bold amount + circular icon
  download button right.

### Deltas to close (ours today vs reference)

- `.settings-scroll` padding `2px 2px 12px` — far too tight; content runs
  edge-to-edge vs the reference's generous gutters.
- `.settings-group-label` margin `14px 2px 7px` — needs more air above.
- Grouped rows pad `13px 18px` — reference rows read taller (~16-20px
  vertical) with wider horizontal inset.
- `.settings-card` margin-bottom `10px` — section rhythm cramped.
- Our CTA pair ("Upgrade now" / "Enter key") lives inside the plan card as
  an action row; the reference isolates CTAs in their own alert-style card.
  Plan: restyle that row into a separate CTA card shell, keeping every
  existing id/JS hook (`btnBillCheckout`, `btnBillToggleKey`, key drawer).
- Invoice rows (`app.js` `renderAccountAndBilling`, ~line 3477) already use
  `invoice-left` / `invoice-right` / `invoice-amount` / `invoice-dl-btn` —
  close to the reference pattern; needs proportion polish, not a rewrite.
- No "next bill"-style muted footer inside the plan card today, and the demo
  state (`internal/app/account.go`) has no next-bill date field (only
  `PriceLabel`). Decision needed: omit the footer line, or add a static
  copy line. Default: omit for now.

Files involved: `internal/ui/styles.css` (main), `internal/ui/index.html`
(billing tab markup), `internal/ui/app.js` (invoice row rendering only).
Shared settings classes (.settings-card, .settings-row, …) are used by the
Account/General tabs too — changes there will ripple; keep them consistent
and verify all three tabs.

### Plan (small steps, 1-2 files each)

1. **Spacing scale + pane rhythm** (`styles.css` only)
   - Add a scoped spacing scale (e.g. `--sp-*` tokens) for the settings pane.
   - Center the settings content with a comfortable max-width (~560px) and
     widen `.settings-scroll` horizontal padding from 2px to a generous
     gutter (~24-28px), matching the reference's centered column.
   - Unify vertical rhythm onto one scale: header margin, label margins
     (~24px above / ~8px below), gaps between cards (~16-20px).
2. **Billing tab structure breathing room** (`index.html` only)
   - Move the Upgrade/Enter-key CTA row out of the plan card into its own
     alert-style card shell (the reference's "Pay now / Update card"
     pattern); keep every existing id/JS hook.
3. **Card & row proportions** (`styles.css` only)
   - Roomier grouped-card padding (~16-20px vertical), softer radii, subtler
     dividers; bigger price column (bold value + muted unit); smaller
     uppercase status chips aligned with reference sizing.
4. **Ocean depth + calm motion** (`styles.css` only)
   - Layered depth cues in our palette: faint top-light gradient on cards
     (light-on-water), soft blue-tinted shadows, staggered gentle reveal of
     billing sections on tab open. Calm register per DECISIONS.md — no bounce.
5. **Dynamic content consistency** (`app.js` only)
   - Match invoice-row rendering to the new proportions (date+chip left,
     amount + circular download button right); confirm no id hooks broken
     (renderAccountAndBilling / billing actions).
6. **Verify** — `just build`, run app, eyeball Billing + Account + General at
   normal and narrow window sizes; log results here.

## Next step

- **Step 1 DONE (2026-12-10):** spacing scale + pane rhythm in
  `styles.css` — added `--sp-*` tokens on `.settings-pane` (gutter 26px,
  col 560px, head-gap 20px, label 24/8, card-gap 16px); `.settings-scroll`
  padding now `4px 26px 28px`; `.settings-subpane` centered at 560px max;
  group-label + card margins onto the scale. Verified: `just build` OK,
  copied to `~/Applications/Sizzie.app`, app restarted for visual check.
- **Step 2 DONE (2026-12-10):** CTA row (Upgrade now / Enter key + key
  drawer) moved out of the plan card into its own
  `settings-billing-alert` card shell in `index.html`; plan card now has
  only the plan-info row. All ids/JS hooks preserved. `just build` OK,
  redeployed to `~/Applications`, app restarted.
- **Step 3 DONE (2026-12-10):** card & row proportions in `styles.css` —
  `.settings-card` radius 16px + padding 16/20; `.settings-row` padding
  13/18 → 16/20 (`.settings-row-btn-inner` matched); grouped dividers
  0.045 → 0.032; price value 20 → 24px, price-col gap 2 → 4px; status
  chips 19px/9.5px/r6 → 17px/9px/r5; `.settings-lg-pill` 30 → 32px;
  `.settings-cta-row` gap 8 → 10, margin-top 6 → 8;
  `.settings-billing-action-row` gap 12 → 16. `just build` OK,
  redeployed to `~/Applications`, app restarted.
  Ripple check pending (Account + General share these classes) — eyeball
  all three tabs during step 6 verify.
- **Step 4 DONE (2026-12-10):** ocean depth + calm motion in
  `styles.css` — `.glass-card` flat fill replaced with top-light gradient
  (`linear-gradient(180deg, 0.045 → 0.026 @42% → 0.02)` white alphas) +
  `box-shadow: inset 0 1px 0 rgba(255,255,255,0.035), 0 14px 34px -22px
  rgba(43,134,255,0.32)` (soft blue-tinted shadow). Staggered reveal for
  `#settingsTabBilling > *`: parent subpane animation disabled, new
  `settingsSectionIn` keyframes (300ms, translateY 8px,
  cubic-bezier(0.22,1,0.36,1), `backwards` fill), nth-child(2..9) with
  30ms increments (30–240ms). Calm register, no bounce. `just build` OK
  (binary rebuilt 18:58), redeployed to `~/Applications`, app restarted.
  Visual check of stagger/depth folds into step 6 verify.
- **Step 5 DONE (2026-12-10):** invoice-row proportion polish. Inspected
  `renderAccountAndBilling` (~line 3336) + invoice render (~line 3477) and
  `internal/app/account.go` `InvoiceItem` — the `app.js` markup already
  emits the reference structure (`.invoice-left` = date title + status
  chip; `.invoice-right` = `.invoice-amount` + circular `.invoice-dl-btn`),
  and all id/JS hooks (`billInvoicesList`, `.invoice-dl-btn` click →
  `openExternalSafe`, `data-receipt-url`) are intact. **Deviation from
  plan:** no `app.js` change was needed — the proportion gaps were purely
  CSS, so the polish landed in `styles.css`: `.invoice-amount` 12.5px/600 →
  13px/700 + brighter `rgba(255,255,255,0.96)`; added `.invoice-dl-btn`
  26 → 28px with 15px glyph so the circular download reads like the
  reference. `just build` OK (binary 19:01), redeployed to `~/Applications`,
  app restarted.
- **Step 6 DONE (2026-12-10):** final verify. `just test` — all packages
  pass (app 4/4, clipboard 1/1, pipeline 14 PASS + 2 env-gated SKIP,
  rules 2/2, upscayl 1/1), exit 0. Deployed binary at
  `~/Applications/Sizzie.app` matches `dist/` build (19:01, identical size)
  and the app is running (PID 42524). Visual eyeball of Billing + Account +
  General at normal/narrow widths handed to the user in the running app —
  the restyle is complete pending that look.
- **Visual feedback follow-up (DONE, 2026-12-10):** user feedback —
  drop shadow too strong (make really subtle); CTA buttons fully covered in
  blue should become a subtle glassy blue blend ("ocean through glass"),
  reduce blueness, keep palette, very subtle/neat/clean. Plan: (a) soften
  `.glass-card` outer shadow (`0 14px 34px -22px rgba(43,134,255,0.32)` →
  tighter, alpha ~0.14); (b) restyle shared `.glossy-pill-btn` from solid
  light-blue gradient to translucent glassy blue (low-alpha #60A5FA/#2B86FF
  tints, faint blue border, inner top light, faint blue glow, slight
  backdrop blur, light-blue text) — global because the class is the
  app-wide CTA style (Fix, Upgrade, Sign in, Upgrade now, Activate, auth).
  Files: `internal/ui/styles.css`. **DONE (2026-12-10):** edits applied —
  `.glass-card` outer shadow → `0 10px 26px -20px rgba(43,134,255,0.14)`;
  `.glossy-pill-btn` → glassy blue (1px `rgba(96,165,250,0.26)` border,
  white sheen + low-alpha #60A5FA→#2B86FF tint gradients, `backdrop-filter:
  blur(6px)`, text #DBEAFE, glow `0 4px 14px -8px rgba(43,134,255,0.18)`).
  `just build` OK (19:13), redeployed to `~/Applications`, app restarted.
  Awaiting user eyeball.
- **Glass CTA whitish rework (DONE, 2026-12-10):** user follow-up —
  glass buttons should read whitish: faded white mixed with light sky
  blue, subtle and a bit clearer/more transparent, to match the UI font
  and the rest of the UI; nothing out of place. **DONE:** `.glossy-pill-btn`
  rebalanced in `internal/ui/styles.css` — border now pale blue-white
  `rgba(203,225,253,0.22)`; background = white-dominant sheen
  (0.12 → 0.04 @45% → 0.015) over a faint light-sky-blue tint
  (`rgba(147,197,253,0.12)` → `rgba(96,165,250,0.06)`, alphas roughly
  halved vs the blue-tinted version); text near-white `rgba(255,255,255,0.9)`;
  inset top light 0.1 → 0.14; glow softened to
  `0 4px 12px -8px rgba(96,165,250,0.14)`. Blur (6px) and geometry
  unchanged. Checked all modifier classes (`.studio-compact-pill`,
  `.studio-upgrade-pill`, `.settings-lg-pill`, `.auth-continue-btn`,
  `.auth-submit-circle`, `.fix-btn`) — size/spacing only, no background/
  color overrides, so the whitish glass applies consistently app-wide.
  `just build` OK (binary 19:18), redeployed to `~/Applications`, app
  restarted. Awaiting user eyeball.
- **Sky-ocean CTA rework (DONE, 2026-12-10):** user follow-up —
  whitish pass read too flat; buttons must show a clear sky-blue ocean
  behind a whitish sheen and stand out as CTAs: elegant, breathtaking,
  yet subtle/clean, contrasting the dark UI. **DONE:** `.glossy-pill-btn`
  in `internal/ui/styles.css` — border → sky-blue hairline
  `rgba(147,197,253,0.45)`; background → strong white sheen
  (0.26 → 0.1 @40% → 0.03 @72% → 0.1 rim) over luminous sky→ocean tint
  (`rgba(147,197,253,0.38)` → `rgba(96,165,250,0.28)` @52% →
  `rgba(43,134,255,0.38)`); `backdrop-filter: blur(8px) saturate(1.2)`
  for ocean-through-glass; text near-white `rgba(255,255,255,0.96)`;
  box-shadow → inset top light 0.3 + soft blue halo
  `0 6px 20px -10px rgba(43,134,255,0.45)`. Disabled state eased
  (opacity 0.38 → 0.45, grayscale 0.45 → 0.3, keeps faint inset top
  light instead of `box-shadow: none`) so idle CTAs still read as glass.
  `just build` OK (binary 19:29), redeployed to `~/Applications`, app
  restarted. Awaiting user eyeball.
- **Compact button neutral (DONE, 2026-12-10):** user feedback —
  top-bar Compact button (`#btnCollapse`) reads as a CTA because it carries
  the shared `.glossy-pill-btn` sky-ocean style; it's a utility/nav button
  and should be normal like the rest of the UI. **DONE:** dropped
  `glossy-pill-btn` from `#btnCollapse`'s classes in `index.html`; gave
  `.studio-compact-pill` in `styles.css` self-contained neutral pill styling
  matching the `.glass-pill`/`.icon-btn` pattern — `rgba(255,255,255,0.06)`
  bg, `rgba(255,255,255,0.09)` border, `rgba(255,255,255,0.86)` text,
  `font-weight: 500`, inline-flex centered, `border-radius: 999px`, calm
  hover (bg 0.11 / border 0.16 / white text) and `:active scale(0.96)`;
  no blue tint, no halo, no backdrop-blur. Kept the compact size (25px
  height, 11px padding, 11.5px font, 13px glyph). `just build` OK (binary
  19:36), redeployed to `~/Applications/Sizzie.app`, app restarted. Awaiting
  user eyeball.

## Half-finished (with files)

- None. Working tree clean as of 2026-12-10 (`git status`).

## Done recently

- 2026-12-10 — Billing pane restyle + top-bar polish (solid-glass CTA,
  intuitive nav order, plain help button) committed as `3cc6856` and
  pushed to origin (`40f1fa9..d296a48`) on settings-billing-auth-ui.
- 2026-12-10 — Project memory setup: created QWEN.md, PROGRESS.md,
  DECISIONS.md; replaced GEMINI.md's stale `web-ui` branch rule with the
  ask-before-branch-switch rule. No app code changed. Committed as
  `7ba464a` on settings-billing-auth-ui; pushed to origin 2026-12-10
  with the rest of the branch (`40f1fa9..d296a48`).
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