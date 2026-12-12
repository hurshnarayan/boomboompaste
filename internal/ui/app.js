const isMac = /Mac|iPhone|iPad/i.test(navigator.platform || navigator.userAgent);
const pasteKey = isMac ? "⌘V" : "Ctrl+V";
document.documentElement.classList.toggle("platform-mac", isMac);

const DEFAULT_CROP = () => ({ x: 0, y: 0, w: 1, h: 1 });
const isFullCrop = (c) => !c || (c.x <= 0.004 && c.y <= 0.004 && c.w >= 0.992 && c.h >= 0.992);

const state = {
  presets: [],
  models: [],
  hasImage: false,
  hasResult: false,
  sourceInfo: null,
  lastResp: null,
  expanded: false,
  studioMode: false,
  studioTool: "single", // "single" | "stitch"
  batch: { jobs: [], activeId: "", total: 0, queued: 0, running: 0, done: 0, failed: 0, overallPct: 0 },
  wasBatchBusy: false,
  lastActiveBatchId: "",
  portalSlideDir: 0,
  batchManualLock: false,
  hoveringWing: false,
  autoOrbitTimer: null,
  autoAdvanceOnDoneTimer: null,
  singleStage: "precrop", // "precrop" | "compare" | "postcrop"
  pinned: false,
  upscaleMode: "auto",
  fitMode: "cover",
  modelId: "ultrasharp-4x",
  ttaMode: "off",
  soundEnabled: "on",
  removeBG: "off",
  faceRestore: "off",
  variation: 0,
  compareZoom: "fit",
  modelModalOpen: false,
  guideOpen: false,
  guideOpenedOptions: false,
  loading: false,
  pickingFile: false,
  waitingForInput: false,
  processing: false,
  bulging: false,
  bulgeTimer: null,
  attention: false,
  attentionTimer: null,
  _signInBulge: false,
  splitPct: 50,
  ruleText: "200x230 20-50kb jpg",

  // Single image crop & rotation
  preCrop: DEFAULT_CROP(),
  postCrop: DEFAULT_CROP(),
  rotateDeg: 0,
  cropAspect: 0,

  // A4 Front + Back stitch state
  stitch: {
    front: null,
    back: null,
    frontCrop: DEFAULT_CROP(),
    backCrop: DEFAULT_CROP(),
    frontRotate: 0,
    backRotate: 0,
    editingSlot: null,
    layout: "vertical",
    cardScale: 0.78,
    border: true,
    removeBG: "card",
    ruleText: "1240x1754 <=300kb jpg",
    hasResult: false,
  },

  // Settings, Account, Billing & Auth state
  lastWorkspaceTool: "single",
  settingsTab: "account",
  account: null,
  appSettings: null,
  faceRestoreStatus: null,
  authEmailPending: "",
};

const el = {
  notchCard: document.getElementById("notchCard"),
  hoverCue: document.getElementById("bbpHoverCue"),
  ferrisOrbitLayer: document.getElementById("ferrisOrbitLayer"),
  peekThinking: document.getElementById("peekThinking"),
  peekIdlePill: document.getElementById("peekIdlePill"),
  peekThinkingLabel: document.getElementById("peekThinkingLabel"),
  peekAttention: document.getElementById("peekAttention"),
  peekAttnText: document.getElementById("peekAttnText"),
  peekDone: document.getElementById("peekDone"),
  peekDoneBadge: document.getElementById("peekDoneBadge"),
  peekDoneTitle: document.getElementById("peekDoneTitle"),
  peekDoneSub: document.getElementById("peekDoneSub"),
  dragBar: document.getElementById("dragBar"),
  btnPick: document.getElementById("btnPick"),
  btnResetCompact: document.getElementById("btnResetCompact"),
  btnPin: document.getElementById("btnPin"),
  btnOptions: document.getElementById("btnOptions"),
  btnClose: document.getElementById("btnClose"),

  idleView: document.getElementById("idleView"),
  heroSub: document.getElementById("heroSub"),
  idleRuleWrap: document.getElementById("idleRuleWrap"),
  idleFeedback: document.getElementById("idleFeedback"),
  idleFeedbackText: document.getElementById("idleFeedbackText"),
  ruleInputIdle: document.getElementById("ruleInputIdle"),

  activeView: document.getElementById("activeView"),
  compareWrap: document.getElementById("compareWrap"),
  imgBefore: document.getElementById("imgBefore"),
  compareAfter: document.getElementById("compareAfter"),
  compactDotVeil: document.getElementById("compactDotVeil"),
  compactDotStage: document.getElementById("compactDotStage"),
  compactDotPct: document.getElementById("compactDotPct"),
  compareProgress: document.getElementById("compareProgress"),
  compareProgressFill: document.getElementById("compareProgressFill"),
  imgAfter: document.getElementById("imgAfter"),
  compareLine: document.getElementById("compareLine"),
  btnCompareScale: document.getElementById("btnCompareScale"),
  sourceMeta: document.getElementById("sourceMeta"),
  btnBatchPrevCompact: document.getElementById("btnBatchPrevCompact"),
  compactBatchBadge: document.getElementById("compactBatchBadge"),
  btnBatchNextCompact: document.getElementById("btnBatchNextCompact"),
  btnCropQuick: document.getElementById("btnCropQuick"),
  btnApplyAllCompact: document.getElementById("btnApplyAllCompact"),
  btnSaveAllCompact: document.getElementById("btnSaveAllCompact"),
  activeRuleWrap: document.getElementById("activeRuleWrap"),
  ruleInputActive: document.getElementById("ruleInputActive"),
  btnRunActive: document.getElementById("btnRunActive"),
  btnCancelCompact: document.getElementById("btnCancelCompact"),
  liveLine: document.getElementById("liveLine"),
  compactThinkingDots: document.getElementById("compactThinkingDots"),
  liveLineText: document.getElementById("liveLineText"),

  resultBlock: document.getElementById("resultBlock"),
  checksLine: document.getElementById("checksLine"),
  engineLine: document.getElementById("engineLine"),
  btnCopy: document.getElementById("btnCopy"),
  btnCopyLabel: document.getElementById("btnCopyLabel"),
  btnSave: document.getElementById("btnSave"),
  btnReveal: document.getElementById("btnReveal"),
  btnRetry: document.getElementById("btnRetry"),

  presetsDrawer: document.getElementById("presetsDrawer"),
  presetRow: document.getElementById("presetRow"),
  optionsDrawer: document.getElementById("optionsDrawer"),
  btnModelCompact: document.getElementById("btnModelCompact"),
  modelLabelCompact: document.getElementById("modelLabelCompact"),
  btnGuideCompact: document.getElementById("btnGuideCompact"),
  btnGuideStudio: document.getElementById("btnGuideStudio"),
  btnModelStudio: document.getElementById("btnModelStudio"),
  modelLabelStudio: document.getElementById("modelLabelStudio"),
  modelBadgeStudio: document.getElementById("modelBadgeStudio"),
  modelMetaStudio: document.getElementById("modelMetaStudio"),
  studioTTARow: document.getElementById("studioTTARow"),
  modelModal: document.getElementById("modelModal"),
  modelPopoverCard: document.getElementById("modelPopoverCard"),
  modelModalList: document.getElementById("modelModalList"),
  guideOverlay: document.getElementById("guideOverlay"),
  guideSvg: document.getElementById("guideSvg"),
  guidePaths: document.getElementById("guidePaths"),
  guideCards: document.getElementById("guideCards"),
  btnCloseGuide: document.getElementById("btnCloseGuide"),

  btnPaste: document.getElementById("btnPaste"),
  btnBatchPickCompact: document.getElementById("btnBatchPickCompact"),
  btnA4Quick: document.getElementById("btnA4Quick"),
  footerStatus: document.getElementById("footerStatus"),
  btnPresets: document.getElementById("btnPresets"),
  presetsToggleText: document.getElementById("presetsToggleText"),
  btnExpandBottom: document.getElementById("btnExpandBottom"),

  // Studio UI
  studioBody: document.getElementById("studioBody"),
  studioTopBar: document.getElementById("studioTopBar"),
  studioDragSidebar: document.getElementById("studioDragSidebar"),
  studioDragHeader: document.getElementById("studioDragHeader"),
  stitchDragHeader: document.getElementById("stitchDragHeader"),
  btnStudioTopPick: document.getElementById("btnStudioTopPick"),
  btnStudioTopPaste: document.getElementById("btnStudioTopPaste"),
  btnBatchPrevStudio: document.getElementById("btnBatchPrevStudio"),
  studioBatchBadge: document.getElementById("studioBatchBadge"),
  btnBatchNextStudio: document.getElementById("btnBatchNextStudio"),
  btnApplyAllStudio: document.getElementById("btnApplyAllStudio"),
  btnSaveAllStudio: document.getElementById("btnSaveAllStudio"),
  btnStudioPin: document.getElementById("btnStudioPin"),
  btnCollapse: document.getElementById("btnCollapse"),
  btnStudioSound: document.getElementById("btnStudioSound"),
  studioSoundIcon: document.getElementById("studioSoundIcon"),
  btnStudioQuit: document.getElementById("btnStudioQuit"),
  navSingle: document.getElementById("navSingle"),
  navStitch: document.getElementById("navStitch"),
  studioPresetList: document.getElementById("studioPresetList"),
  paneSingle: document.getElementById("paneSingle"),
  paneStitch: document.getElementById("paneStitch"),
  paneSettings: document.getElementById("paneSettings"),
  studioColumns: document.getElementById("studioColumns"),
  sidebarSettings: document.getElementById("sidebarSettings"),
  btnTopUpgrade: document.getElementById("btnTopUpgrade"),
  btnTopSettings: document.getElementById("btnTopSettings"),
  btnSidebarAccount: document.getElementById("btnSidebarAccount"),
  btnSidebarSettings: document.getElementById("btnSidebarSettings"),
  sidebarAvatarIcon: document.getElementById("sidebarAvatarIcon"),
  sidebarAvatarText: document.getElementById("sidebarAvatarText"),
  sidebarAccountDot: document.getElementById("sidebarAccountDot"),
  sidebarAccountName: document.getElementById("sidebarAccountName"),
  sidebarAccountSub: document.getElementById("sidebarAccountSub"),
  btnSettingsBack: document.getElementById("btnSettingsBack"),

  // Settings tabs & panes
  settingsTabs: {
    account: document.getElementById("settingsTabAccount"),
    billing: document.getElementById("settingsTabBilling"),
    general: document.getElementById("settingsTabGeneral"),
    shortcuts: document.getElementById("settingsTabShortcuts"),
    models: document.getElementById("settingsTabModels"),
  },
  accPlanTitle: document.getElementById("accPlanTitle"),
  accPlanBadge: document.getElementById("accPlanBadge"),
  accPlanDesc: document.getElementById("accPlanDesc"),
  accPlanFeedback: document.getElementById("accPlanFeedback"),
  btnAccPrimaryCta: document.getElementById("btnAccPrimaryCta"),
  btnAccSecondaryCta: document.getElementById("btnAccSecondaryCta"),
  btnAccAuthAction: document.getElementById("btnAccAuthAction"),
  accAuthTitle: document.getElementById("accAuthTitle"),
  accAuthSub: document.getElementById("accAuthSub"),
  btnAccDelete: document.getElementById("btnAccDelete"),
  accDeleteConfirm: document.getElementById("accDeleteConfirm"),
  btnAccDeleteCancel: document.getElementById("btnAccDeleteCancel"),
  btnAccDeleteConfirm: document.getElementById("btnAccDeleteConfirm"),
  btnAccQuit: document.getElementById("btnAccQuit"),

  billPlanName: document.getElementById("billPlanName"),
  billPlanBadge: document.getElementById("billPlanBadge"),
  billPlanSub: document.getElementById("billPlanSub"),
  billPlanPrice: document.getElementById("billPlanPrice"),
  billPlanCycle: document.getElementById("billPlanCycle"),
  billActionTitle: document.getElementById("billActionTitle"),
  billActionSub: document.getElementById("billActionSub"),
  btnBillCheckout: document.getElementById("btnBillCheckout"),
  btnBillLifetime: document.getElementById("btnBillLifetime"),
  billCheckoutFeedback: document.getElementById("billCheckoutFeedback"),
  btnBillToggleKey: document.getElementById("btnBillToggleKey"),
  billKeyDrawer: document.getElementById("billKeyDrawer"),
  billKeyInput: document.getElementById("billKeyInput"),
  btnBillActivateKey: document.getElementById("btnBillActivateKey"),
  billKeyFeedback: document.getElementById("billKeyFeedback"),
  billMethodTitle: document.getElementById("billMethodTitle"),
  billMethodSub: document.getElementById("billMethodSub"),
  btnBillUpdateMethod: document.getElementById("btnBillUpdateMethod"),
  billEmailTitle: document.getElementById("billEmailTitle"),
  billDeviceSub: document.getElementById("billDeviceSub"),
  btnBillEditAccount: document.getElementById("btnBillEditAccount"),
  billInvoicesList: document.getElementById("billInvoicesList"),
  billInvoiceFeedback: document.getElementById("billInvoiceFeedback"),

  prefAutoCopyGroup: document.getElementById("prefAutoCopyGroup"),
  prefDefaultRule: document.getElementById("prefDefaultRule"),
  btnSavePrefs: document.getElementById("btnSavePrefs"),
  prefSaveStatus: document.getElementById("prefSaveStatus"),
  prefOutputDir: document.getElementById("prefOutputDir"),
  btnOpenOutputDir: document.getElementById("btnOpenOutputDir"),
  shortcutPasteKbd: document.getElementById("shortcutPasteKbd"),
  settingsFaceStatusSub: document.getElementById("settingsFaceStatusSub"),
  settingsFaceChip: document.getElementById("settingsFaceChip"),
  settingsModelsList: document.getElementById("settingsModelsList"),

  // Auth modal
  authModal: document.getElementById("authModal"),
  btnCloseAuthModal: document.getElementById("btnCloseAuthModal"),
  authStepEmail: document.getElementById("authStepEmail"),
  authEmailInput: document.getElementById("authEmailInput"),
  authEmailErr: document.getElementById("authEmailErr"),
  btnAuthContinue: document.getElementById("btnAuthContinue"),
  btnAuthUseKey: document.getElementById("btnAuthUseKey"),
  authStepLoading: document.getElementById("authStepLoading"),
  authLoadingText: document.getElementById("authLoadingText"),
  authStepCode: document.getElementById("authStepCode"),
  authCodeSentTo: document.getElementById("authCodeSentTo"),
  authCodeInput: document.getElementById("authCodeInput"),
  authDemoHint: document.getElementById("authDemoHint"),
  authCodeErr: document.getElementById("authCodeErr"),
  btnAuthResend: document.getElementById("btnAuthResend"),
  btnAuthVerify: document.getElementById("btnAuthVerify"),
  studioActiveGrid: document.querySelector("#activeView .active-grid"),
  studioCanvas: document.querySelector("#paneSingle .studio-canvas"),
  studioSingleHeading: document.getElementById("studioSingleHeading"),

  singleStageTabs: document.getElementById("singleStageTabs"),
  cropToolbar: document.getElementById("cropToolbar"),
  aspectChips: document.getElementById("aspectChips"),
  btnRotateSingle: document.getElementById("btnRotateSingle"),
  btnResetCrop: document.getElementById("btnResetCrop"),
  btnResetSingle: document.getElementById("btnResetSingle"),
  studioSingleEmpty: document.getElementById("studioSingleEmpty"),
  btnStudioPick: document.getElementById("btnStudioPick"),
  btnStudioPaste: document.getElementById("btnStudioPaste"),

  singleCropStage: document.getElementById("singleCropStage"),
  singleCropWrap: document.getElementById("singleCropWrap"),
  singleCropImg: document.getElementById("singleCropImg"),
  singleCropBox: document.getElementById("singleCropBox"),
  singleCropBadge: document.getElementById("singleCropBadge"),

  studioCompareStage: document.getElementById("studioCompareStage"),
  studioCompareZoomBar: document.getElementById("studioCompareZoomBar"),
  compareZoomGroup: document.getElementById("compareZoomGroup"),
  studioCompareWrap: document.getElementById("studioCompareWrap"),
  studioImgBefore: document.getElementById("studioImgBefore"),
  studioCompareAfter: document.getElementById("studioCompareAfter"),
  studioImgAfter: document.getElementById("studioImgAfter"),
  studioCompareLine: document.getElementById("studioCompareLine"),
  studioDotVeil: document.getElementById("studioDotVeil"),
  studioDotStage: document.getElementById("studioDotStage"),
  studioDotPct: document.getElementById("studioDotPct"),
  studioCompareProgress: document.getElementById("studioCompareProgress"),
  studioCompareProgressFill: document.getElementById("studioCompareProgressFill"),
  studioCompareStatus: document.getElementById("studioCompareStatus"),

  studioRuleWrap: document.getElementById("studioRuleWrap"),
  ruleInputStudio: document.getElementById("ruleInputStudio"),
  btnStudioRun: document.getElementById("btnStudioRun"),
  btnCancelStudio: document.getElementById("btnCancelStudio"),
  studioResultActions: document.getElementById("studioResultActions"),
  btnStudioCopy: document.getElementById("btnStudioCopy"),
  btnStudioCopyLabel: document.getElementById("btnStudioCopyLabel"),
  btnStudioSave: document.getElementById("btnStudioSave"),
  btnStudioReveal: document.getElementById("btnStudioReveal"),
  btnStudioRetry: document.getElementById("btnStudioRetry"),
  studioFeedback: document.getElementById("studioFeedback"),
  studioThinkingDots: document.getElementById("studioThinkingDots"),
  studioFeedbackText: document.getElementById("studioFeedbackText"),
  studioEngineLine: document.getElementById("studioEngineLine"),
  studioChecksLine: document.getElementById("studioChecksLine"),

  // Stitch A4 UI
  stitchLayoutGroup: document.getElementById("stitchLayoutGroup"),
  btnSwapSlots: document.getElementById("btnSwapSlots"),
  btnClearStitch: document.getElementById("btnClearStitch"),
  slotFrontCard: document.getElementById("slotFrontCard"),
  slotBackCard: document.getElementById("slotBackCard"),
  slotFrontDrop: document.getElementById("slotFrontDrop"),
  slotBackDrop: document.getElementById("slotBackDrop"),
  slotFrontPlaceholder: document.getElementById("slotFrontPlaceholder"),
  slotBackPlaceholder: document.getElementById("slotBackPlaceholder"),
  slotFrontImg: document.getElementById("slotFrontImg"),
  slotBackImg: document.getElementById("slotBackImg"),
  btnFrontPick: document.getElementById("btnFrontPick"),
  btnFrontPaste: document.getElementById("btnFrontPaste"),
  btnFrontRotate: document.getElementById("btnFrontRotate"),
  btnFrontCrop: document.getElementById("btnFrontCrop"),
  btnBackPick: document.getElementById("btnBackPick"),
  btnBackPaste: document.getElementById("btnBackPaste"),
  btnBackRotate: document.getElementById("btnBackRotate"),
  btnBackCrop: document.getElementById("btnBackCrop"),
  stitchScaleRange: document.getElementById("stitchScaleRange"),
  stitchScaleVal: document.getElementById("stitchScaleVal"),
  stitchBorderGroup: document.getElementById("stitchBorderGroup"),
  stitchRemoveBGGroup: document.getElementById("stitchRemoveBGGroup"),

  a4Paper: document.getElementById("a4Paper"),
  a4PreviewFront: document.getElementById("a4PreviewFront"),
  a4PreviewBack: document.getElementById("a4PreviewBack"),
  a4EmptyNote: document.getElementById("a4EmptyNote"),
  a4ResultImg: document.getElementById("a4ResultImg"),

  slotCropOverlay: document.getElementById("slotCropOverlay"),
  slotCropTitle: document.getElementById("slotCropTitle"),
  btnSlotCropReset: document.getElementById("btnSlotCropReset"),
  btnSlotCropDone: document.getElementById("btnSlotCropDone"),
  slotCropWrap: document.getElementById("slotCropWrap"),
  slotCropImg: document.getElementById("slotCropImg"),
  slotCropBox: document.getElementById("slotCropBox"),

  stitchRuleWrap: document.getElementById("stitchRuleWrap"),
  ruleInputStitch: document.getElementById("ruleInputStitch"),
  btnStitchRun: document.getElementById("btnStitchRun"),
  btnCancelStitch: document.getElementById("btnCancelStitch"),
  stitchResultActions: document.getElementById("stitchResultActions"),
  btnStitchCopy: document.getElementById("btnStitchCopy"),
  btnStitchCopyLabel: document.getElementById("btnStitchCopyLabel"),
  btnStitchSave: document.getElementById("btnStitchSave"),
  btnStitchReveal: document.getElementById("btnStitchReveal"),
  stitchFeedback: document.getElementById("stitchFeedback"),
  stitchThinkingDots: document.getElementById("stitchThinkingDots"),
  stitchFeedbackText: document.getElementById("stitchFeedbackText"),
  stitchChecksLine: document.getElementById("stitchChecksLine"),
};

// Soft warm water-droplet Web Audio synthesizer
let audioCtx = null;
function getAudioCtx() {
  if (state.soundEnabled === "off") return null;
  const AC = window.AudioContext || window.webkitAudioContext;
  if (!AC) return null;
  if (!audioCtx) audioCtx = new AC();
  if (audioCtx.state === "suspended") audioCtx.resume().catch(() => {});
  return audioCtx;
}

function playDroplet({ startHz, endHz, durationMs, delayMs = 0, peakGain = 0.075, cutoffHz = 980 }) {
  try {
    const ctx = getAudioCtx();
    if (!ctx) return;
    const t0 = ctx.currentTime + delayMs / 1000;
    const dur = durationMs / 1000;
    const osc = ctx.createOscillator();
    const filter = ctx.createBiquadFilter();
    const gain = ctx.createGain();
    osc.type = "sine";
    osc.frequency.setValueAtTime(startHz, t0);
    osc.frequency.exponentialRampToValueAtTime(Math.max(40, endHz), t0 + dur * 0.88);
    filter.type = "lowpass";
    filter.frequency.setValueAtTime(cutoffHz, t0);
    filter.Q.setValueAtTime(0.65, t0);
    gain.gain.setValueAtTime(0.0001, t0);
    gain.gain.linearRampToValueAtTime(peakGain, t0 + 0.008);
    gain.gain.exponentialRampToValueAtTime(0.0001, t0 + dur);
    osc.connect(filter);
    filter.connect(gain);
    gain.connect(ctx.destination);
    osc.start(t0);
    osc.stop(t0 + dur + 0.02);
  } catch (_) {}
}

function soundCue(kind) {
  if (state.soundEnabled === "off") return;
  switch (kind) {
    case "hover":
      playDroplet({ startHz: 250, endHz: 340, durationMs: 68, peakGain: 0.028, cutoffHz: 820 });
      break;
    case "drop":
      playDroplet({ startHz: 290, endHz: 510, durationMs: 115, peakGain: 0.072, cutoffHz: 940 });
      break;
    case "start":
      playDroplet({ startHz: 240, endHz: 390, durationMs: 110, peakGain: 0.055, cutoffHz: 860 });
      break;
    case "done":
      playDroplet({ startHz: 320, endHz: 540, durationMs: 115, delayMs: 0, peakGain: 0.074, cutoffHz: 1020 });
      playDroplet({ startHz: 430, endHz: 690, durationMs: 145, delayMs: 78, peakGain: 0.068, cutoffHz: 1080 });
      break;
    case "copy":
      playDroplet({ startHz: 380, endHz: 620, durationMs: 105, peakGain: 0.065, cutoffHz: 980 });
      break;
    case "error":
      playDroplet({ startHz: 220, endHz: 145, durationMs: 125, peakGain: 0.055, cutoffHz: 700 });
      break;
  }
}

// Reusable interactive normalized crop-box controller
class CropController {
  constructor(wrapEl, boxEl, imgEl, badgeEl, onChange) {
    this.wrapEl = wrapEl;
    this.boxEl = boxEl;
    this.imgEl = imgEl;
    this.badgeEl = badgeEl;
    this.onChange = onChange;
    this.rect = DEFAULT_CROP();
    this.aspect = 0; // 0 = free
    this.natW = 0;
    this.natH = 0;
    this.drag = null;
    this.wire();
  }

  setRect(rect, natW, natH) {
    this.rect = rect ? { ...rect } : DEFAULT_CROP();
    if (natW) this.natW = natW;
    if (natH) this.natH = natH;
    this.render();
  }

  setAspect(aspect) {
    this.aspect = aspect || 0;
    if (this.aspect > 0 && this.natW > 0 && this.natH > 0) {
      const imgAspect = this.natW / this.natH;
      const targetNormRatio = this.aspect / imgAspect; // w_norm / h_norm
      let nw = this.rect.w;
      let nh = nw / targetNormRatio;
      if (nh > 1) {
        nh = 1;
        nw = nh * targetNormRatio;
      }
      if (nw > 1) {
        nw = 1;
        nh = nw / targetNormRatio;
      }
      this.rect.x = Math.max(0, Math.min(1 - nw, this.rect.x));
      this.rect.y = Math.max(0, Math.min(1 - nh, this.rect.y));
      this.rect.w = nw;
      this.rect.h = nh;
      this.render();
      this.onChange(this.rect);
    }
  }

  render() {
    const r = this.rect;
    this.boxEl.style.left = (r.x * 100).toFixed(3) + "%";
    this.boxEl.style.top = (r.y * 100).toFixed(3) + "%";
    this.boxEl.style.width = (r.w * 100).toFixed(3) + "%";
    this.boxEl.style.height = (r.h * 100).toFixed(3) + "%";
    if (this.badgeEl && this.natW > 0 && this.natH > 0) {
      const pw = Math.max(1, Math.round(r.w * this.natW));
      const ph = Math.max(1, Math.round(r.h * this.natH));
      this.badgeEl.textContent = `${pw}×${ph}`;
    }
  }

  wire() {
    this.boxEl.addEventListener("mousedown", (e) => {
      e.preventDefault();
      e.stopPropagation();
      const handle = e.target.dataset?.handle || "move";
      const bounds = this.wrapEl.getBoundingClientRect();
      if (bounds.width <= 0 || bounds.height <= 0) return;
      this.drag = {
        mode: handle,
        startX: e.clientX,
        startY: e.clientY,
        bounds,
        orig: { ...this.rect },
      };
    });

    window.addEventListener("mousemove", (e) => {
      if (!this.drag) return;
      const d = this.drag;
      const dx = (e.clientX - d.startX) / d.bounds.width;
      const dy = (e.clientY - d.startY) / d.bounds.height;
      const o = d.orig;
      const minSize = 0.06;
      let next = { ...o };

      if (d.mode === "move") {
        next.x = Math.max(0, Math.min(1 - o.w, o.x + dx));
        next.y = Math.max(0, Math.min(1 - o.h, o.y + dy));
      } else {
        let left = o.x;
        let top = o.y;
        let right = o.x + o.w;
        let bottom = o.y + o.h;

        if (d.mode.includes("w")) left = Math.max(0, Math.min(right - minSize, o.x + dx));
        if (d.mode.includes("e")) right = Math.min(1, Math.max(left + minSize, o.x + o.w + dx));
        if (d.mode.includes("n")) top = Math.max(0, Math.min(bottom - minSize, o.y + dy));
        if (d.mode.includes("s")) bottom = Math.min(1, Math.max(top + minSize, o.y + o.h + dy));

        let nw = right - left;
        let nh = bottom - top;
        if (this.aspect > 0 && d.bounds.height > 0) {
          const pxRatio = d.bounds.width / d.bounds.height;
          const normRatio = this.aspect / pxRatio;
          nh = nw / normRatio;
          if (top + nh > 1) {
            nh = 1 - top;
            nw = nh * normRatio;
          }
          if (left + nw > 1) {
            nw = 1 - left;
            nh = nw / normRatio;
          }
          if (d.mode.includes("w")) left = right - nw;
          if (d.mode.includes("n")) top = bottom - nh;
          left = Math.max(0, left);
          top = Math.max(0, top);
        }
        next = { x: left, y: top, w: Math.max(minSize, nw), h: Math.max(minSize, nh) };
      }

      this.rect = next;
      this.render();
      this.onChange(this.rect);
    });

    window.addEventListener("mouseup", () => {
      this.drag = null;
    });
  }
}

const singleCropCtrl = new CropController(
  el.singleCropWrap,
  el.singleCropBox,
  el.singleCropImg,
  el.singleCropBadge,
  (r) => {
    if (state.singleStage === "postcrop") {
      state.postCrop = { ...r };
    } else {
      state.preCrop = { ...r };
    }
  }
);

const slotCropCtrl = new CropController(
  el.slotCropWrap,
  el.slotCropBox,
  el.slotCropImg,
  null,
  (r) => {
    if (state.stitch.editingSlot === "back") {
      state.stitch.backCrop = { ...r };
    } else if (state.stitch.editingSlot === "front") {
      state.stitch.frontCrop = { ...r };
    }
  }
);

function syncProcessingLock(anyProcessing) {
  el.notchCard.classList.toggle("is-processing-lock", anyProcessing);
  if (el.ferrisOrbitLayer) el.ferrisOrbitLayer.classList.toggle("is-processing-lock", anyProcessing);

  el.notchCard.querySelectorAll("button, input").forEach((ctrl) => {
    if (ctrl.classList.contains("cancel-allow")) {
      ctrl.disabled = false;
      return;
    }
    if (anyProcessing) {
      if (!ctrl.dataset.wasDisabledSet) {
        ctrl.dataset.wasDisabled = ctrl.disabled ? "1" : "0";
        ctrl.dataset.wasDisabledSet = "1";
      }
      ctrl.disabled = true;
    } else if (ctrl.dataset.wasDisabledSet === "1") {
      ctrl.disabled = ctrl.dataset.wasDisabled === "1";
      delete ctrl.dataset.wasDisabled;
      delete ctrl.dataset.wasDisabledSet;
    }
  });

  if (el.btnCancelCompact) el.btnCancelCompact.classList.toggle("hidden", !anyProcessing);
  if (el.btnCancelStudio) el.btnCancelStudio.classList.toggle("hidden", !anyProcessing || state.studioTool === "stitch");
  if (el.btnCancelStitch) el.btnCancelStitch.classList.toggle("hidden", !state.processing || state.studioTool !== "stitch");
}

function syncPeekVisuals() {
  const batchBusy = (state.batch.queued + state.batch.running) > 0;
  const anyProcessing = state.processing || batchBusy;
  const showThinking = anyProcessing && !state.expanded;
  const showAttention = !anyProcessing && state.attention && !state.expanded;
  const showDone = !anyProcessing && !showAttention && state.bulging && !state.expanded;
  const showIdle = !showThinking && !showAttention && !showDone;

  el.notchCard.classList.toggle("processing", anyProcessing);
  el.notchCard.classList.toggle("attention", showAttention);
  el.notchCard.classList.toggle("bulging", showDone);
  el.peekIdlePill.classList.toggle("hidden", !showIdle);
  el.peekThinking.classList.toggle("hidden", !showThinking);
  el.peekAttention.classList.toggle("hidden", !showAttention);
  el.peekDone.classList.toggle("hidden", !showDone);
  syncProcessingLock(anyProcessing);

  if (batchBusy && showThinking) {
    const pct = Math.round(state.batch.overallPct || 0);
    const curStep = Math.min((state.batch.done || 0) + 1, state.batch.total || 1);
    el.peekThinkingLabel.textContent = `${stageLabelForPct(pct)} · ${curStep}/${state.batch.total} · ${pct}%`;
  } else if (showThinking && !state.processing) {
    el.peekThinkingLabel.textContent = "Analyzing image";
  }

  renderFerrisOrbit();

  if (window.bbpSetPeekSize) {
    if (showDone) {
      window.bbpSetPeekSize(304, 58);
    } else if (showAttention) {
      window.bbpSetPeekSize(330, 38);
    } else if (showThinking) {
      window.bbpSetPeekSize(308, 34);
    } else {
      window.bbpSetPeekSize(96, 22);
    }
  }
}

function clearAttention() {
  if (state.attentionTimer) {
    clearTimeout(state.attentionTimer);
    state.attentionTimer = null;
  }
  if (state.attention) {
    state.attention = false;
    syncPeekVisuals();
  }
}

function triggerAttention(msg) {
  clearDoneBulge();
  clearAttention();
  el.peekAttnText.textContent = msg || "Attention needed";
  state.attention = true;
  syncPeekVisuals();
  state.attentionTimer = setTimeout(() => {
    state.attentionTimer = null;
    state.attention = false;
    syncPeekVisuals();
  }, 2800);
}

function clearDoneBulge() {
  if (state.bulgeTimer) {
    clearTimeout(state.bulgeTimer);
    state.bulgeTimer = null;
  }
  state._signInBulge = false;
  if (state.bulging) {
    state.bulging = false;
    syncPeekVisuals();
  }
}

function triggerDoneBulge(resp) {
  clearAttention();
  clearDoneBulge();
  if (state.expanded) return;

  const mark = el.peekDoneBadge.querySelector(".material-symbols-rounded");
  if (mark) mark.textContent = "check";
  el.peekDoneSub.classList.remove("peek-code");

  const r = resp.result || {};
  el.peekDoneBadge.classList.toggle("warn", !resp.clipboardCopied);
  el.peekDoneTitle.textContent = resp.clipboardCopied ? "Copied to clipboard" : "Done — ready to copy";
  if (resp.fromCopyAction) {
    const dims = r.outputWidth && r.outputHeight ? `${r.outputWidth}×${r.outputHeight}` : "";
    const size = r.outputBytes ? formatBytes(r.outputBytes) : "";
    const fmt = r.outputFormat ? String(r.outputFormat).toUpperCase() : "";
    el.peekDoneSub.textContent = [dims, size, fmt].filter(Boolean).join(" · ") || "Ready to paste";
  } else {
    el.peekDoneSub.textContent = `${r.outputWidth}×${r.outputHeight} · ${formatBytes(r.outputBytes)} · ${r.elapsedMs} ms`;
  }

  state.bulging = true;
  syncPeekVisuals();

  state.bulgeTimer = setTimeout(() => {
    state.bulgeTimer = null;
    state.bulging = false;
    syncPeekVisuals();
  }, 2100);
}

function triggerSignInBulge(code) {
  clearAttention();
  clearDoneBulge();
  if (state.expanded) return;

  const mark = el.peekDoneBadge.querySelector(".material-symbols-rounded");
  if (mark) mark.textContent = "vpn_key";
  el.peekDoneBadge.classList.add("warn");
  el.peekDoneTitle.textContent = "Enter code in browser";
  el.peekDoneSub.classList.add("peek-code");
  el.peekDoneSub.textContent = code || "";

  state.bulging = true;
  state._signInBulge = true;
  syncPeekVisuals();
}

function showSignInCompleteBulge() {
  clearAttention();
  clearDoneBulge();
  if (state.expanded) return;

  const mark = el.peekDoneBadge.querySelector(".material-symbols-rounded");
  if (mark) mark.textContent = "check";
  el.peekDoneBadge.classList.remove("warn");
  el.peekDoneSub.classList.remove("peek-code");
  el.peekDoneTitle.textContent = "Sign in complete";
  el.peekDoneSub.textContent = "Welcome to Sizzie";

  state.bulging = true;
  syncPeekVisuals();

  state.bulgeTimer = setTimeout(() => {
    state.bulgeTimer = null;
    state.bulging = false;
    syncPeekVisuals();
  }, 2100);
}

async function showDownloadSavedBulge(fileName) {
  clearAttention();
  clearDoneBulge();
  window.__setNotchExpanded(false);
  await window.bbpSuppressHoverUntilExit();
  await waitForCollapseFlush();
  window.__setNotchExpanded(false);

  const mark = el.peekDoneBadge.querySelector(".material-symbols-rounded");
  if (mark) mark.textContent = "download_done";
  el.peekDoneBadge.classList.remove("warn");
  el.peekDoneSub.classList.remove("peek-code");
  el.peekDoneTitle.textContent = "Download saved";
  el.peekDoneSub.textContent = fileName || "Invoice PDF saved";

  state.bulging = true;
  syncPeekVisuals();
  state.bulgeTimer = setTimeout(() => {
    state.bulgeTimer = null;
    state.bulging = false;
    syncPeekVisuals();
  }, 3000);
}

window.__setNotchExpanded = function (open) {
  const next = !!open;
  const changed = state.expanded !== next;
  state.expanded = next;
  el.notchCard.classList.toggle("expanded", state.expanded);
  document.documentElement.classList.toggle("notch-open", state.expanded);
  if (state.expanded) {
    if (!state._signInBulge) clearDoneBulge();
    clearAttention();
    state._pendingCopyBulge = null;
    if (changed) soundCue("hover");
  }
  syncPeekVisuals();
  syncArcZone(currentCardWidth());
  syncAutoOrbitLoop();
  if (!state.expanded && changed && !state.pickingFile && state._pendingCopyBulge) {
    const pending = state._pendingCopyBulge;
    state._pendingCopyBulge = null;
    if (Date.now() - pending.at <= 5000) {
      triggerDoneBulge(pending.resp);
    }
  }
};

window.__bbpBrowserSignInDone = function () {
  showSignInCompleteBulge();
  (async () => {
    try {
      if (window.bbpGetAccountState) {
        state.account = await window.bbpGetAccountState();
      }
    } catch (err) {
      // Keep the current account state if the refresh fails.
    }
    renderAccountAndBilling();
    soundCue("tick");
  })();
};

function setPinned(next, syncNative = true) {
  state.pinned = Boolean(next);
  [el.btnPin, el.btnStudioPin].forEach((b) => {
    if (!b) return;
    b.classList.toggle("active", state.pinned);
    b.classList.toggle("pinned", state.pinned);
    b.title = state.pinned ? "Pinned open — click or press Esc to unpin" : "Pin open";
  });
  if (syncNative) {
    window.bbpSetAlwaysOnTop(state.pinned);
  }
}

window.__bbpDismiss = function (force) {
  if (state.modelModalOpen) openModelModal(false);
  if (state.guideOpen) openGuide(false);
  state.waitingForInput = false;
  state.loading = false;
  const tag = document.activeElement?.tagName;
  if (tag === "INPUT" || tag === "SELECT") document.activeElement.blur();
  window.bbpSetInteractionLock(false);
  if (force && state.pinned) {
    setPinned(false, true);
  }
  if (force || !state.pinned) {
    window.bbpSetExpanded(false);
  }
};

window.__bbpHoverOut = function () {
  const tag = document.activeElement?.tagName;
  if (tag === "INPUT" || tag === "SELECT") document.activeElement.blur();
  if (!state.waitingForInput && !state.loading && !state.studioMode) {
    window.bbpSetInteractionLock(false);
  }
};

function formatBytes(bytes) {
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  return (bytes / 1024).toFixed(1) + " KB";
}

function syncRuleInputs(val) {
  state.ruleText = val;
  if (el.ruleInputIdle.value !== val) el.ruleInputIdle.value = val;
  if (el.ruleInputActive.value !== val) el.ruleInputActive.value = val;
  if (el.ruleInputStudio.value !== val) el.ruleInputStudio.value = val;
}

function setFeedback(kind, msg) {
  const invalid = kind === "err";
  el.idleRuleWrap.classList.toggle("invalid", invalid);
  el.activeRuleWrap.classList.toggle("invalid", invalid);
  el.studioRuleWrap.classList.toggle("invalid", invalid);

  el.liveLine.classList.remove("hint", "err");
  el.studioFeedback.classList.remove("hint", "err");
  if (kind === "hint" || kind === "err") {
    el.liveLine.classList.add(kind);
    el.studioFeedback.classList.add(kind);
  }
  el.liveLineText.textContent = msg;
  el.liveLine.removeAttribute("title");
  el.studioFeedbackText.textContent = msg;
  el.studioFeedback.removeAttribute("title");
  if (kind !== "ok") {
    setHoverCue(el.liveLine, "");
    setHoverCue(el.studioFeedback, "");
  }

  el.idleFeedback.classList.remove("hint", "err");
  if (kind === "hint" || kind === "err") {
    el.idleFeedback.classList.remove("hidden");
    el.idleFeedback.classList.add(kind);
    el.idleFeedbackText.textContent = msg;
    el.idleFeedback.title = msg;
  } else {
    el.idleFeedback.classList.add("hidden");
  }
}

async function validateRuleLive() {
  const trimmed = state.ruleText.trim();
  if (!trimmed) {
    setFeedback("hint", "Example: 200x230 20-50kb jpg · or pick a preset");
    syncCardDimensions();
    return;
  }
  const res = await window.bbpParseRule(state.ruleText);
  if (res.ok) {
    setFeedback("ok", res.spec.summary);
  } else {
    setFeedback("err", res.error);
  }
  syncCardDimensions();
}

async function validateStitchRuleLive() {
  const txt = el.ruleInputStitch.value.trim();
  state.stitch.ruleText = txt;
  if (!txt) {
    el.stitchRuleWrap.classList.remove("invalid");
    el.stitchFeedback.classList.remove("err");
    el.stitchFeedback.classList.add("hint");
    el.stitchFeedbackText.textContent = "Default: A4 Portrait (1240x1754) <= 300 KB JPG";
    return;
  }
  const res = await window.bbpParseRule(txt);
  el.stitchRuleWrap.classList.toggle("invalid", !res.ok);
  el.stitchFeedback.classList.remove("hint", "err");
  if (res.ok) {
    el.stitchFeedbackText.textContent = res.spec.summary;
  } else {
    el.stitchFeedback.classList.add("err");
    el.stitchFeedbackText.textContent = res.error;
  }
}

function renderPresets() {
  el.presetRow.innerHTML = "";
  el.studioPresetList.innerHTML = "";
  const cur = (state.studioTool === "stitch" ? state.stitch.ruleText : state.ruleText).trim().toLowerCase();

  for (const p of state.presets) {
    const isActive = cur === p.rule.toLowerCase();

    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "preset-chip" + (isActive ? " active" : "");
    btn.textContent = p.label;
    btn.title = p.description;
    btn.addEventListener("click", () => applyPreset(p));
    el.presetRow.appendChild(btn);

    const sBtn = document.createElement("button");
    sBtn.type = "button";
    sBtn.className = "sidebar-preset-btn" + (isActive ? " active" : "");
    sBtn.textContent = p.label;
    sBtn.title = p.description;
    sBtn.addEventListener("click", () => applyPreset(p));
    el.studioPresetList.appendChild(sBtn);
  }
}

function applyPreset(p) {
  if (p.id === "a4-id") {
    el.ruleInputStitch.value = p.rule;
    state.stitch.ruleText = p.rule;
    validateStitchRuleLive();
    setStudioMode(true, "stitch");
    renderPresets();
    if (state.stitch.front && state.stitch.back) runStitchA4();
    return;
  }
  syncRuleInputs(p.rule);
  validateRuleLive();
  renderPresets();
  if (state.studioMode && state.studioTool === "stitch") {
    setStudioTool("single");
  }
  if (state.hasImage) runProcess();
}

function commitRuleFromVisibleInput() {
  const activeInp = state.studioMode
    ? el.ruleInputStudio
    : state.hasImage
      ? el.ruleInputActive
      : el.ruleInputIdle;
  if (activeInp && activeInp.value.trim() !== "") {
    syncRuleInputs(activeInp.value);
  }
  return state.ruleText;
}

function currentProcessOptions(variation = 0) {
  const ruleText = commitRuleFromVisibleInput();
  return {
    ruleText,
    modelId: state.modelId,
    ttaMode: state.ttaMode === "on",
    upscaleMode: state.upscaleMode,
    fitMode: state.fitMode,
    focusX: 0.5,
    focusY: 0.36,
    preCrop: isFullCrop(state.preCrop) ? null : state.preCrop,
    rotateDeg: state.rotateDeg,
    removeBg: state.removeBG,
    faceRestore: state.faceRestore,
    variation,
  };
}

function orbitMaxSide() {
  return state.studioMode ? 1 : 2;
}

function orbitXOffset(cardW, absStep) {
  const half = (cardW || 548) / 2;
  const maxByViewport = Math.max(half + 78, Math.floor(window.innerWidth / 2) - 78);
  const raw = half + 84 + (absStep - 1) * 44;
  return Math.min(raw, maxByViewport);
}

function orbitBaseY() {
  return state.studioMode ? 216 : 92;
}

function orbitWallX(cardW) {
  const half = (cardW || 548) / 2;
  return Math.max(96, half - 32);
}

function currentCardWidth() {
  if (state.studioMode) return 840;
  return 548;
}

function syncArcZone(cardW) {
  if (!window.bbpSetArcZone) return;
  const n = (state.batch && state.batch.total) || 0;
  if (!state.expanded || n <= 1 || state.studioTool === "stitch" || state.studioTool === "settings") {
    window.bbpSetArcZone(0, 0);
    return;
  }
  const maxStep = Math.min(orbitMaxSide(), Math.floor(n / 2));
  const outerX = orbitXOffset(cardW, Math.max(1, maxStep));
  const wingW = Math.min(window.innerWidth, Math.round((outerX + 80) * 2));
  const wingH = state.studioMode ? 330 : 225;
  window.bbpSetArcZone(wingW, wingH);
}

function syncCardDimensions() {
  const w = currentCardWidth();
  let h = state.hasImage ? 286 : 198;
  if (state.studioMode) {
    h = 596;
  } else {
    if (!state.hasImage && !el.idleFeedback.classList.contains("hidden")) h += 32;
    if (!el.presetsDrawer.classList.contains("hidden")) h += 44;
    if (!el.optionsDrawer.classList.contains("hidden")) h += 92;
  }
  document.documentElement.style.setProperty("--card-w", w + "px");
  document.documentElement.style.setProperty("--card-h", h + "px");
  window.bbpResize(w, h);
  syncArcZone(w);
}

function updateInteractionLock() {
  const keepOpen = state.waitingForInput || state.loading || state.studioMode;
  window.bbpSetInteractionLock(Boolean(keepOpen && !state.processing));
}

function setStudioTool(tool) {
  const next = tool === "stitch" || tool === "settings" ? tool : "single";
  if (next !== "settings") {
    state.lastWorkspaceTool = next;
  }
  state.studioTool = next;
  const isSettings = next === "settings";
  if (el.studioColumns) {
    el.studioColumns.classList.toggle("settings-mode", isSettings);
  }
  if (el.sidebarSettings) {
    el.sidebarSettings.setAttribute("aria-hidden", isSettings ? "false" : "true");
  }
  el.navSingle.classList.toggle("active", next === "single");
  el.navStitch.classList.toggle("active", next === "stitch");
  el.paneSingle.classList.toggle("hidden", next !== "single");
  el.paneStitch.classList.toggle("hidden", next !== "stitch");
  if (el.paneSettings) {
    el.paneSettings.classList.toggle("hidden", !isSettings);
  }
  if (el.btnTopSettings) {
    el.btnTopSettings.classList.toggle("active", isSettings);
  }
  if (!isSettings) {
    renderPresets();
  }
  syncCardDimensions();
  if (next === "single") {
    renderStudioSingle();
  } else if (next === "stitch") {
    renderStitchPreview();
  } else {
    setSettingsTab(state.settingsTab || "account");
  }
  renderFerrisOrbit();
}

function setStudioMode(open, tool) {
  hideHoverCue();
  state.studioMode = !!open;
  el.notchCard.classList.toggle("studio-mode", state.studioMode);
  document.documentElement.classList.toggle("studio-open", state.studioMode);
  el.studioBody.classList.toggle("hidden", !state.studioMode);
  if (state.studioMode) {
    if (tool) state.studioTool = tool;
    setStudioTool(state.studioTool);
    window.bbpSetExpanded(true);
  }
  syncCardDimensions();
  updateInteractionLock();
  renderFerrisOrbit();
  if (state.dotSwirlStudio && el.studioDotVeil && !el.studioDotVeil.classList.contains("hidden")) {
    requestAnimationFrame(() => state.dotSwirlStudio.resize());
  }
  if (state.dotSwirlCompact && el.compactDotVeil && !el.compactDotVeil.classList.contains("hidden")) {
    requestAnimationFrame(() => state.dotSwirlCompact.resize());
  }
}

function setSingleStage(stage) {
  if (stage === "compare" && !state.hasResult) stage = "precrop";
  if (stage === "postcrop" && !state.hasResult) stage = "precrop";
  state.singleStage = stage;

  el.singleStageTabs.querySelectorAll(".seg-btn").forEach((b) => {
    b.classList.toggle("active", b.dataset.stage === stage);
  });
  renderStudioSingle();
}

function setRotatedPreviewImg(imgEl, url, deg, onReady) {
  const norm = ((deg % 360) + 360) % 360;
  imgEl.style.transform = "";
  if (norm === 0) {
    imgEl.onload = () => onReady && onReady();
    imgEl.src = url;
    return;
  }
  const srcImg = new Image();
  srcImg.onload = () => {
    const swap = norm === 90 || norm === 270;
    const cw = swap ? srcImg.naturalHeight : srcImg.naturalWidth;
    const ch = swap ? srcImg.naturalWidth : srcImg.naturalHeight;
    const canvas = document.createElement("canvas");
    canvas.width = cw;
    canvas.height = ch;
    const ctx = canvas.getContext("2d");
    ctx.translate(cw / 2, ch / 2);
    ctx.rotate((norm * Math.PI) / 180);
    ctx.drawImage(srcImg, -srcImg.naturalWidth / 2, -srcImg.naturalHeight / 2);
    imgEl.onload = () => onReady && onReady();
    imgEl.src = canvas.toDataURL("image/png");
  };
  srcImg.src = url;
}

function syncSoundButtons() {
  const muted = state.soundEnabled === "off";
  document.querySelectorAll(`.seg-group[data-group="soundEnabled"] .seg-btn`).forEach((b) => {
    b.classList.toggle("active", b.dataset.val === state.soundEnabled);
  });
  if (el.studioSoundIcon) {
    el.studioSoundIcon.textContent = muted ? "volume_off" : "volume_up";
    el.btnStudioSound.title = muted ? "Muted — click to turn sound on" : "Sound on — click to mute";
    el.btnStudioSound.classList.toggle("active", !muted);
  }
}

function setThinkingIndicators(on) {
  el.compactThinkingDots.classList.toggle("hidden", !on);
  el.studioThinkingDots.classList.toggle("hidden", !on);
  el.stitchThinkingDots.classList.toggle("hidden", !on);
}

function ensureDotSwirls() {
  if (typeof window.DotMatrixSwirlOverlay !== "function") return;
  if (!state.dotSwirlCompact && el.compactDotVeil) {
    state.dotSwirlCompact = new window.DotMatrixSwirlOverlay(el.compactDotVeil, {
      spacing: 9.5,
      minRadius: 0.40,
      maxRadius: 1.62,
    });
  }
  if (!state.dotSwirlStudio && el.studioDotVeil) {
    state.dotSwirlStudio = new window.DotMatrixSwirlOverlay(el.studioDotVeil, {
      spacing: 12,
      minRadius: 0.45,
      maxRadius: 1.85,
    });
  }
}

function setDotVeils(on) {
  const active = Boolean(on);
  ensureDotSwirls();
  if (el.compactDotVeil) el.compactDotVeil.classList.toggle("hidden", !active);
  if (el.studioDotVeil) el.studioDotVeil.classList.toggle("hidden", !active);
  if (el.compareWrap) el.compareWrap.classList.toggle("is-processing-img", active);
  if (el.studioCompareWrap) el.studioCompareWrap.classList.toggle("is-processing-img", active);
  if (el.studioCanvas) el.studioCanvas.classList.toggle("is-processing-img", active);

  if (state.dotSwirlCompact) {
    if (active) state.dotSwirlCompact.start();
    else state.dotSwirlCompact.stop();
  }
  if (state.dotSwirlStudio) {
    if (active) state.dotSwirlStudio.start();
    else state.dotSwirlStudio.stop();
  }
}

function resetSingleToInitial(skipBatchRemove = false) {
  if (!skipBatchRemove && state.batch && state.batch.total > 0) {
    const active = activeBatchJob();
    if (active) {
      window.bbpRemoveBatchJob(active.id).then(applyBatchSnapshot).catch(() => {});
      return;
    }
  }
  clearDoneBulge();
  clearPendingCopyState();
  state.hasImage = false;
  state.hasResult = false;
  state.sourceInfo = null;
  state.lastResp = null;
  state.preCrop = DEFAULT_CROP();
  state.postCrop = DEFAULT_CROP();
  state.rotateDeg = 0;
  state.variation = 0;
  state.waitingForInput = false;
  state.singleStage = "precrop";
  state.lastActiveBatchId = "";
  state._hydratedJobKey = "";

  el.btnResetCompact.classList.add("hidden");
  el.btnResetSingle.classList.add("hidden");
  el.activeView.classList.add("hidden");
  el.idleView.classList.remove("hidden");
  clearPendingCopyState();
  el.resultBlock.classList.add("hidden");
  el.studioResultActions.classList.add("hidden");
  if (el.studioEngineLine) el.studioEngineLine.classList.add("hidden");
  clearResultHoverCues();
  setHoverCue(el.sourceMeta, "");
  el.checksLine.innerHTML = "";
  el.studioChecksLine.innerHTML = "";
  el.compareAfter.classList.add("hidden");
  el.compareLine.classList.add("hidden");
  clearCompareGestures();
  el.compareProgress.classList.add("hidden");
  el.studioCompareProgress.classList.add("hidden");
  el.studioCompareStatus.classList.add("hidden");
  setDotVeils(false);
  setThinkingIndicators(false);
  syncBatchControls();
  syncCompareZoom();
  el.imgBefore.removeAttribute("src");
  el.imgAfter.removeAttribute("src");
  el.singleCropImg.removeAttribute("src");
  el.studioImgBefore.removeAttribute("src");
  el.studioImgAfter.removeAttribute("src");
  el.optionsDrawer.classList.add("hidden");
  el.btnOptions.classList.remove("active");
  el.presetsDrawer.classList.add("hidden");
  el.presetsToggleText.textContent = "Presets +";

  el.btnRunActive.textContent = "Fix";
  el.btnStudioRun.textContent = "Fix";
  el.footerStatus.textContent = "";
  validateRuleLive();
  setSingleStage("precrop");
  syncCardDimensions();
  updateInteractionLock();
}

function resetStitchToInitial() {
  clearDoneBulge();
  state.stitch.front = null;
  state.stitch.back = null;
  state.stitch.frontCrop = DEFAULT_CROP();
  state.stitch.backCrop = DEFAULT_CROP();
  state.stitch.frontRotate = 0;
  state.stitch.backRotate = 0;
  state.stitch.editingSlot = null;
  state.stitch.hasResult = false;
  if (state.studioTool === "stitch") state.hasResult = false;

  el.slotCropOverlay.classList.add("hidden");
  el.slotFrontImg.removeAttribute("src");
  el.slotFrontImg.classList.add("hidden");
  el.slotFrontPlaceholder.classList.remove("hidden");
  el.slotBackImg.removeAttribute("src");
  el.slotBackImg.classList.add("hidden");
  el.slotBackPlaceholder.classList.remove("hidden");
  el.a4ResultImg.removeAttribute("src");
  el.a4ResultImg.classList.add("hidden");
  el.stitchResultActions.classList.add("hidden");
  el.stitchChecksLine.innerHTML = "";
  el.btnClearStitch.classList.add("hidden");
  el.btnStitchRun.textContent = "Stitch A4";
  validateStitchRuleLive();
  renderStitchPreview();
}

function renderStudioSingle() {
  const hasImg = state.hasImage && state.sourceInfo;
  const batchBusy = state.batch && (state.batch.queued + state.batch.running) > 0;
  const anyProcessing = state.processing || batchBusy;
  el.studioSingleEmpty.classList.toggle("hidden", hasImg);
  el.studioSingleHeading.classList.toggle("hidden", hasImg);
  el.singleStageTabs.classList.toggle("hidden", !hasImg);
  el.btnResetSingle.classList.toggle("hidden", !hasImg);
  el.cropToolbar.classList.toggle("hidden", !hasImg || anyProcessing || state.singleStage === "compare");
  el.btnStudioRun.disabled = !hasImg || anyProcessing;

  el.singleStageTabs.querySelectorAll(".seg-btn").forEach((b) => {
    const needResult = b.dataset.stage === "compare" || b.dataset.stage === "postcrop";
    b.disabled = anyProcessing || (needResult && !state.hasResult);
  });

  if (!hasImg) {
    el.singleCropStage.classList.add("hidden");
    el.studioCompareStage.classList.add("hidden");
    el.btnStudioRun.textContent = "Fix";
    return;
  }

  if (anyProcessing) {
    el.singleCropStage.classList.add("hidden");
    el.studioCompareStage.classList.remove("hidden");
    el.studioImgBefore.src = state.sourceInfo.previewUrl;
    el.studioCompareAfter.classList.add("hidden");
    el.studioCompareLine.classList.add("hidden");
    el.studioCompareZoomBar.classList.add("hidden");
    el.btnStudioRun.textContent = "Fixing";
    return;
  }

  if (state.singleStage === "compare" && state.hasResult && state.lastResp) {
    el.singleCropStage.classList.add("hidden");
    el.studioCompareStage.classList.remove("hidden");
    el.studioCompareAfter.classList.remove("hidden");
    el.studioCompareLine.classList.remove("hidden");
    el.studioImgBefore.src = state.lastResp.beforePreviewUrl || state.sourceInfo.previewUrl;
    el.studioImgAfter.src = state.lastResp.outputPreviewUrl;
    syncCompareZoom();
    clearCompareGestures();
    applySplit(0);
    el.btnStudioRun.textContent = "Fix";
    return;
  }

  el.studioCompareStage.classList.add("hidden");
  el.singleCropStage.classList.remove("hidden");

  if (state.singleStage === "postcrop" && state.hasResult && state.lastResp) {
    const r = state.lastResp.result;
    el.singleCropImg.style.transform = "";
    el.singleCropImg.src = state.lastResp.outputPreviewUrl;
    el.singleCropImg.onload = () => {
      singleCropCtrl.setRect(state.postCrop, r.outputWidth, r.outputHeight);
    };
    singleCropCtrl.setRect(state.postCrop, r.outputWidth, r.outputHeight);
    el.btnStudioRun.textContent = "Apply Crop";
    el.btnRotateSingle.classList.add("hidden");
  } else {
    const sw = (state.rotateDeg % 180 !== 0) ? state.sourceInfo.height : state.sourceInfo.width;
    const sh = (state.rotateDeg % 180 !== 0) ? state.sourceInfo.width : state.sourceInfo.height;
    setRotatedPreviewImg(el.singleCropImg, state.sourceInfo.previewUrl, state.rotateDeg, () => {
      singleCropCtrl.setRect(state.preCrop, sw, sh);
    });
    singleCropCtrl.setRect(state.preCrop, sw, sh);
    el.btnStudioRun.textContent = "Fix";
    el.btnRotateSingle.classList.remove("hidden");
  }
}

function showSource(info) {
  state.hasImage = true;
  state.hasResult = false;
  state.sourceInfo = info;
  state.lastResp = null;
  state.preCrop = DEFAULT_CROP();
  state.postCrop = DEFAULT_CROP();
  state.rotateDeg = 0;
  state.variation = 0;
  state.waitingForInput = true;
  clearDoneBulge();

  el.idleView.classList.add("hidden");
  el.activeView.classList.remove("hidden");
  el.btnResetCompact.classList.remove("hidden");
  el.btnResetSingle.classList.remove("hidden");
  el.resultBlock.classList.add("hidden");
  el.studioResultActions.classList.add("hidden");
  if (el.studioEngineLine) el.studioEngineLine.classList.add("hidden");
  el.studioChecksLine.innerHTML = "";

  el.imgBefore.src = info.previewUrl;
  el.imgAfter.removeAttribute("src");
  el.compareAfter.classList.add("hidden");
  el.compareLine.classList.add("hidden");
  clearCompareGestures();

  el.sourceMeta.textContent = `${info.fileName} · ${info.width}×${info.height}`;
  setHoverCue(el.sourceMeta, formatSourceHoverCue(info.fileName, info.width, info.height));
  clearResultHoverCues();
  el.footerStatus.textContent = "";
  syncCompareZoom();
  soundCue("drop");
  setSingleStage("precrop");
  syncCardDimensions();
  updateInteractionLock();
  window.bbpSetExpanded(true);
}

function clearCompareGestures() {
  if (state._swipeWheelTimer) {
    clearTimeout(state._swipeWheelTimer);
    state._swipeWheelTimer = null;
  }
  [el.compareWrap, el.studioCompareWrap].forEach((w) => {
    if (!w) return;
    w.classList.remove("is-swiping", "show-edge-before", "show-edge-after", "is-holding-before");
    delete w._edgeSwipe;
  });
}

function applySplit(pct) {
  const clamped = Math.max(0, Math.min(100, pct));
  state.splitPct = clamped;
  el.compareAfter.style.clipPath = `inset(0 0 0 ${clamped}%)`;
  el.compareLine.style.left = `${clamped}%`;
  el.studioCompareAfter.style.clipPath = `inset(0 0 0 ${clamped}%)`;
  el.studioCompareLine.style.left = `${clamped}%`;
}

function syncCompareZoom() {
  const actual = state.hasResult && state.compareZoom === "actual";
  el.compareWrap.classList.toggle("actual-size", actual);
  el.studioCompareWrap.classList.toggle("actual-size", actual);
  el.btnCompareScale.classList.toggle("hidden", !state.hasResult);
  el.studioCompareZoomBar.classList.toggle("hidden", !state.hasResult);
  if (state.hasResult) {
    el.btnCompareScale.textContent = actual ? "1:1 Real" : "Fit";
    el.compareZoomGroup.querySelectorAll(".seg-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.zoom === (actual ? "actual" : "fit"));
    });
  }
}

function currentConfigSignature() {
  const ruleText = commitRuleFromVisibleInput().trim().toLowerCase();
  return JSON.stringify({
    r: ruleText,
    m: state.modelId,
    t: state.ttaMode,
    u: state.upscaleMode,
    f: state.fitMode,
    d: state.rotateDeg,
    b: state.removeBG,
    fr: state.faceRestore,
    c: isFullCrop(state.preCrop) ? null : state.preCrop,
  });
}

function friendlyModelName(rawId, extraPassNote) {
  const clean = String(rawId || "").trim();
  const match = clean.match(/^([^\s(]+)(?:\s*\(([^)]+)\))?/);
  const slug = match ? match[1] : clean;
  const flags = [];
  if (extraPassNote) {
    const pm = extraPassNote.match(/(\d+)\s+pass(?:es)?/i);
    const n = pm ? parseInt(pm[1], 10) : 1;
    if (n > 1) flags.push(`${n}×`);
  }
  if (match && match[2]) {
    const modeFlag = match[2].replace(/\s*8x/i, "").trim();
    if (modeFlag) flags.push(modeFlag);
  }
  const mObj = (state.models || []).find((m) => m.id.toLowerCase() === slug.toLowerCase());
  const base = mObj ? mObj.label : slug;
  return flags.length ? `${base} (${flags.join(" ")})` : base;
}

function formatEngineLine(r) {
  const parts = [];
  const note = String(r.upscaleNote || "").trim();
  const segments = note.split(/\s*·\s*/).filter(Boolean);
  for (const seg of segments) {
    const m = seg.match(/^([^,]+?)\s+on\s+([^,]+?)(?:,\s*(.+))?$/i);
    if (m) {
      parts.push(friendlyModelName(m[1], m[3]));
      const gpu = m[2].trim().replace(/^Apple\s+/i, "");
      if (gpu) parts.push(gpu);
    } else if (/codeformer/i.test(seg)) {
      parts.push("Face AI");
    } else if (/apple vision document/i.test(seg)) {
      parts.push("Vision Card");
    } else if (/apple vision subject/i.test(seg)) {
      parts.push("Vision Subject");
    } else if (/bypassed/i.test(seg)) {
      parts.push("Fast resize");
    } else if (/fallback/i.test(seg)) {
      parts.push("Fallback resize");
    } else if (/^\d+\s+pass(?:es)?(?:\s+from\s+\d+x\d+)?$/i.test(seg)) {
      continue;
    } else if (/^pass\s*#(\d+)$/i.test(seg)) {
      const pm = seg.match(/^pass\s*#(\d+)$/i);
      parts.push(`Run #${pm[1]}`);
    } else {
      parts.push(seg);
    }
  }
  const timeStr = r.elapsedMs >= 1000
    ? `${(r.elapsedMs / 1000).toFixed(1)}s`
    : `${r.elapsedMs} ms`;
  parts.push(timeStr);
  return parts.join(" · ");
}

function hideHoverCue() {
  if (!el.hoverCue) return;
  el.hoverCue.classList.remove("visible");
  el.hoverCue.classList.add("hidden");
}

function positionHoverCue(anchor, clientX, clientY) {
  const tip = el.hoverCue;
  if (!tip || !el.notchCard || !anchor) return;
  const cardRect = el.notchCard.getBoundingClientRect();
  const rect = anchor.getBoundingClientRect();
  const tipW = tip.offsetWidth;
  const tipH = tip.offsetHeight;
  const pad = 12;

  const centerX = Number.isFinite(clientX) ? clientX : (rect.left + rect.width / 2);
  let left = centerX - tipW / 2;
  const minLeft = Math.max(pad, cardRect.left + 10);
  const maxLeft = Math.min(window.innerWidth - tipW - pad, Math.max(minLeft, cardRect.right - tipW - 10));
  left = Math.max(minLeft, Math.min(left, maxLeft));

  let top = Math.max(rect.bottom + 46, Number.isFinite(clientY) ? clientY + 56 : rect.bottom + 46);
  if (top + tipH > window.innerHeight - pad) {
    top = Math.max(pad, rect.top - tipH - 12);
  }

  tip.style.left = `${Math.round(left)}px`;
  tip.style.top = `${Math.round(top)}px`;
}

function setHoverCue(target, text) {
  if (!target) return;
  const clean = String(text || "").trim();
  target._hoverCueText = clean;
  target.classList.toggle("has-hover-cue", Boolean(clean));
  if (!clean && el.hoverCue && !el.hoverCue.classList.contains("hidden") && el.hoverCue._anchor === target) {
    hideHoverCue();
  }
}

function attachHoverCue(target) {
  if (!target || target._hoverCueBound) return;
  target._hoverCueBound = true;
  const show = (ev) => {
    const text = target._hoverCueText;
    if (!text || !el.hoverCue || target.classList.contains("hidden") || el.notchCard.classList.contains("is-processing-lock")) {
      hideHoverCue();
      return;
    }
    el.hoverCue._anchor = target;
    el.hoverCue.textContent = text;
    el.hoverCue.classList.remove("hidden");
    positionHoverCue(
      target,
      ev && Number.isFinite(ev.clientX) ? ev.clientX : NaN,
      ev && Number.isFinite(ev.clientY) ? ev.clientY : NaN
    );
    requestAnimationFrame(() => {
      if (el.hoverCue && !el.hoverCue.classList.contains("hidden")) {
        el.hoverCue.classList.add("visible");
      }
    });
  };
  target.addEventListener("mouseenter", show);
  target.addEventListener("mousemove", (ev) => {
    if (el.hoverCue && !el.hoverCue.classList.contains("hidden") && el.hoverCue._anchor === target) {
      positionHoverCue(target, ev.clientX, ev.clientY);
    }
  });
  target.addEventListener("mouseleave", hideHoverCue);
  target.addEventListener("pointerdown", hideHoverCue);
}

function clearResultHoverCues() {
  hideHoverCue();
  setHoverCue(el.engineLine, "");
  setHoverCue(el.studioEngineLine, "");
  setHoverCue(el.liveLine, "");
  setHoverCue(el.studioFeedback, "");
}

function formatSourceHoverCue(fileName, width, height) {
  if (!width || !height) return "";
  const label = fileName || "Input image";
  return `Original image: ${label} (${width} × ${height} px) before fixing or resizing.`;
}

function formatOutputHoverCue(resp) {
  if (!resp || !resp.result) return "";
  const r = resp.result;
  const fmt = String(r.outputFormat || "img").toUpperCase();
  const status = resp.clipboardCopied ? " — copied to clipboard." : " — ready to copy or save.";
  return `Final output: ${r.outputWidth} × ${r.outputHeight} px, ${formatBytes(r.outputBytes)} ${fmt}${status}`;
}

function formatEngineHoverCue(r) {
  if (!r) return "";
  const note = String(r.upscaleNote || "").trim();
  const timeStr = r.elapsedMs >= 1000
    ? `${(r.elapsedMs / 1000).toFixed(1)}s`
    : `${r.elapsedMs} ms`;
  const parts = [];
  let variationNum = 0;
  const segments = note.split(/\s*·\s*/).filter(Boolean);

  for (const seg of segments) {
    const m = seg.match(/^([^,]+?)\s+on\s+([^,]+?)(?:,\s*(.+))?$/i);
    if (m) {
      const rawModel = m[1].trim();
      const match = rawModel.match(/^([^\s(]+)(?:\s*\(([^)]+)\))?/);
      const slug = match ? match[1] : rawModel;
      const mObj = (state.models || []).find((x) => x.id.toLowerCase() === slug.toLowerCase());
      const modelLabel = mObj ? mObj.label : slug;
      const gpu = m[2].trim();
      const extra = m[3] || "";
      const passMatch = extra.match(/(\d+)\s+pass(?:es)?/i);
      const passes = passMatch ? parseInt(passMatch[1], 10) : 1;
      const hasTTA = Boolean(match && match[2] && /tta/i.test(match[2]));

      let sentence = `Enhanced sharpness with ${modelLabel} AI`;
      if (passes > 1 && hasTTA) {
        sentence += ` (ran ${passes} AI passes + 8× edge smoothing)`;
      } else if (passes > 1) {
        sentence += ` (ran ${passes} AI passes to reach full size)`;
      } else if (hasTTA) {
        sentence += ` with 8× edge smoothing (TTA)`;
      }
      if (gpu) sentence += ` on ${gpu}`;
      parts.push(sentence);
    } else if (/codeformer/i.test(seg)) {
      parts.push("Faces restored with CodeFormer Face AI");
    } else if (/apple vision document/i.test(seg)) {
      parts.push("Background stripped around ID card / document");
    } else if (/apple vision subject/i.test(seg)) {
      parts.push("Foreground subject cut out transparently");
    } else if (/bypassed/i.test(seg)) {
      parts.push("Resized directly without AI upscaling (image already met size)");
    } else if (/fallback/i.test(seg)) {
      parts.push("Resized with high-quality filter (AI engine fallback)");
    } else if (/^pass\s*#(\d+)$/i.test(seg)) {
      const pm = seg.match(/^pass\s*#(\d+)$/i);
      variationNum = parseInt(pm[1], 10) || 0;
    }
  }

  if (!parts.length) {
    return `Processing finished in ${timeStr}.`;
  }
  let text = `${parts.join(". ")}. Finished in ${timeStr}.`;
  if (variationNum > 0) {
    text += ` Alternate variation #${variationNum} from Re-run.`;
  }
  return text;
}

function renderChecksInto(container, checks, onlyFailures = true) {
  container.innerHTML = "";
  for (const c of checks) {
    if (onlyFailures && c.passed) continue;
    const span = document.createElement("span");
    span.className = "check-item " + (c.passed ? "pass" : "fail");
    span.textContent = c.label;
    span.title = c.detail;
    container.appendChild(span);
  }
}

function showResult(resp) {
  const r = resp.result;
  state.hasResult = true;
  state.lastResp = resp;
  state.postCrop = DEFAULT_CROP();

  if (resp.beforePreviewUrl) el.imgBefore.src = resp.beforePreviewUrl;
  el.compareAfter.classList.remove("hidden");
  el.imgAfter.src = resp.outputPreviewUrl;
  el.compareLine.classList.remove("hidden");
  const isSmallOut = r.outputWidth < 180 || r.outputHeight < 180;
  state.compareZoom = isSmallOut ? "actual" : "fit";
  syncCompareZoom();
  clearCompareGestures();
  applySplit(0);

  renderChecksInto(el.checksLine, r.checks, true);
  renderChecksInto(el.studioChecksLine, r.checks, true);

  const engineText = formatEngineLine(r);
  const engineCue = formatEngineHoverCue(r);
  el.engineLine.textContent = engineText;
  setHoverCue(el.engineLine, engineCue);
  if (el.studioEngineLine) {
    el.studioEngineLine.textContent = engineText;
    el.studioEngineLine.classList.remove("hidden");
    setHoverCue(el.studioEngineLine, engineCue);
  }
  el.resultBlock.classList.remove("hidden");
  el.studioResultActions.classList.remove("hidden");

  if (resp.clipboardCopied) {
    flashCopiedButtons();
  } else {
    clearCopyResetTimer();
    setCopyButtonsState(false);
  }

  el.footerStatus.textContent = "";
  const tinyNote = isSmallOut ? " · 1:1 preview" : "";
  setFeedback("ok", `${r.outputWidth}×${r.outputHeight} · ${formatBytes(r.outputBytes)} · ${r.outputFormat.toUpperCase()}${tinyNote}`);
  const outCue = formatOutputHoverCue(resp);
  setHoverCue(el.liveLine, outCue);
  setHoverCue(el.studioFeedback, outCue);

  const failedCheck = (r.checks || []).find((c) => !c.passed);
  if (failedCheck) {
    triggerAttention(failedCheck.label);
  } else {
    triggerDoneBulge(resp);
  }

  if (state.studioMode && state.studioTool === "single") {
    setSingleStage("compare");
  }
  renderStudioSingle();
  syncCardDimensions();
  soundCue(failedCheck ? "error" : "done");
}

async function runPostCrop() {
  if (!state.hasResult || state.processing) return;
  const ruleText = commitRuleFromVisibleInput();
  clearDoneBulge();
  state.processing = true;
  setThinkingIndicators(true);
  el.btnStudioRun.disabled = true;
  el.btnStudioRun.textContent = "Applying";
  setProgress(0, "Applying crop");
  syncPeekVisuals();
  soundCue("start");
  try {
    const resp = await window.bbpPostCrop({
      crop: state.postCrop,
      ruleText,
    });
    state.processing = false;
    showResult(resp);
  } catch (err) {
    state.processing = false;
    soundCue("error");
    setFeedback("err", err?.message ? err.message : String(err));
  } finally {
    setThinkingIndicators(false);
    state.processing = false;
    el.btnStudioRun.disabled = !state.hasImage;
    el.btnStudioRun.textContent = state.singleStage === "postcrop" ? "Apply Crop" : "Fix";
    updateInteractionLock();
    syncPeekVisuals();
  }
}

async function runProcess(variation = 0) {
  if (state.batch && state.batch.total > 0 && state.studioTool !== "stitch") {
    return rerunActiveBatchJob(variation > 0);
  }
  if (state.processing) return;
  if (variation === 0 && state.studioMode && state.studioTool === "single" && state.singleStage === "postcrop") {
    return runPostCrop();
  }
  state.variation = variation;
  if (!state.hasImage) {
    setFeedback("hint", `Drop or paste (${pasteKey}) an image first`);
    el.footerStatus.textContent = "Waiting for image";
    syncCardDimensions();
    soundCue("error");
    return;
  }

  clearDoneBulge();
  const ruleText = commitRuleFromVisibleInput();
  const runSig = currentConfigSignature();
  state.waitingForInput = false;
  state.processing = true;
  updateInteractionLock();
  setThinkingIndicators(true);
  setProgress(0);
  syncPeekVisuals();
  soundCue("start");

  el.btnRunActive.disabled = true;
  el.btnStudioRun.disabled = true;
  el.btnRunActive.textContent = variation > 0 ? "Rerunning" : "Fixing";
  el.btnStudioRun.textContent = variation > 0 ? "Rerunning" : "Fixing";
  if (el.btnRetry) el.btnRetry.disabled = true;
  if (el.btnStudioRetry) el.btnStudioRetry.disabled = true;
  el.footerStatus.textContent = variation > 0 ? `Thinking (Run #${variation + 1})...` : "Thinking...";

  clearPendingCopyState();
  el.resultBlock.classList.add("hidden");
  el.studioResultActions.classList.add("hidden");
  if (el.studioEngineLine) el.studioEngineLine.classList.add("hidden");
  clearResultHoverCues();
  el.compareAfter.classList.add("hidden");
  el.compareLine.classList.add("hidden");
  setProgress(0);
  setDotVeils(true);
  if (state.studioMode && state.studioTool === "single") renderStudioSingle();
  el.compareProgress.classList.add("hidden");
  el.studioCompareProgress.classList.add("hidden");
  el.studioCompareStatus.classList.add("hidden");
  let succeeded = false;
  try {
    const preCrop = isFullCrop(state.preCrop) ? null : state.preCrop;
    const resp = await new Promise((resolve, reject) => {
      window.__bbpProcessDone = resolve;
      window.__bbpProcessFailed = (msg) => reject(new Error(msg));
      window
        .bbpStartProcess({
          ruleText,
          modelId: state.modelId,
          ttaMode: state.ttaMode === "on",
          upscaleMode: state.upscaleMode,
          fitMode: state.fitMode,
          focusX: 0.5,
          focusY: 0.36,
          preCrop,
          rotateDeg: state.rotateDeg,
          removeBg: state.removeBG,
          faceRestore: state.faceRestore,
          variation,
        })
        .catch(reject);
    });
    setProgress(100);
    state.processing = false;
    state.lastConfigSig = runSig;
    succeeded = true;
    showResult(resp);
  } catch (err) {
    state.processing = false;
    soundCue("error");
    const msg = err && err.message ? err.message : String(err);
    if (state.hasResult && state.lastResp) {
      el.resultBlock.classList.remove("hidden");
      el.studioResultActions.classList.remove("hidden");
      if (el.studioEngineLine && el.studioEngineLine.textContent) {
        el.studioEngineLine.classList.remove("hidden");
      }
      el.compareAfter.classList.remove("hidden");
      el.compareLine.classList.remove("hidden");
    }
    setFeedback("err", msg);
    el.footerStatus.textContent = "";
    triggerAttention(msg);
    syncCardDimensions();
  } finally {
    window.__bbpProcessDone = null;
    window.__bbpProcessFailed = null;
    el.compareProgress.classList.add("hidden");
    el.studioCompareProgress.classList.add("hidden");
    el.studioCompareStatus.classList.add("hidden");
    setDotVeils(false);
    setThinkingIndicators(false);
    state.processing = false;
    syncCompareZoom();
    if (!succeeded && state.studioMode && state.studioTool === "single") renderStudioSingle();
    el.btnRunActive.disabled = false;
    el.btnStudioRun.disabled = !state.hasImage;
    if (el.btnRetry) el.btnRetry.disabled = false;
    if (el.btnStudioRetry) el.btnStudioRetry.disabled = false;
    el.btnRunActive.textContent = "Fix";
    el.btnStudioRun.textContent = state.singleStage === "postcrop" ? "Apply Crop" : "Fix";
    updateInteractionLock();
    syncPeekVisuals();
  }
}

// ============================================================
// A4 Front + Back Stitch Logic
// ============================================================
function updateSlotUI(slot, info) {
  if (slot === "back") {
    state.stitch.back = info;
    state.stitch.backCrop = DEFAULT_CROP();
    state.stitch.backRotate = 0;
    el.slotBackImg.src = info.previewUrl;
    el.slotBackImg.classList.remove("hidden");
    el.slotBackPlaceholder.classList.add("hidden");
  } else {
    state.stitch.front = info;
    state.stitch.frontCrop = DEFAULT_CROP();
    state.stitch.frontRotate = 0;
    el.slotFrontImg.src = info.previewUrl;
    el.slotFrontImg.classList.remove("hidden");
    el.slotFrontPlaceholder.classList.add("hidden");
  }
  state.stitch.hasResult = false;
  el.a4ResultImg.classList.add("hidden");
  el.stitchResultActions.classList.add("hidden");
  renderStitchPreview();
  soundCue("drop");
}

function renderStitchPreview() {
  const f = state.stitch.front;
  const b = state.stitch.back;
  el.btnClearStitch.classList.toggle("hidden", !f && !b && !state.stitch.hasResult);
  el.btnSwapSlots.disabled = !f && !b;
  el.btnFrontRotate.disabled = !f;
  el.btnFrontCrop.disabled = !f;
  el.btnBackRotate.disabled = !b;
  el.btnBackCrop.disabled = !b;
  el.a4EmptyNote.classList.toggle("hidden", Boolean(f || b));
  el.a4Paper.classList.toggle("horizontal", state.stitch.layout === "horizontal");

  const scalePct = Math.round(state.stitch.cardScale * 100);
  if (f) {
    setRotatedPreviewImg(el.a4PreviewFront, f.previewUrl, state.stitch.frontRotate);
    el.a4PreviewFront.classList.remove("hidden");
    el.a4PreviewFront.classList.toggle("bordered", state.stitch.border);
    el.a4PreviewFront.style.maxWidth = state.stitch.layout === "horizontal" ? "47%" : `${scalePct}%`;
  } else {
    el.a4PreviewFront.classList.add("hidden");
  }
  if (b) {
    setRotatedPreviewImg(el.a4PreviewBack, b.previewUrl, state.stitch.backRotate);
    el.a4PreviewBack.classList.remove("hidden");
    el.a4PreviewBack.classList.toggle("bordered", state.stitch.border);
    el.a4PreviewBack.style.maxWidth = state.stitch.layout === "horizontal" ? "47%" : `${scalePct}%`;
  } else {
    el.a4PreviewBack.classList.add("hidden");
  }
}

function openSlotCrop(slot) {
  const info = slot === "back" ? state.stitch.back : state.stitch.front;
  if (!info) return;
  state.stitch.editingSlot = slot;
  const rect = slot === "back" ? state.stitch.backCrop : state.stitch.frontCrop;
  const rot = slot === "back" ? state.stitch.backRotate : state.stitch.frontRotate;
  const sw = (rot % 180 !== 0) ? info.height : info.width;
  const sh = (rot % 180 !== 0) ? info.width : info.height;
  el.slotCropTitle.textContent = slot === "back" ? "Crop Back Side" : "Crop Front Side";
  setRotatedPreviewImg(el.slotCropImg, info.previewUrl, rot, () => {
    slotCropCtrl.setRect(rect, sw, sh);
  });
  slotCropCtrl.setRect(rect, sw, sh);
  el.slotCropOverlay.classList.remove("hidden");
}

function loadFileAsDataURL(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result);
    reader.onerror = () => reject(new Error("could not read file"));
    reader.readAsDataURL(file);
  });
}

async function loadSlotFile(slot, file) {
  if (!file) return;
  try {
    state.loading = true;
    updateInteractionLock();
    const dataURL = await loadFileAsDataURL(file);
    const info = await window.bbpSetSlotDataURL(slot, file.name || `${slot}.png`, dataURL);
    state.loading = false;
    updateSlotUI(slot, info);
  } catch (err) {
    state.loading = false;
    el.stitchFeedback.classList.add("err");
    el.stitchFeedbackText.textContent = String(err);
    soundCue("error");
  } finally {
    updateInteractionLock();
  }
}

async function runStitchA4() {
  if (state.processing) return;
  if (!state.stitch.front || !state.stitch.back) {
    el.stitchFeedback.classList.remove("err");
    el.stitchFeedback.classList.add("hint");
    el.stitchFeedbackText.textContent = "Drop or pick both Front and Back images first";
    soundCue("error");
    return;
  }

  clearDoneBulge();
  state.processing = true;
  setThinkingIndicators(true);
  setProgress(0, "Stitching A4 sheet");
  syncPeekVisuals();
  soundCue("start");
  el.btnStitchRun.disabled = true;
  el.btnStitchRun.textContent = "Stitching";

  try {
    const fCrop = isFullCrop(state.stitch.frontCrop) ? null : state.stitch.frontCrop;
    const bCrop = isFullCrop(state.stitch.backCrop) ? null : state.stitch.backCrop;
    const resp = await new Promise((resolve, reject) => {
      window.__bbpProcessDone = resolve;
      window.__bbpProcessFailed = (msg) => reject(new Error(msg));
      window
        .bbpStartStitchA4({
          frontCrop: fCrop,
          backCrop: bCrop,
          frontRotate: state.stitch.frontRotate,
          backRotate: state.stitch.backRotate,
          layout: state.stitch.layout,
          ruleText: state.stitch.ruleText,
          modelId: state.modelId,
          ttaMode: state.ttaMode === "on",
          upscaleMode: state.upscaleMode,
          cardScale: state.stitch.cardScale,
          border: state.stitch.border,
          removeBg: state.stitch.removeBG,
        })
        .catch(reject);
    });
    state.processing = false;
    state.stitch.hasResult = true;
    state.lastResp = resp;
    el.a4ResultImg.src = resp.outputPreviewUrl;
    el.a4ResultImg.classList.remove("hidden");
    el.stitchResultActions.classList.remove("hidden");
    renderChecksInto(el.stitchChecksLine, resp.result.checks, true);

    const r = resp.result;
    const stitchTargets = [[el.btnStitchCopy, el.btnStitchCopyLabel]];
    if (resp.clipboardCopied) {
      flashCopiedButtons(stitchTargets);
    } else {
      clearCopyResetTimer();
      setCopyButtonsState(false, stitchTargets);
    }
    el.stitchFeedback.classList.remove("hint", "err");
    el.stitchFeedbackText.textContent = `${r.outputWidth}×${r.outputHeight} · ${formatBytes(r.outputBytes)} · ${formatEngineLine(r)}`;
    setHoverCue(el.stitchFeedback, `${formatOutputHoverCue(resp)} ${formatEngineHoverCue(r)}`.trim());

    const failedCheck = (r.checks || []).find((c) => !c.passed);
    soundCue(failedCheck ? "error" : "done");
    if (failedCheck) {
      triggerAttention(failedCheck.label);
    } else {
      triggerDoneBulge(resp);
    }
  } catch (err) {
    state.processing = false;
    soundCue("error");
    el.stitchFeedback.classList.add("err");
    el.stitchFeedbackText.textContent = err?.message ? err.message : String(err);
  } finally {
    window.__bbpProcessDone = null;
    window.__bbpProcessFailed = null;
    setThinkingIndicators(false);
    state.processing = false;
    el.btnStitchRun.disabled = false;
    el.btnStitchRun.textContent = "Stitch A4";
    updateInteractionLock();
    syncPeekVisuals();
  }
}

async function loadImageFile(file) {
  if (!file) return;
  state.loading = true;
  updateInteractionLock();
  try {
    el.footerStatus.textContent = "Loading...";
    const dataURL = await loadFileAsDataURL(file);
    const info = await window.bbpSetSourceDataURL(file.name || "pasted.png", dataURL);
    state.loading = false;
    showSource(info);
  } catch (err) {
    state.loading = false;
    updateInteractionLock();
    setFeedback("err", String(err));
    syncCardDimensions();
    soundCue("error");
  }
}

function stageLabelForPct(p) {
  if (p < 15) return "Analyzing image";
  if (p < 42) return "Sketching detail";
  if (p < 74) return "Enhancing edges";
  if (p < 95) return "Rebuilding clarity";
  return "Finalizing output";
}

function setProgress(pct, customStage) {
  const p = Math.max(0, Math.min(100, Math.round(pct)));
  el.compareProgressFill.style.width = p + "%";
  el.studioCompareProgressFill.style.width = p + "%";
  if (el.compactDotPct) el.compactDotPct.textContent = p + "%";
  if (el.studioDotPct) el.studioDotPct.textContent = p + "%";
  const cue = customStage || stageLabelForPct(p);
  if (el.compactDotStage) el.compactDotStage.textContent = cue;
  if (el.studioDotStage) el.studioDotStage.textContent = cue;
  if (el.peekThinkingLabel) el.peekThinkingLabel.textContent = `${cue} · ${p}%`;
  if (state.processing) {
    setFeedback("hint", `${cue} · ${p}%`);
  }
}

window.__bbpProgress = (pct) => {
  if (!state.processing) return;
  setProgress(pct);
  el.footerStatus.textContent = pct < 100 ? `${stageLabelForPct(pct)} · ${pct}%` : "Finalizing output...";
};

async function handlePaste() {
  try {
    const info = await window.bbpPasteClipboard();
    showSource(info);
    return true;
  } catch (_) {
    return false;
  }
}

const COPY_RESET_MS = 2200;

function clearCopyResetTimer() {
  if (state._copyResetTimer) {
    clearTimeout(state._copyResetTimer);
    state._copyResetTimer = null;
  }
}

function clearPendingCopyState() {
  clearCopyResetTimer();
  state._pendingCopyBulge = null;
}

function setCopyButtonsState(copied, targets) {
  const list = targets || [
    [el.btnCopy, el.btnCopyLabel],
    [el.btnStudioCopy, el.btnStudioCopyLabel],
  ];
  list.forEach(([btn, lbl]) => {
    if (!btn || !lbl) return;
    btn.classList.toggle("primary", !copied);
    btn.classList.toggle("copied", Boolean(copied));
    lbl.textContent = copied ? "Copied" : "Copy";
  });
}

function flashCopiedButtons(targets) {
  clearCopyResetTimer();
  setCopyButtonsState(true, targets);
  state._copyResetTimer = setTimeout(() => {
    state._copyResetTimer = null;
    setCopyButtonsState(false, targets);
  }, COPY_RESET_MS);
}

async function handleCopyAgain(btn, lbl) {
  try {
    const j = state.batch && state.batch.total > 0 && state.studioTool !== "stitch" ? activeBatchJob() : null;
    if (j) {
      await window.bbpCopyBatchJob(j.id);
    } else {
      await window.bbpCopyAgain();
    }
    if (btn === el.btnStitchCopy) {
      flashCopiedButtons([[btn, lbl]]);
    } else {
      flashCopiedButtons();
    }
    const copiedResult = j ? j.result : (state.lastResp && state.lastResp.result ? state.lastResp.result : null);
    state._pendingCopyBulge = {
      resp: {
        result: copiedResult || { outputWidth: 0, outputHeight: 0, outputBytes: 0, outputFormat: "" },
        clipboardCopied: true,
        fromCopyAction: true,
      },
      at: Date.now(),
    };
    el.footerStatus.textContent = "";
    soundCue("copy");
  } catch (err) {
    el.footerStatus.textContent = String(err);
    soundCue("error");
  }
}

async function flushForSystemDialog(actionFn, onDone, reopenAfter = true) {
  if (state.pickingFile) return;
  state.pickingFile = true;
  const wasExpanded = state.expanded;
  try {
    window.__setNotchExpanded(false);
    await window.bbpSetExpanded(false).catch(() => {});
    if (wasExpanded) {
      await waitForCollapseFlush();
    }
    const res = await actionFn();
    if (onDone) onDone(res);
    if (reopenAfter && (wasExpanded || state.studioMode || state.pinned)) {
      await window.bbpSetExpanded(true).catch(() => {});
    }
  } catch (_) {
    if (reopenAfter && (wasExpanded || state.studioMode || state.pinned)) {
      await window.bbpSetExpanded(true).catch(() => {});
    }
  } finally {
    state.pickingFile = false;
    if (reopenAfter) {
      updateInteractionLock();
    } else {
      window.bbpSetInteractionLock(false);
    }
  }
}

async function handleSaveAs() {
  const j = state.batch && state.batch.total > 0 && state.studioTool !== "stitch" ? activeBatchJob() : null;
  await flushForSystemDialog(
    () => (j ? window.bbpSaveBatchJob(j.id) : window.bbpSaveAs()),
    (saved) => {
      el.footerStatus.textContent = "Saved to " + saved;
      soundCue("copy");
    },
    true,
  );
}

async function handleRevealOutput() {
  const j = state.batch && state.batch.total > 0 && state.studioTool !== "stitch" ? activeBatchJob() : null;
  await flushForSystemDialog(
    () => (j ? window.bbpRevealBatchJob(j.id) : window.bbpRevealOutput()),
    null,
    false,
  );
}

function waitForCollapseFlush() {
  return new Promise((resolve) => {
    let done = false;
    const finish = () => {
      if (done) return;
      done = true;
      el.notchCard.removeEventListener("transitionend", onEnd);
      resolve();
    };
    const onEnd = (e) => {
      if (e.target === el.notchCard && (e.propertyName === "width" || e.propertyName === "height")) {
        finish();
      }
    };
    el.notchCard.addEventListener("transitionend", onEnd);
    setTimeout(finish, 320);
  });
}

async function runFilePicker(pickFn, onPicked) {
  return flushForSystemDialog(pickFn, onPicked, true);
}

function wireSlotEvents(slot, cardEl, dropEl, pickBtn, pasteBtn, rotBtn, cropBtn) {
  const pickSlot = () => runFilePicker(() => window.bbpPickSlotFile(slot), (info) => updateSlotUI(slot, info));
  pickBtn.addEventListener("click", pickSlot);
  dropEl.addEventListener("click", pickSlot);
  pasteBtn.addEventListener("click", async () => {
    try {
      const info = await window.bbpPasteSlotClipboard(slot);
      updateSlotUI(slot, info);
    } catch (_) {
      soundCue("error");
    }
  });
  rotBtn.addEventListener("click", () => {
    if (slot === "back") {
      state.stitch.backRotate = (state.stitch.backRotate + 90) % 360;
    } else {
      state.stitch.frontRotate = (state.stitch.frontRotate + 90) % 360;
    }
    renderStitchPreview();
  });
  cropBtn.addEventListener("click", () => openSlotCrop(slot));

  ["dragenter", "dragover"].forEach((ev) => {
    cardEl.addEventListener(ev, (e) => {
      e.preventDefault();
      e.stopPropagation();
      cardEl.classList.add("drag-over");
    });
  });
  cardEl.addEventListener("dragleave", (e) => {
    e.preventDefault();
    cardEl.classList.remove("drag-over");
  });
  cardEl.addEventListener("drop", (e) => {
    e.preventDefault();
    e.stopPropagation();
    cardEl.classList.remove("drag-over");
    const files = Array.from(e.dataTransfer?.files || []);
    if (files.length >= 2) {
      loadSlotFile("front", files[0]);
      loadSlotFile("back", files[1]);
    } else if (files[0]) {
      loadSlotFile(slot, files[0]);
    }
  });
}

function wireEvents() {
  [el.dragBar, el.studioTopBar, el.studioDragSidebar, el.studioDragHeader, el.stitchDragHeader].forEach((bar) => {
    if (!bar) return;
    bar.addEventListener("mousedown", (e) => {
      if (e.target.closest("button, input, select")) {
        e.stopPropagation();
        return;
      }
      if (!isMac) window.bbpWindowDrag();
    });
  });

  const togglePin = (e) => {
    e.stopPropagation();
    setPinned(!state.pinned, true);
  };
  el.btnPin.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnPin.addEventListener("click", togglePin);
  el.btnStudioPin.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnStudioPin.addEventListener("click", togglePin);

  const quitApp = (e) => {
    e.stopPropagation();
    window.bbpWindowClose();
  };
  el.btnClose.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnClose.addEventListener("click", quitApp);
  el.btnStudioQuit.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnStudioQuit.addEventListener("click", quitApp);

  el.btnExpandBottom.addEventListener("click", () => setStudioMode(true, "single"));
  el.btnCropQuick.addEventListener("click", () => {
    setStudioMode(true, "single");
    setSingleStage("precrop");
  });
  el.btnA4Quick.addEventListener("click", () => setStudioMode(true, "stitch"));
  el.btnCollapse.addEventListener("click", () => setStudioMode(false));

  el.btnResetCompact.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnResetCompact.addEventListener("click", (e) => {
    e.stopPropagation();
    resetSingleToInitial();
  });
  el.btnResetSingle.addEventListener("click", resetSingleToInitial);
  el.btnClearStitch.addEventListener("click", resetStitchToInitial);

  el.btnStudioSound.addEventListener("click", () => {
    state.soundEnabled = state.soundEnabled === "off" ? "on" : "off";
    syncSoundButtons();
    persistSettingsPatch({ soundEnabled: state.soundEnabled }).catch(() => {});
    if (state.soundEnabled === "on") soundCue("copy");
  });

  el.navSingle.addEventListener("click", () => setStudioTool("single"));
  el.navStitch.addEventListener("click", () => setStudioTool("stitch"));

  wireSettingsAndAuthEvents();

  const pickBatch = async () => {
    await flushForSystemDialog(
      () => window.bbpPickBatchFiles(currentProcessOptions(0)),
      (snap) => {
        if (snap) {
          state.batchManualLock = false;
          state._pendingSelectId = "";
          applyBatchSnapshot(snap);
        }
        soundCue("drop");
      },
      true,
    );
  };
  if (el.btnBatchPickCompact) el.btnBatchPickCompact.addEventListener("click", pickBatch);

  const applyAllBatch = async () => {
    if (!state.batch || state.batch.total === 0) return;
    try {
      state.batchManualLock = false;
      const snap = await window.bbpApplyRuleToBatch(currentProcessOptions(0));
      applyBatchSnapshot(snap);
      soundCue("start");
    } catch (err) {
      setFeedback("err", String(err));
      soundCue("error");
    }
  };
  if (el.btnApplyAllCompact) el.btnApplyAllCompact.addEventListener("click", applyAllBatch);
  if (el.btnApplyAllStudio) el.btnApplyAllStudio.addEventListener("click", applyAllBatch);

  const saveAllBatch = async () => {
    if (!state.batch || state.batch.done === 0) return;
    await flushForSystemDialog(
      () => window.bbpSaveAllBatch(),
      (res) => {
        if (res) {
          el.footerStatus.textContent = `Saved ${res.count} file(s) to ${res.dir}`;
          soundCue("copy");
        }
      },
      true,
    );
  };
  if (el.btnSaveAllCompact) el.btnSaveAllCompact.addEventListener("click", saveAllBatch);
  if (el.btnSaveAllStudio) el.btnSaveAllStudio.addEventListener("click", saveAllBatch);

  [el.btnBatchPrevCompact, el.btnBatchPrevStudio].forEach((b) => {
    if (b) b.addEventListener("click", () => rotateFerris(-1, 0, false));
  });
  [el.btnBatchNextCompact, el.btnBatchNextStudio].forEach((b) => {
    if (b) b.addEventListener("click", () => rotateFerris(1, 0, false));
  });
  [el.btnCancelCompact, el.btnCancelStudio, el.btnCancelStitch].forEach((b) => {
    if (b) b.addEventListener("click", cancelActiveWork);
  });

  if (el.ferrisOrbitLayer) {
    el.ferrisOrbitLayer.addEventListener("mouseleave", () => {
      state.hoveringWing = false;
    });
  }

  [el.ferrisOrbitLayer, el.notchCard].forEach((zone) => {
    if (!zone) return;
    zone.addEventListener("wheel", (e) => {
      if (state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0)) return;
      if (!state.batch || state.batch.total <= 1 || state.studioTool === "stitch") return;
      if (Math.abs(e.deltaX) <= Math.abs(e.deltaY) || Math.abs(e.deltaX) < 16) return;
      e.preventDefault();
      if (!state._ferrisWheelThrottle) {
        state._ferrisWheelThrottle = true;
        rotateFerris(e.deltaX > 0 ? 1 : -1, 0, false);
        setTimeout(() => { state._ferrisWheelThrottle = false; }, 190);
      }
    }, { passive: false });
  });

  el.btnOptions.addEventListener("click", () => {
    const show = el.optionsDrawer.classList.contains("hidden");
    el.optionsDrawer.classList.toggle("hidden", !show);
    el.btnOptions.classList.toggle("active", show);
    if (show && !el.presetsDrawer.classList.contains("hidden")) {
      el.presetsDrawer.classList.add("hidden");
      el.presetsToggleText.textContent = "Presets +";
    }
    syncCardDimensions();
  });

  el.btnPresets.addEventListener("click", () => {
    const show = el.presetsDrawer.classList.contains("hidden");
    el.presetsDrawer.classList.toggle("hidden", !show);
    el.presetsToggleText.textContent = show ? "Presets -" : "Presets +";
    if (show && !el.optionsDrawer.classList.contains("hidden")) {
      el.optionsDrawer.classList.add("hidden");
      el.btnOptions.classList.remove("active");
    }
    syncCardDimensions();
  });

  const openPicker = () => runFilePicker(() => window.bbpPickFile(), showSource);
  el.btnPick.addEventListener("click", openPicker);
  el.btnStudioPick.addEventListener("click", openPicker);
  if (el.btnStudioTopPick) el.btnStudioTopPick.addEventListener("click", openPicker);

  const pasteAction = async () => {
    if (state.studioMode && state.studioTool === "stitch") {
      const slot = state.stitch.front ? "back" : "front";
      try {
        const info = await window.bbpPasteSlotClipboard(slot);
        updateSlotUI(slot, info);
        return;
      } catch (_) {}
    }
    const ok = await handlePaste();
    if (!ok) {
      setFeedback("hint", "No image found in clipboard");
      syncCardDimensions();
      soundCue("error");
    }
  };
  window.__bbpHotkeyPaste = pasteAction;
  el.btnPaste.addEventListener("click", pasteAction);
  el.btnStudioPaste.addEventListener("click", pasteAction);
  if (el.btnStudioTopPaste) el.btnStudioTopPaste.addEventListener("click", pasteAction);

  ["dragenter", "dragover"].forEach((ev) => {
    document.addEventListener(ev, (e) => {
      e.preventDefault();
      el.notchCard.classList.add("drag-over");
      window.bbpSetExpanded(true);
    });
  });
  ["dragleave", "drop"].forEach((ev) => {
    document.addEventListener(ev, (e) => {
      e.preventDefault();
      el.notchCard.classList.remove("drag-over");
    });
  });
  document.addEventListener("drop", async (e) => {
    if (state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0)) return;
    const files = Array.from(e.dataTransfer?.files || []);
    if (files.length === 0) return;

    if (state.studioMode && state.studioTool === "stitch") {
      if (files.length >= 2) {
        loadSlotFile("front", files[0]);
        loadSlotFile("back", files[1]);
      } else {
        loadSlotFile(state.stitch.front ? "back" : "front", files[0]);
      }
      return;
    }

    if (files.length >= 2 || (state.batch && state.batch.total > 0)) {
      await enqueueDroppedFiles(files);
      return;
    }

    loadImageFile(files[0]);
  });

  document.addEventListener("keydown", (e) => {
    if ((e.key === "ArrowLeft" || e.key === "ArrowRight") && state.batch && state.batch.total > 1 && state.studioTool !== "stitch" && !e.target.closest("input")) {
      if (state.processing || (state.batch.queued + state.batch.running) > 0) return;
      e.preventDefault();
      rotateFerris(e.key === "ArrowRight" ? 1 : -1, 0, false);
      return;
    }
    if (e.key === "Escape") {
      if (el.authModal && !el.authModal.classList.contains("hidden")) {
        e.preventDefault();
        closeAuthModal();
        return;
      }
      if (state.modelModalOpen) {
        e.preventDefault();
        openModelModal(false);
        return;
      }
      if (state.guideOpen) {
        e.preventDefault();
        openGuide(false);
        return;
      }
      if (state.expanded) {
        e.preventDefault();
        window.__bbpDismiss(true);
      }
    }
  });

  document.addEventListener("paste", async (e) => {
    if (state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0)) return;
    const items = e.clipboardData?.items || [];
    for (const item of items) {
      if (item.type && item.type.startsWith("image/")) {
        e.preventDefault();
        const file = item.getAsFile();
        if (state.studioMode && state.studioTool === "stitch") {
          loadSlotFile(state.stitch.front ? "back" : "front", file);
        } else {
          loadImageFile(file);
        }
        return;
      }
    }
    const hasText = Array.from(items).some((it) => it.type === "text/plain");
    if (!e.target.closest("input") || !hasText) {
      await pasteAction();
      e.preventDefault();
    }
  });

  [el.ruleInputIdle, el.ruleInputActive, el.ruleInputStudio].forEach((inp) => {
    if (!inp) return;
    const onRuleEdit = () => {
      syncRuleInputs(inp.value);
      validateRuleLive();
      renderPresets();
    };
    inp.addEventListener("input", onRuleEdit);
    inp.addEventListener("change", onRuleEdit);
    inp.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        inp.blur();
        if (state.batch && state.batch.total > 0 && state.studioTool !== "stitch") {
          rerunActiveBatchJob(false);
          return;
        }
        if (state.hasImage) {
          runProcess();
        } else {
          setFeedback("hint", `Drop or paste (${pasteKey}) an image first`);
          syncCardDimensions();
        }
      }
    });
  });

  el.ruleInputStitch.addEventListener("input", () => {
    validateStitchRuleLive();
    renderPresets();
  });
  el.ruleInputStitch.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      el.ruleInputStitch.blur();
      runStitchA4();
    }
  });

  el.btnRunActive.addEventListener("click", () => runProcess(0));
  el.btnStudioRun.addEventListener("click", () => runProcess(0));
  const rerunNext = () => {
    if (!state.hasImage || state.processing) return;
    if (state.batch && state.batch.total > 0 && state.studioTool !== "stitch") {
      return rerunActiveBatchJob(true);
    }
    const sig = currentConfigSignature();
    const sameConfig = state.hasResult && state.lastConfigSig === sig;
    runProcess(sameConfig ? (state.variation || 0) + 1 : 0);
  };
  el.btnRetry.addEventListener("click", rerunNext);
  el.btnStudioRetry.addEventListener("click", rerunNext);
  el.btnStitchRun.addEventListener("click", runStitchA4);

  // Studio single stage tabs & crop toolbar
  el.singleStageTabs.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => setSingleStage(btn.dataset.stage));
  });
  el.aspectChips.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      el.aspectChips.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.cropAspect = parseFloat(btn.dataset.aspect || "0");
      singleCropCtrl.setAspect(state.cropAspect);
    });
  });
  el.btnRotateSingle.addEventListener("click", () => {
    if (!state.hasImage) return;
    state.rotateDeg = (state.rotateDeg + 90) % 360;
    state.preCrop = DEFAULT_CROP();
    renderStudioSingle();
  });
  el.btnResetCrop.addEventListener("click", () => {
    if (state.singleStage === "postcrop") {
      state.postCrop = DEFAULT_CROP();
    } else {
      state.preCrop = DEFAULT_CROP();
      state.rotateDeg = 0;
    }
    renderStudioSingle();
  });

  // Generic segmented controls (sync sound toggle between compact & studio)
  document.querySelectorAll(".seg-group[data-group]").forEach((grp) => {
    const key = grp.dataset.group;
    grp.querySelectorAll(".seg-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        const val = btn.dataset.val;
        state[key] = val;
        document.querySelectorAll(`.seg-group[data-group="${key}"] .seg-btn`).forEach((b) => {
          b.classList.toggle("active", b.dataset.val === val);
        });
        if (key === "soundEnabled") {
          syncSoundButtons();
          persistSettingsPatch({ soundEnabled: val }).catch(() => {});
          if (val === "on") soundCue("copy");
        } else if (key === "ttaMode") {
          syncModelUI();
        }
      });
    });
  });

  // Swipe-to-compare (left/right drag or trackpad swipe) + Hold-to-view-original
  let compareGesture = null;
  const syncEdgeLabelInset = (wrapEl) => {
    if (!wrapEl) return;
    const inset = wrapEl === el.studioCompareWrap ? 40 : 20;
    wrapEl.style.setProperty("--edge-in", `${inset}px`);
  };
  const updateSplit = (wrapEl, clientX) => {
    const rect = wrapEl.getBoundingClientRect();
    const rawPct = ((clientX - rect.left) / Math.max(1, rect.width)) * 100;
    applySplit(Math.max(2, Math.min(98, rawPct)));
  };
  const trackEdgeReveal = (wrapEl, dx) => {
    if (Math.abs(dx) < 0.5) return;
    syncEdgeLabelInset(wrapEl);
    if (!wrapEl._edgeSwipe) {
      wrapEl._edgeSwipe = { dir: 0, travel: 0, activeEdge: "" };
    }
    const st = wrapEl._edgeSwipe;
    const d = dx > 0 ? 1 : -1;
    if (st.dir !== d) {
      st.dir = d;
      st.travel = Math.abs(dx);
    } else {
      st.travel += Math.abs(dx);
    }
    const threshold = st.activeEdge ? 14 : 18;
    if (st.travel >= threshold) {
      const nextEdge = d > 0 ? "before" : "after";
      if (st.activeEdge !== nextEdge) {
        st.activeEdge = nextEdge;
        wrapEl.classList.toggle("show-edge-before", nextEdge === "before");
        wrapEl.classList.toggle("show-edge-after", nextEdge === "after");
      }
    }
  };
  const startCompareGesture = (wrapEl, e) => {
    const busyNow = state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0);
    if (!state.hasResult || busyNow || e.target.closest("#btnCompareScale")) return;
    e.preventDefault();
    window.getSelection()?.removeAllRanges();
    clearCompareGestures();
    syncEdgeLabelInset(wrapEl);
    const g = {
      wrap: wrapEl,
      downX: e.clientX,
      lastX: e.clientX,
      moved: false,
      holdTimer: setTimeout(() => {
        if (compareGesture === g && !g.moved) {
          wrapEl.classList.add("is-holding-before");
        }
      }, 95),
    };
    compareGesture = g;
  };
  el.compareWrap.addEventListener("mousedown", (e) => startCompareGesture(el.compareWrap, e));
  el.studioCompareWrap.addEventListener("mousedown", (e) => startCompareGesture(el.studioCompareWrap, e));

  [el.compareWrap, el.studioCompareWrap].forEach((wrap) => {
    wrap.addEventListener("wheel", (e) => {
      const busyNow = state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0);
      if (!state.hasResult || busyNow) return;
      if (Math.abs(e.deltaX) <= Math.abs(e.deltaY) || Math.abs(e.deltaX) < 2) return;
      e.preventDefault();
      e.stopPropagation();
      const base = wrap.classList.contains("is-swiping") ? state.splitPct : 50;
      const step = e.deltaX * 0.35;
      const next = Math.max(2, Math.min(98, base + step));
      wrap.classList.remove("is-holding-before");
      wrap.classList.add("is-swiping");
      trackEdgeReveal(wrap, e.deltaX);
      applySplit(next);
      if (state._swipeWheelTimer) clearTimeout(state._swipeWheelTimer);
      state._swipeWheelTimer = setTimeout(() => {
        state._swipeWheelTimer = null;
        clearCompareGestures();
        applySplit(0);
      }, 480);
    }, { passive: false });
    wrap.addEventListener("selectstart", (e) => e.preventDefault());
    wrap.addEventListener("dragstart", (e) => e.preventDefault());
  });

  el.btnCompareScale.addEventListener("mousedown", (e) => e.stopPropagation());
  el.btnCompareScale.addEventListener("click", (e) => {
    e.stopPropagation();
    state.compareZoom = state.compareZoom === "actual" ? "fit" : "actual";
    syncCompareZoom();
  });
  el.compareZoomGroup.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.compareZoom = btn.dataset.zoom === "actual" ? "actual" : "fit";
      syncCompareZoom();
    });
  });

  window.addEventListener("mousemove", (e) => {
    if (!compareGesture) return;
    e.preventDefault();
    const g = compareGesture;
    if (!g.moved && Math.abs(e.clientX - g.downX) > 4) {
      g.moved = true;
      if (g.holdTimer) {
        clearTimeout(g.holdTimer);
        g.holdTimer = null;
      }
      g.wrap.classList.remove("is-holding-before");
      g.wrap.classList.add("is-swiping");
      trackEdgeReveal(g.wrap, e.clientX - g.downX);
    }
    if (g.moved) {
      trackEdgeReveal(g.wrap, e.clientX - g.lastX);
      g.lastX = e.clientX;
      updateSplit(g.wrap, e.clientX);
    }
  });
  window.addEventListener("mouseup", () => {
    if (!compareGesture) return;
    if (compareGesture.holdTimer) clearTimeout(compareGesture.holdTimer);
    compareGesture = null;
    clearCompareGestures();
    applySplit(0);
  });

  // Result actions
  el.btnCopy.addEventListener("click", () => handleCopyAgain(el.btnCopy, el.btnCopyLabel));
  el.btnStudioCopy.addEventListener("click", () => handleCopyAgain(el.btnStudioCopy, el.btnStudioCopyLabel));
  el.btnStitchCopy.addEventListener("click", () => handleCopyAgain(el.btnStitchCopy, el.btnStitchCopyLabel));
  [el.btnSave, el.btnStudioSave, el.btnStitchSave].forEach((b) => b.addEventListener("click", handleSaveAs));
  [el.btnReveal, el.btnStudioReveal, el.btnStitchReveal].forEach((b) => {
    b.addEventListener("click", handleRevealOutput);
  });

  // Stitch A4 controls
  wireSlotEvents("front", el.slotFrontCard, el.slotFrontDrop, el.btnFrontPick, el.btnFrontPaste, el.btnFrontRotate, el.btnFrontCrop);
  wireSlotEvents("back", el.slotBackCard, el.slotBackDrop, el.btnBackPick, el.btnBackPaste, el.btnBackRotate, el.btnBackCrop);
  el.btnSwapSlots.addEventListener("click", async () => {
    await window.bbpSwapSlots().catch(() => {});
    [state.stitch.front, state.stitch.back] = [state.stitch.back, state.stitch.front];
    [state.stitch.frontCrop, state.stitch.backCrop] = [state.stitch.backCrop, state.stitch.frontCrop];
    [state.stitch.frontRotate, state.stitch.backRotate] = [state.stitch.backRotate, state.stitch.frontRotate];
    if (state.stitch.front) {
      el.slotFrontImg.src = state.stitch.front.previewUrl;
      el.slotFrontImg.classList.remove("hidden");
      el.slotFrontPlaceholder.classList.add("hidden");
    } else {
      el.slotFrontImg.classList.add("hidden");
      el.slotFrontPlaceholder.classList.remove("hidden");
    }
    if (state.stitch.back) {
      el.slotBackImg.src = state.stitch.back.previewUrl;
      el.slotBackImg.classList.remove("hidden");
      el.slotBackPlaceholder.classList.add("hidden");
    } else {
      el.slotBackImg.classList.add("hidden");
      el.slotBackPlaceholder.classList.remove("hidden");
    }
    renderStitchPreview();
  });

  el.stitchLayoutGroup.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      el.stitchLayoutGroup.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.stitch.layout = btn.dataset.layout;
      renderStitchPreview();
    });
  });
  el.stitchScaleRange.addEventListener("input", () => {
    const pct = parseInt(el.stitchScaleRange.value, 10) || 78;
    state.stitch.cardScale = pct / 100;
    el.stitchScaleVal.textContent = pct + "%";
    renderStitchPreview();
  });
  el.stitchBorderGroup.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      el.stitchBorderGroup.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.stitch.border = btn.dataset.border === "on";
      renderStitchPreview();
    });
  });
  el.stitchRemoveBGGroup.querySelectorAll(".seg-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      el.stitchRemoveBGGroup.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.stitch.removeBG = btn.dataset.val;
    });
  });
  el.btnSlotCropReset.addEventListener("click", () => {
    if (state.stitch.editingSlot === "back") state.stitch.backCrop = DEFAULT_CROP();
    else state.stitch.frontCrop = DEFAULT_CROP();
    slotCropCtrl.setRect(DEFAULT_CROP());
  });
  if (el.btnModelCompact) el.btnModelCompact.addEventListener("click", () => openModelModal(!state.modelModalOpen, el.btnModelCompact));
  if (el.btnModelStudio) el.btnModelStudio.addEventListener("click", () => openModelModal(!state.modelModalOpen, el.btnModelStudio));

  if (el.btnGuideCompact) el.btnGuideCompact.addEventListener("click", () => openGuide(!state.guideOpen));
  if (el.btnGuideStudio) el.btnGuideStudio.addEventListener("click", () => openGuide(!state.guideOpen));
  if (el.btnCloseGuide) el.btnCloseGuide.addEventListener("click", () => openGuide(false));
  if (el.guideOverlay) {
    el.guideOverlay.addEventListener("click", (e) => {
      if (!e.target.closest(".guide-card, .guide-banner")) {
        openGuide(false);
      }
    });
  }
  window.addEventListener("resize", () => {
    if (state.guideOpen) renderGuideAnnotations();
  });
}

function getSelectedModel() {
  return state.models.find((m) => m.id === state.modelId) || state.models[0] || {
    id: "ultrasharp-4x",
    label: "UltraSharp 4x",
    badge: "Best Crisp",
    speedNote: "~0.9s / crop",
  };
}

function syncModelUI() {
  const m = getSelectedModel();
  state.modelId = m.id;
  if (el.modelLabelCompact) el.modelLabelCompact.textContent = m.label;
  if (el.modelLabelStudio) el.modelLabelStudio.textContent = m.label;
  if (el.modelBadgeStudio) el.modelBadgeStudio.textContent = m.badge || "4x";
  if (el.modelMetaStudio) {
    const ttaSuffix = state.ttaMode === "on" ? " · TTA 8×" : "";
    el.modelMetaStudio.textContent = `${m.speedNote || "4x GPU"}${ttaSuffix}`;
  }
  renderModelModalList();
}

let modelMorphMenu = null;

function buildModelMenuItems() {
  return (state.models || []).map((m) => ({
    id: m.id,
    label: m.label,
    sub: [m.bestFor, m.speedNote ? m.speedNote.split("·")[0].trim() : ""].filter(Boolean).join(" · "),
    badge: m.badge || "",
    active: m.id === state.modelId,
    title: [m.description, m.constraint ? `Constraint: ${m.constraint}` : ""].filter(Boolean).join(" — "),
    onSelect: () => {
      state.modelId = m.id;
      syncModelUI();
      soundCue("copy");
    },
  }));
}

function getModelMorphMenu() {
  if (!modelMorphMenu && typeof window.createMorphMenu === "function") {
    modelMorphMenu = window.createMorphMenu({
      layerEl: el.modelModal,
      cardEl: el.modelPopoverCard,
      listEl: el.modelModalList,
      boundsEl: el.notchCard,
      width: 248,
      hoverCloseDelayMs: 0,
      onOpenChange: (isOpen) => {
        state.modelModalOpen = isOpen;
        syncOverlayInteractive();
        if (isOpen) soundCue("hover");
      },
    });
  }
  return modelMorphMenu;
}

function renderModelModalList() {
  const menu = getModelMorphMenu();
  if (menu && menu.isOpen()) {
    menu.updateItems(buildModelMenuItems());
  }
}

function syncOverlayInteractive() {
  if (window.bbpSetOverlayInteractive) {
    window.bbpSetOverlayInteractive(Boolean(state.guideOpen)).catch(() => {});
  }
}

function openModelModal(open, anchorEl) {
  const next = !!open;
  if (next && state.guideOpen) {
    openGuide(false);
  }
  const menu = getModelMorphMenu();
  if (!menu) return;
  if (next) {
    const trigger = anchorEl || (state.studioMode ? el.btnModelStudio : el.btnModelCompact);
    menu.open(trigger, buildModelMenuItems());
  } else {
    menu.close();
  }
}

function openGuide(open) {
  const next = !!open;
  if (next && state.modelModalOpen) {
    openModelModal(false);
  }
  state.guideOpen = next;
  if (el.guideOverlay) {
    el.guideOverlay.classList.toggle("hidden", !next);
    el.guideOverlay.setAttribute("aria-hidden", next ? "false" : "true");
  }
  if (next) {
    if (!state.studioMode && el.optionsDrawer.classList.contains("hidden")) {
      state.guideOpenedOptions = true;
      el.optionsDrawer.classList.remove("hidden");
      el.btnOptions.classList.add("active");
      el.presetsDrawer.classList.add("hidden");
      el.presetsToggleText.textContent = "Presets +";
      syncCardDimensions();
      setTimeout(() => {
        if (state.guideOpen) renderGuideAnnotations();
      }, 390);
    }
    requestAnimationFrame(() => renderGuideAnnotations());
  } else if (state.guideOpenedOptions) {
    state.guideOpenedOptions = false;
    el.optionsDrawer.classList.add("hidden");
    el.btnOptions.classList.remove("active");
    syncCardDimensions();
  }
  syncOverlayInteractive();
}

function getGuideAnnotations() {
  if (state.studioMode) {
    const ruleTarget = state.studioTool === "stitch" ? el.stitchRuleWrap : el.studioRuleWrap;
    const stageTarget =
      state.studioTool === "stitch"
        ? el.stitchLayoutGroup
        : !el.singleStageTabs.classList.contains("hidden")
          ? el.singleStageTabs
          : el.paneSingle.querySelector(".studio-header-right");
    return [
      {
        title: "7 AI Models + Constraints",
        tag: "UltraSharp default",
        body: "Pick from all 7 Upscayl GPU models. UltraSharp (~0.9s/crop) gives sharpest text/IDs; Lite (~0.25s) is fastest.",
        target: el.btnModelStudio,
        side: "left",
        slot: 0,
        tilt: -1.4,
        actionLabel: "Open 7 Models →",
        onAction: () => openModelModal(true),
      },
      {
        title: "TTA 8× Anti-Artifact",
        tag: "5–8× slower",
        warn: true,
        body: "Runs 8 flipped/rotated GPU passes and averages them for ultra-clean text. Trade-off: takes 5–8× longer.",
        target: el.studioTTARow,
        side: "left",
        slot: 1,
        tilt: 1.1,
        actionLabel: "Toggle TTA →",
        onAction: () => {
          const next = state.ttaMode === "on" ? "off" : "on";
          document.querySelector(`.seg-group[data-group="ttaMode"] .seg-btn[data-val="${next}"]`)?.click();
        },
      },
      {
        title: "A4 Front + Back Stitch",
        tag: "White A4 PDF/JPG",
        body: "Drop front & back ID cards, auto-strip background with Apple Vision, and align onto white A4.",
        target: el.navStitch,
        side: "left",
        slot: 2,
        tilt: -0.9,
        actionLabel: "Switch to A4 →",
        onAction: () => setStudioTool("stitch"),
      },
      {
        title: "Lossless AI Master Crop",
        tag: "Zero double-JPEG",
        body: "Pre-Crop enhances full native pixels. Post-Crop zooms inside the cached 4× AI Master without re-degrading.",
        target: stageTarget,
        side: "right",
        slot: 0,
        tilt: 1.3,
        actionLabel: "Focus Fix & Crop →",
        onAction: () => setStudioTool("single"),
      },
      {
        title: "Rule Bar & Auto-Copy",
        tag: "Exact KB + px",
        body: "Type any spec like 200x230 20-50kb jpg. Stepped downscale + sharpening hits exact bounds & copies.",
        target: ruleTarget,
        side: "right",
        slot: 1,
        tilt: -1.2,
        actionLabel: "Edit rule →",
        onAction: () => ruleTarget.querySelector("input")?.focus(),
      },
      {
        title: "Quick Presets",
        tag: "1-click specs",
        body: "Instant exam, passport, signature, avatar & A4 specs tuned to exact portal size limits.",
        target: el.studioPresetList,
        side: "bottom",
        slot: 0,
        tilt: 0.8,
        actionLabel: "Got it →",
        onAction: () => {},
      },
    ];
  }

  const ruleTarget = state.hasImage ? el.activeRuleWrap : el.idleRuleWrap;
  return [
    {
      title: "Rule Bar & Fix",
      tag: "Exact px + KB",
      body: "Type dimensions, KB range & format (e.g. 200x230 20-50kb jpg). Auto-copies fixed file to clipboard.",
      target: ruleTarget,
      side: "left",
      slot: 0,
      tilt: -1.3,
      actionLabel: "Type rule →",
      onAction: () => ruleTarget.querySelector("input")?.focus(),
    },
    {
      title: "Upscayl GPU Mode",
      tag: "Auto / Always / Fast",
      body: "Auto runs full-res AI on all crops & <=2000px images; Always forces AI on 4K+; Fast skips GPU.",
      target: document.querySelector('#optionsDrawer .seg-group[data-group="upscaleMode"]'),
      side: "left",
      slot: 1,
      tilt: 1.1,
      actionLabel: "Done →",
      onAction: () => {},
    },
    {
      title: "All 7 AI Models",
      tag: "UltraSharp default",
      body: "Choose UltraSharp (~0.9s, crispest text), High Fidelity (portraits), Digital Art (~0.4s) or Lite (~0.25s).",
      target: el.btnModelCompact,
      side: "right",
      slot: 0,
      tilt: 1.4,
      actionLabel: "Open 7 Models →",
      onAction: () => openModelModal(true),
    },
    {
      title: "TTA 8× Mode",
      tag: "5–8× slower",
      warn: true,
      body: "Averages 8 GPU passes to remove micro-artifacts on blurry text. Constraint: 5–8× slower compute.",
      target: document.querySelector('#optionsDrawer .seg-group[data-group="ttaMode"]'),
      side: "right",
      slot: 1,
      tilt: -1.1,
      actionLabel: "Toggle TTA →",
      onAction: () => {
        const next = state.ttaMode === "on" ? "off" : "on";
        document.querySelector(`.seg-group[data-group="ttaMode"] .seg-btn[data-val="${next}"]`)?.click();
      },
    },
    {
      title: "Face AI (Opt-In) + BG Strip",
      tag: "Default: Off (As-Is)",
      body: "Off keeps portraits 100% authentic. Switch Face AI to Auto or On to unblur blurry faces with CodeFormer.",
      target: document.querySelector('#optionsDrawer .seg-group[data-group="faceRestore"]') || document.querySelector('#optionsDrawer .seg-group[data-group="removeBG"]'),
      side: "bottom",
      slot: 0,
      tilt: -0.9,
      actionLabel: "Got it →",
      onAction: () => {},
    },
    {
      title: "Expand Full Studio",
      tag: "Pre/Post Crop & A4",
      body: "Open Studio for interactive cropping from the cached AI Master and 2-sided A4 ID sheet stitching.",
      target: el.btnExpandBottom,
      side: "bottom",
      slot: 1,
      tilt: 1.2,
      actionLabel: "Open Studio →",
      onAction: () => setStudioMode(true, "single"),
    },
  ];
}

function renderGuideAnnotations() {
  if (!state.guideOpen || !el.guideCards || !el.guidePaths) return;
  el.guideCards.innerHTML = "";
  el.guidePaths.innerHTML = "";

  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const cardBox = el.notchCard.getBoundingClientRect();
  const cardW = 228;
  const gapX = 28;
  const specs = getGuideAnnotations().filter((s) => s.target && s.target.getBoundingClientRect().width > 0);

  const sideGroups = { left: [], right: [], bottom: [] };
  specs.forEach((s) => sideGroups[s.side].push(s));

  const placeAndDraw = (s, x, y) => {
    const cx = Math.max(14, Math.min(vw - cardW - 14, x));
    const cy = Math.max(14, Math.min(vh - 150, y));

    const div = document.createElement("div");
    div.className = "guide-card";
    div.style.left = `${cx}px`;
    div.style.top = `${cy}px`;
    div.style.transform = `rotate(${s.tilt || 0}deg)`;

    div.innerHTML = `
      <div class="guide-card-head">
        <span class="guide-card-meta">
          <span class="guide-card-dots"><i></i><i></i><i></i></span>
          <span>Guide</span>
        </span>
        <span class="guide-card-tag${s.warn ? " warn" : ""}">${s.tag}</span>
      </div>
      <div class="guide-card-title">${s.title}</div>
      <div class="guide-card-body">${s.body}</div>
      <div class="guide-card-action">${s.actionLabel || "Try →"}</div>
    `;
    div.addEventListener("click", (e) => {
      e.stopPropagation();
      openGuide(false);
      if (s.onAction) s.onAction();
    });
    el.guideCards.appendChild(div);

    const gRect = div.getBoundingClientRect();
    const tRect = s.target.getBoundingClientRect();
    const tx = tRect.left + tRect.width / 2;
    const ty = tRect.top + tRect.height / 2;

    let sx, sy, c1x, c1y, c2x, c2y;
    if (s.side === "left") {
      sx = gRect.right;
      sy = gRect.top + gRect.height * 0.45;
      const dx = (tx - sx) * 0.55;
      c1x = sx + dx;
      c1y = sy - 14;
      c2x = tx - dx * 0.55;
      c2y = ty;
    } else if (s.side === "right") {
      sx = gRect.left;
      sy = gRect.top + gRect.height * 0.45;
      const dx = (tx - sx) * 0.55;
      c1x = sx + dx;
      c1y = sy - 14;
      c2x = tx - dx * 0.55;
      c2y = ty;
    } else {
      sx = gRect.left + gRect.width * 0.5;
      sy = gRect.top;
      const dy = (ty - sy) * 0.55;
      c1x = sx;
      c1y = sy + dy;
      c2x = tx;
      c2y = ty - dy * 0.45;
    }

    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("class", "guide-arrow-path");
    path.setAttribute("marker-end", "url(#guideArrowHead)");
    path.setAttribute("d", `M ${sx.toFixed(1)} ${sy.toFixed(1)} C ${c1x.toFixed(1)} ${c1y.toFixed(1)}, ${c2x.toFixed(1)} ${c2y.toFixed(1)}, ${tx.toFixed(1)} ${ty.toFixed(1)}`);
    el.guidePaths.appendChild(path);
  };

  const leftX = Math.max(16, cardBox.left - cardW - gapX);
  const rightX = Math.min(vw - cardW - 16, cardBox.right + gapX);
  const sideStep = state.studioMode ? 156 : 138;
  const startY = state.studioMode ? 36 : 22;

  sideGroups.left.forEach((s, i) => placeAndDraw(s, leftX, startY + i * sideStep));
  sideGroups.right.forEach((s, i) => placeAndDraw(s, rightX, startY + i * sideStep));

  const bottomCount = sideGroups.bottom.length;
  if (bottomCount > 0) {
    const totalW = bottomCount * cardW + (bottomCount - 1) * 24;
    const startBX = (vw - totalW) / 2;
    const by = Math.min(vh - 185, cardBox.bottom + 26);
    sideGroups.bottom.forEach((s, i) => placeAndDraw(s, startBX + i * (cardW + 24), by));
  }
}

async function init() {
  [
    el.engineLine,
    el.studioEngineLine,
    el.sourceMeta,
    el.liveLine,
    el.studioFeedback,
    el.stitchFeedback,
  ].forEach(attachHoverCue);

  el.heroSub.textContent = `Drop an image here or press ${pasteKey}. Drop. Fix. Paste.`;
  el.btnPaste.title = `Paste image from clipboard (${pasteKey})`;

  const boot = await window.bbpBootstrap();
  state.presets = boot.presets || [];
  state.models = boot.models || [];
  if (state.models.length === 0) {
    state.models = [{
      id: "ultrasharp-4x",
      label: "UltraSharp 4x",
      badge: "Best Crisp",
      description: "Reconstructs razor-sharp edges, fine text, documents, and high-detail photos.",
      bestFor: "Text, IDs, screenshots",
      speedNote: "~0.9s / crop · 33 MB",
      constraint: "3–10s on full 1080p frames.",
      recommended: true,
    }];
  }
  state.modelId = state.models[0].id;
  state.account = boot.account || null;
  state.appSettings = boot.settings || null;
  state.faceRestoreStatus = boot.faceRestore || null;
  if (state.appSettings && state.appSettings.soundEnabled) {
    state.soundEnabled = state.appSettings.soundEnabled;
  }
  if (el.shortcutPasteKbd) {
    el.shortcutPasteKbd.textContent = pasteKey;
  }
  syncRuleInputs(boot.defaultRule || "200x230 20-50kb jpg");
  syncModelUI();

  renderPresets();
  syncSoundButtons();
  renderAccountAndBilling();
  await validateRuleLive();
  await validateStitchRuleLive();
  wireEvents();
  connectBatchEvents();
  syncCardDimensions();
  syncPeekVisuals();
}

// ============================================================
// Settings, Account, Billing & Minimal macOS Sign-In Sheet
// ============================================================
const CHECKOUT_PRO_URL = "https://sizzie.app/upgrade";

function openSettings(tab = "account") {
  state.settingsTab = tab;
  if (!state.studioMode) {
    setStudioMode(true, "settings");
  } else {
    setStudioTool("settings");
  }
  setSettingsTab(tab);
  renderAccountAndBilling();
}

function setSettingsTab(tab) {
  const requested = tab === "billing" && !state.account?.signedIn ? "account" : tab;
  const valid = el.settingsTabs && el.settingsTabs[requested] ? requested : "account";
  state.settingsTab = valid;
  document.querySelectorAll("[data-settings-tab]").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.settingsTab === valid);
  });
  Object.entries(el.settingsTabs || {}).forEach(([k, node]) => {
    if (node) node.classList.toggle("hidden", k !== valid);
  });
  if (el.accDeleteConfirm) el.accDeleteConfirm.classList.add("hidden");
}

function initialsFromAccount(acc) {
  if (!acc || !acc.signedIn) return "";
  const base = (acc.displayName || acc.email || "BB").trim();
  const parts = base.split(/\s+/);
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
  return base.slice(0, 2).toUpperCase();
}

function renderAccountAndBilling() {
  const signedIn = Boolean(state.account && state.account.signedIn);
  const billingTabButton = document.querySelector('[data-settings-tab="billing"]');
  if (billingTabButton) billingTabButton.classList.toggle("hidden", !signedIn);
  if (!signedIn && state.settingsTab === "billing") setSettingsTab("account");

  const acc = state.account || {
    signedIn: false,
    email: "",
    displayName: "Local User",
    plan: "free",
    planStatus: "free",
    priceLabel: "$0",
    billingCycle: "forever",
    licenseKey: "",
    deviceLabel: "This computer",
    seatsUsed: 0,
    seatsMax: 0,
    paymentMethod: "",
    invoices: [],
  };
  const cfg = state.appSettings || {
    defaultRule: "200x230 20-50kb jpg",
    soundEnabled: state.soundEnabled || "on",
    autoCopy: true,
    outputDir: "",
  };
  const isPro = acc.planStatus === "active" &&
    (acc.plan === "pro" || acc.plan === "lifetime" || acc.plan === "studio");
  const isAnnualPro = isPro && acc.plan === "pro";
  const isLifetime = isPro && acc.plan === "lifetime";
  const isAttention = acc.planStatus === "attention";
  const accentProCard = (heading) => {
    if (!heading) return;
    heading.closest(".settings-card")?.classList.toggle("settings-card-pro", isPro);
  };
  accentProCard(el.accPlanTitle);
  accentProCard(el.billPlanName);
  accentProCard(el.billActionTitle);

  // Topbar Upgrade pill
  if (el.btnTopUpgrade) {
    el.btnTopUpgrade.classList.toggle("hidden", !acc.signedIn || isPro);
  }

  // Bottom-left sidebar dock
  const initials = initialsFromAccount(acc);
  if (el.sidebarAvatarIcon && el.sidebarAvatarText) {
    el.sidebarAvatarIcon.classList.toggle("hidden", Boolean(initials));
    el.sidebarAvatarText.classList.toggle("hidden", !initials);
    if (initials) el.sidebarAvatarText.textContent = initials;
  }
  if (el.sidebarAccountDot) {
    el.sidebarAccountDot.classList.toggle("pro", isPro);
    el.sidebarAccountDot.classList.toggle("signed-in", acc.signedIn && !isPro);
  }
  if (el.sidebarAccountName) {
    el.sidebarAccountName.textContent = acc.signedIn
      ? (acc.displayName || acc.email)
      : (isPro ? "Pro Lifetime" : "Local Free");
  }
  if (el.sidebarAccountSub) {
    el.sidebarAccountSub.textContent = isPro
      ? (acc.plan === "studio" ? "Studio 5-Pack" : isAnnualPro ? "Pro · Annual" : isLifetime ? "Pro Lifetime" : "Pro · Active")
      : (acc.signedIn ? "Free plan" : "Sign in or upgrade");
  }

  // Account tab
  if (el.accPlanTitle) {
    el.accPlanTitle.textContent = acc.plan === "studio"
      ? "Studio 5-Pack"
      : isPro
        ? isAnnualPro ? "Pro Annual" : "Pro Lifetime"
        : acc.signedIn
          ? "Free Plan"
          : "Sizzie Free";
  }
  if (el.accPlanBadge) {
    el.accPlanBadge.className = "status-chip " + (isAttention ? "attention" : isPro ? "active" : "free");
    el.accPlanBadge.textContent = isAttention ? "ATTENTION" : isPro ? "PRO" : "FREE";
  }
  if (el.accPlanDesc) {
    el.accPlanDesc.textContent = isPro
      ? `${isAnnualPro ? "Annual subscription" : acc.licenseKey || "Licensed"} · ${acc.seatsUsed || 1} of ${acc.seatsMax || 1} devices active (${acc.deviceLabel || "This Mac/PC"}).`
      : acc.signedIn
        ? `Signed in as ${acc.email}. Choose Pro annual or Pro Lifetime for 4× GPU Upscayl, Batch Queue & A4 Stitch.`
        : "Sign in with email or choose a Pro plan for 4× GPU Upscayl, Batch Queue & A4 Stitch.";
  }
  if (el.btnAccPrimaryCta) {
    el.btnAccPrimaryCta.textContent = isPro
      ? "Manage billing"
      : acc.signedIn
        ? "View plans"
        : "Sign in";
  }
  if (el.btnAccSecondaryCta) {
    el.btnAccSecondaryCta.textContent = isPro ? "Open checkout" : "Enter key";
  }
  if (el.accAuthTitle) {
    el.accAuthTitle.textContent = acc.signedIn ? "Log out" : "Sign in with email";
  }
  if (el.accAuthSub) {
    el.accAuthSub.textContent = acc.signedIn
      ? acc.email
      : "Passwordless 6-digit verification code";
  }

  // Billing tab
  if (el.billPlanName) {
    el.billPlanName.textContent = acc.plan === "studio"
      ? "Studio 5-Pack"
      : isPro
        ? isAnnualPro ? "Pro Annual" : "Pro Lifetime"
        : "Free Plan";
  }
  if (el.billPlanBadge) {
    el.billPlanBadge.className = "status-chip " + (isAttention ? "attention" : isPro ? "active" : "free");
    el.billPlanBadge.textContent = isAttention ? "PAYMENT FAILED" : isPro ? "ACTIVE" : "FREE";
  }
  if (el.billPlanSub) {
    el.billPlanSub.textContent = isPro
      ? `${isAnnualPro ? "Annual subscription" : "One-time license"} · ${acc.seatsUsed || 1} of ${acc.seatsMax || 1} devices`
      : "Single-image Drop, Fix & Paste runs locally forever.";
  }
  if (el.billPlanPrice) el.billPlanPrice.textContent = acc.priceLabel || "$0";
  if (el.billPlanCycle) el.billPlanCycle.textContent = "/" + (acc.billingCycle || "forever");

  if (el.billActionTitle) {
    el.billActionTitle.textContent = isPro
      ? isAnnualPro ? "Pro renews annually" : `License active (${acc.licenseKey || "Pro"})`
      : "Choose your Pro plan";
  }
  if (el.billActionSub) {
    el.billActionSub.textContent = isPro
      ? isAnnualPro
        ? "Auto-renews yearly · 1 device. Upgrade to Pro Lifetime for a one-time $50 purchase."
        : "License active on this device."
      : "Pro is $15/year and auto-renews. Pro Lifetime is $50 once. Each plan is limited to 1 device.";
  }
  if (el.btnBillCheckout) {
    el.btnBillCheckout.textContent = "Subscribe · $15/year";
    el.btnBillCheckout.classList.toggle("hidden", isPro);
  }
  if (el.btnBillLifetime) {
    el.btnBillLifetime.textContent = isAnnualPro ? "Upgrade · $50" : "Pro Lifetime · $50";
    el.btnBillLifetime.classList.toggle("hidden", isLifetime);
    el.btnBillLifetime.classList.toggle("glossy-pill-btn", isAnnualPro);
    el.btnBillLifetime.classList.toggle("glass-pill", !isAnnualPro);
  }
  if (el.btnBillToggleKey) {
    el.btnBillToggleKey.textContent = "Enter key";
    el.btnBillToggleKey.classList.toggle("hidden", isPro);
    if (isPro && el.billKeyDrawer) el.billKeyDrawer.classList.add("hidden");
  }
  if (el.billMethodTitle) {
    el.billMethodTitle.textContent = acc.paymentMethod || "No payment method linked";
  }
  if (el.billEmailTitle) {
    el.billEmailTitle.textContent = acc.signedIn ? acc.email : "Not signed in";
  }
  if (el.billDeviceSub) {
    el.billDeviceSub.textContent = `Device: ${acc.deviceLabel || "This computer"}`;
  }
  if (el.btnBillEditAccount) {
    el.btnBillEditAccount.textContent = acc.signedIn ? "Switch" : "Sign in";
  }

  // Invoices
  if (el.billInvoicesList) {
    const invs = acc.invoices || [];
    if (invs.length === 0) {
      el.billInvoicesList.innerHTML = `
        <div class="settings-row">
          <span class="settings-row-sub">No invoices yet — running on Free tier.</span>
        </div>
      `;
    } else {
      el.billInvoicesList.innerHTML = invs.map((inv, index) => `
        <div class="settings-row">
          <div class="invoice-left">
            <span class="settings-row-title">${inv.date}</span>
            <span class="status-chip ${inv.status === "due" ? "attention" : "active"}">${inv.status === "due" ? "DUE" : "PAID"}</span>
          </div>
          <div class="invoice-right">
            <span class="invoice-amount">${inv.amount}</span>
            <button type="button" class="glossy-pill-btn invoice-dl-btn" data-invoice-index="${index}" title="Download invoice" aria-label="Download invoice">
              <span class="material-symbols-rounded">arrow_downward</span>
            </button>
          </div>
        </div>
      `).join("");
      el.billInvoicesList.querySelectorAll(".invoice-dl-btn").forEach((btn) => {
        btn.addEventListener("click", async () => {
          if (!window.bbpDownloadDodoInvoice) {
            setBillingInlineMessage(
              el.billInvoiceFeedback,
              "Invoice downloads aren't available right now. Please try again later.",
              true,
            );
            return;
          }
          if (state.pickingFile) return;
          const reopenBilling = state.expanded;
          btn.disabled = true;
          state.pickingFile = true;
          setBillingInlineMessage(el.billInvoiceFeedback, "");
          let savedPath = "";
          let downloadFailed = false;
          try {
            const invoice = invs[Number(btn.dataset.invoiceIndex)];
            if (!invoice) throw new Error("Invoice could not be found.");
            savedPath = await window.bbpDownloadDodoInvoice(invoice.id);
          } catch (err) {
            downloadFailed = !String(err).toLowerCase().includes("cancelled");
          }

          if (savedPath) {
            const fileName = String(savedPath).split(/[\\/]/).pop();
            if (fileName) setBillingInlineMessage(el.billInvoiceFeedback, `Invoice saved as ${fileName}.`);
            soundCue("copy");
            await showDownloadSavedBulge(fileName);
          } else {
            if (reopenBilling) {
              try {
                await window.bbpSetExpanded(true);
              } catch {
                downloadFailed = true;
              }
            }
            if (downloadFailed) {
              setBillingInlineMessage(
                el.billInvoiceFeedback,
                "We couldn't download this invoice. Please try again later.",
                true,
              );
            }
          }
          state.pickingFile = false;
          btn.disabled = false;
          if (savedPath) {
            window.bbpSetInteractionLock(false);
          } else {
            updateInteractionLock();
          }
        });
      });
    }
  }

  // General prefs
  if (el.prefDefaultRule && document.activeElement !== el.prefDefaultRule) {
    el.prefDefaultRule.value = cfg.defaultRule || "200x230 20-50kb jpg";
  }
  if (el.prefOutputDir) {
    el.prefOutputDir.textContent = cfg.outputDir || "Local application support folder";
  }
  if (el.prefAutoCopyGroup) {
    el.prefAutoCopyGroup.querySelectorAll(".seg-btn").forEach((btn) => {
      const want = btn.dataset.autocopy === "on";
      btn.classList.toggle("active", want === Boolean(cfg.autoCopy));
    });
  }

  // AI & Models tab
  if (el.settingsFaceStatusSub && el.settingsFaceChip) {
    const fs = state.faceRestoreStatus || {};
    if (fs.ready) {
      el.settingsFaceStatusSub.textContent = "CodeFormer ONNX runtime ready on this machine.";
      el.settingsFaceChip.className = "status-chip active";
      el.settingsFaceChip.textContent = "READY";
    } else if (fs.supported) {
      el.settingsFaceStatusSub.textContent = "Supported on macOS — downloads once when Face AI is enabled.";
      el.settingsFaceChip.className = "status-chip free";
      el.settingsFaceChip.textContent = "ON DEMAND";
    } else {
      el.settingsFaceStatusSub.textContent = "Currently available on macOS Apple Silicon.";
      el.settingsFaceChip.className = "status-chip free";
      el.settingsFaceChip.textContent = "MACOS";
    }
  }
  if (el.settingsModelsList) {
    el.settingsModelsList.innerHTML = (state.models || []).map((m) => `
      <div class="settings-row">
        <div class="settings-row-text">
          <span class="settings-row-title">${m.label}</span>
          <span class="settings-row-sub">${m.bestFor || m.description || ""}</span>
        </div>
        <span class="status-chip ${m.recommended ? "active" : "free"}">${m.badge || "4×"}</span>
      </div>
    `).join("");
  }
}

async function openExternalSafe(url) {
  if (!window.bbpOpenExternalURL) return;
  try {
    await window.bbpOpenExternalURL(url);
  } catch (err) {
    setFeedback("err", String(err));
  }
}

let billCheckoutMsgTimer = null;
let billCheckoutFadeTimer = null;
const billingInlineMessageTimers = new WeakMap();
const billingInlineFadeTimers = new WeakMap();

function setBillingCheckoutMessage(message, isError = false, autoDismiss = isError) {
  if (!el.billCheckoutFeedback) return;
  const node = el.billCheckoutFeedback;
  if (billCheckoutMsgTimer) { clearTimeout(billCheckoutMsgTimer); billCheckoutMsgTimer = null; }
  if (billCheckoutFadeTimer) { clearTimeout(billCheckoutFadeTimer); billCheckoutFadeTimer = null; }
  node.classList.remove("fading");
  node.textContent = message;
  node.classList.remove("hidden", "err");
  if (isError) node.classList.add("err");
  if (!autoDismiss) return;
  billCheckoutMsgTimer = setTimeout(() => {
    billCheckoutMsgTimer = null;
    node.classList.add("fading");
    billCheckoutFadeTimer = setTimeout(() => {
      node.classList.add("hidden");
      node.textContent = "";
      node.classList.remove("fading", "err");
      billCheckoutFadeTimer = null;
    }, 300);
  }, 6000);
}

function setBillingInlineMessage(node, message, isError = false) {
  if (!node) return;
  const messageTimer = billingInlineMessageTimers.get(node);
  if (messageTimer) clearTimeout(messageTimer);
  const fadeTimer = billingInlineFadeTimers.get(node);
  if (fadeTimer) clearTimeout(fadeTimer);
  billingInlineMessageTimers.delete(node);
  billingInlineFadeTimers.delete(node);

  if (!message) {
    if (node.classList.contains("hidden")) {
      node.textContent = "";
      node.classList.remove("err", "fading");
      return;
    }
    node.classList.add("fading");
    billingInlineFadeTimers.set(node, setTimeout(() => {
      node.classList.add("hidden");
      node.textContent = "";
      node.classList.remove("err", "fading");
      billingInlineFadeTimers.delete(node);
    }, 360));
    return;
  }

  node.textContent = message;
  node.classList.remove("hidden");
  node.classList.toggle("err", isError);
  node.classList.remove("fading");
  billingInlineMessageTimers.set(node, setTimeout(() => {
    node.classList.add("fading");
    billingInlineFadeTimers.set(node, setTimeout(() => {
      node.classList.add("hidden");
      node.textContent = "";
      node.classList.remove("err", "fading");
      billingInlineMessageTimers.delete(node);
      billingInlineFadeTimers.delete(node);
    }, 360));
  }, 6000));
}

async function openDodoCustomerPortal(onError, button) {
  if (button) button.disabled = true;
  try {
    if (!window.bbpCreateDodoCustomerPortalSession || !window.bbpOpenExternalURL) {
      throw new Error("Billing isn't available right now.");
    }
    const portalURL = await window.bbpCreateDodoCustomerPortalSession();
    await window.bbpOpenExternalURL(portalURL);
  } catch {
    onError("We couldn't open the billing page. Please try again later.");
  } finally {
    if (button) button.disabled = false;
  }
}

async function pollDodoCheckout(stateToken) {
  for (let attempt = 0; attempt < 120; attempt += 1) {
    await new Promise((resolve) => setTimeout(resolve, 3000));
    try {
      const response = await fetch(`/billing/status?state=${encodeURIComponent(stateToken)}`, {
        cache: "no-store",
      });
      if (!response.ok) {
        setBillingCheckoutMessage(
          "We couldn't confirm your payment yet. Please check Billing again shortly.",
          true,
        );
        return;
      }
      const checkout = await response.json();
      if (checkout.status === "succeeded") {
        state.account = checkout.account || await window.bbpGetAccountState();
        renderAccountAndBilling();
        setBillingCheckoutMessage("Payment confirmed. Your Sizzie plan is active.", false, true);
        soundCue("copy");
        return;
      }
      if (checkout.status === "failed" || checkout.status === "cancelled" || checkout.status === "expired") {
        setBillingCheckoutMessage("Checkout was not completed. You can try again.", true);
        return;
      }
    } catch {
      setBillingCheckoutMessage(
        "We couldn't check your payment status. Please check your connection and try again.",
        true,
      );
    }
  }
  setBillingCheckoutMessage("Still waiting for payment confirmation. Reopen Billing to check again.", true);
}

window.__bbpDodoPaymentCompleted = async () => {
  if (!window.bbpGetAccountState) return;
  try {
    state.account = await window.bbpGetAccountState();
    renderAccountAndBilling();
    setBillingCheckoutMessage("Payment confirmed. Your Sizzie plan is active.", false, true);
    soundCue("copy");
  } catch {
    setBillingCheckoutMessage(
      "Your payment went through, but we couldn't refresh your plan. Restart Sizzie to see the update.",
      true,
    );
  }
};

async function startBrowserSignInSafe() {
  if (!window.bbpStartBrowserSignIn) {
    setFeedback("err", "Browser sign-in is unavailable in this build.");
    return;
  }
  try {
    if (state.expanded) {
      window.__setNotchExpanded(false);
      await window.bbpSetExpanded(false).catch(() => {});
    }
    const res = await window.bbpStartBrowserSignIn();
    triggerSignInBulge((res && res.code) || "");
  } catch (err) {
    setFeedback("err", String(err));
  }
}

async function persistSettingsPatch(patch) {
  if (!window.bbpUpdateSettings) return null;
  const cur = state.appSettings || {
    defaultRule: "200x230 20-50kb jpg",
    soundEnabled: state.soundEnabled || "on",
    autoCopy: true,
  };
  const next = {
    defaultRule: patch.defaultRule !== undefined ? patch.defaultRule : cur.defaultRule,
    soundEnabled: patch.soundEnabled !== undefined ? patch.soundEnabled : state.soundEnabled,
    autoCopy: patch.autoCopy !== undefined ? patch.autoCopy : cur.autoCopy,
  };
  const saved = await window.bbpUpdateSettings(next);
  state.appSettings = saved;
  return saved;
}

function setAuthStep(step, loadingMsg = "Sending verification code…") {
  if (el.authStepEmail) el.authStepEmail.classList.toggle("hidden", step !== "email");
  if (el.authStepLoading) el.authStepLoading.classList.toggle("hidden", step !== "loading");
  if (el.authStepCode) el.authStepCode.classList.toggle("hidden", step !== "code");
  if (el.authLoadingText) el.authLoadingText.textContent = loadingMsg;
}

function openAuthModal(step = "email") {
  if (!el.authModal) return;
  el.authModal.classList.remove("hidden");
  if (el.authEmailErr) el.authEmailErr.classList.add("hidden");
  if (el.authCodeErr) el.authCodeErr.classList.add("hidden");
  if (el.authDemoHint) el.authDemoHint.classList.add("hidden");
  setAuthStep(step);
  if (step === "email" && el.authEmailInput) {
    el.authEmailInput.value = (state.account && state.account.email) || "";
    setTimeout(() => el.authEmailInput.focus(), 40);
  } else if (step === "code" && el.authCodeInput) {
    el.authCodeInput.value = "";
    setTimeout(() => el.authCodeInput.focus(), 40);
  }
}

function closeAuthModal() {
  if (el.authModal) el.authModal.classList.add("hidden");
}

function formatOtpValue(raw) {
  const digits = String(raw || "").replace(/\D/g, "").slice(0, 6);
  return digits.length > 3 ? digits.slice(0, 3) + " " + digits.slice(3) : digits;
}

async function startDodoCheckout(plan, button) {
  if (state.expanded) {
    window.__setNotchExpanded(false);
    await window.bbpSetExpanded(false).catch(() => {});
    await waitForCollapseFlush();
  }
  if (!state.account?.signedIn) {
    setBillingCheckoutMessage("Sign in before starting checkout.", true);
    return;
  }
  button.disabled = true;
  setBillingCheckoutMessage("Creating a secure Dodo Payments checkout…");
  try {
    const response = await fetch("/billing/checkout", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ plan }),
    });
    if (!response.ok) {
      setBillingCheckoutMessage(
        "We couldn't start checkout. Please try again later.",
        true,
      );
      return;
    }
    const checkout = await response.json();
    if (!checkout.checkoutUrl || !checkout.state) {
      throw new Error("Dodo Payments returned an incomplete checkout");
    }
    if (!window.bbpOpenExternalURL) {
      throw new Error("Opening checkout is unavailable in this build");
    }
    await window.bbpOpenExternalURL(checkout.checkoutUrl);
    setBillingCheckoutMessage("Checkout opened in your browser. This panel will update when payment is confirmed.");
    void pollDodoCheckout(checkout.state);
  } catch {
    setBillingCheckoutMessage(
      "We couldn't start checkout. Please try again later.",
      true,
    );
  } finally {
    button.disabled = false;
  }
}

function wireSettingsAndAuthEvents() {
  if (el.btnTopUpgrade) {
    el.btnTopUpgrade.addEventListener("click", () => openSettings("billing"));
  }
  if (el.btnTopSettings) {
    el.btnTopSettings.addEventListener("click", () => {
      if (state.studioMode && state.studioTool === "settings") {
        setStudioTool(state.lastWorkspaceTool || "single");
      } else {
        openSettings(state.settingsTab || "account");
      }
    });
  }
  if (el.btnSidebarAccount) {
    el.btnSidebarAccount.addEventListener("click", () => openSettings("account"));
  }
  if (el.btnSidebarSettings) {
    el.btnSidebarSettings.addEventListener("click", () => openSettings("billing"));
  }
  if (el.btnSettingsBack) {
    el.btnSettingsBack.addEventListener("click", () => {
      setStudioTool(state.lastWorkspaceTool || "single");
    });
  }

  document.querySelectorAll("[data-settings-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      setSettingsTab(btn.dataset.settingsTab);
      soundCue("tick");
    });
  });

  // Account actions
  if (el.btnAccPrimaryCta) {
    el.btnAccPrimaryCta.addEventListener("click", async () => {
      const acc = state.account || {};
      const isPro = acc.planStatus === "active" &&
        (acc.plan === "pro" || acc.plan === "lifetime" || acc.plan === "studio");
      if (isPro && acc.signedIn) {
        setBillingInlineMessage(el.accPlanFeedback, "");
        if (state.expanded) {
          window.__setNotchExpanded(false);
          await window.bbpSetExpanded(false).catch(() => {});
          await waitForCollapseFlush();
        }
        await openDodoCustomerPortal(
          (message) => setBillingInlineMessage(el.accPlanFeedback, message, true),
          el.btnAccPrimaryCta,
        );
      } else if (acc.signedIn) {
        setSettingsTab("billing");
      } else {
        await startBrowserSignInSafe();
      }
    });
  }
  if (el.btnAccSecondaryCta) {
    el.btnAccSecondaryCta.addEventListener("click", () => {
      const acc = state.account || {};
      const isPro = acc.planStatus === "active" &&
        (acc.plan === "pro" || acc.plan === "lifetime" || acc.plan === "studio");
      if (isPro) {
        openExternalSafe(CHECKOUT_PRO_URL);
      } else {
        setSettingsTab("billing");
        if (el.billKeyDrawer) el.billKeyDrawer.classList.remove("hidden");
        if (el.billKeyInput) setTimeout(() => el.billKeyInput.focus(), 60);
      }
    });
  }
  if (el.btnAccAuthAction) {
    el.btnAccAuthAction.addEventListener("click", async () => {
      const acc = state.account || {};
      if (acc.signedIn && window.bbpSignOut) {
        state.account = await window.bbpSignOut();
        renderAccountAndBilling();
        soundCue("tick");
      } else {
        await startBrowserSignInSafe();
      }
    });
  }
  if (el.btnAccDelete) {
    el.btnAccDelete.addEventListener("click", () => {
      if (el.accDeleteConfirm) el.accDeleteConfirm.classList.toggle("hidden");
    });
  }
  if (el.btnAccDeleteCancel) {
    el.btnAccDeleteCancel.addEventListener("click", () => {
      if (el.accDeleteConfirm) el.accDeleteConfirm.classList.add("hidden");
    });
  }
  if (el.btnAccDeleteConfirm) {
    el.btnAccDeleteConfirm.addEventListener("click", async () => {
      if (!window.bbpDeleteAccountData) return;
      state.account = await window.bbpDeleteAccountData();
      state.appSettings = {
        defaultRule: "200x230 20-50kb jpg",
        soundEnabled: "on",
        autoCopy: true,
        outputDir: (state.appSettings && state.appSettings.outputDir) || "",
      };
      state.soundEnabled = "on";
      syncSoundButtons();
      syncRuleInputs("200x230 20-50kb jpg");
      if (el.accDeleteConfirm) el.accDeleteConfirm.classList.add("hidden");
      renderAccountAndBilling();
      soundCue("tick");
    });
  }
  if (el.btnAccQuit) {
    el.btnAccQuit.addEventListener("click", () => window.bbpWindowClose());
  }

  // Billing actions
  for (const [button, plan] of [[el.btnBillCheckout, "pro"], [el.btnBillLifetime, "lifetime"]]) {
    if (button) {
      button.addEventListener("click", () => void startDodoCheckout(plan, button));
    }
  }
  if (el.btnBillToggleKey) {
    el.btnBillToggleKey.addEventListener("click", () => {
      if (!el.billKeyDrawer) return;
      el.billKeyDrawer.classList.toggle("hidden");
      if (!el.billKeyDrawer.classList.contains("hidden") && el.billKeyInput) {
        setTimeout(() => el.billKeyInput.focus(), 40);
      }
    });
  }
  if (el.btnBillActivateKey) {
    el.btnBillActivateKey.addEventListener("click", async () => {
      if (!window.bbpActivateLicense || !el.billKeyInput) return;
      try {
        const nextAcc = await window.bbpActivateLicense(el.billKeyInput.value);
        state.account = nextAcc;
        el.billKeyInput.value = "";
        if (el.billKeyFeedback) {
          el.billKeyFeedback.textContent = "License activated on this device!";
          el.billKeyFeedback.classList.remove("hidden", "err");
        }
        renderAccountAndBilling();
        soundCue("copy");
      } catch (err) {
        if (el.billKeyFeedback) {
          el.billKeyFeedback.textContent = String(err);
          el.billKeyFeedback.classList.remove("hidden");
          el.billKeyFeedback.classList.add("err");
        }
        soundCue("error");
      }
    });
  }
  if (el.btnBillUpdateMethod) {
    el.btnBillUpdateMethod.addEventListener("click", () => {
      setBillingInlineMessage(el.billCheckoutFeedback, "");
      void openDodoCustomerPortal(
        (message) => setBillingInlineMessage(el.billCheckoutFeedback, message, true),
        el.btnBillUpdateMethod,
      );
    });
  }
  if (el.btnBillEditAccount) {
    el.btnBillEditAccount.addEventListener("click", () => openAuthModal("email"));
  }

  // General prefs
  if (el.prefAutoCopyGroup) {
    el.prefAutoCopyGroup.querySelectorAll(".seg-btn").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const autoCopy = btn.dataset.autocopy === "on";
        try {
          await persistSettingsPatch({ autoCopy });
          renderAccountAndBilling();
        } catch (_) {}
      });
    });
  }
  if (el.btnSavePrefs) {
    el.btnSavePrefs.addEventListener("click", async () => {
      if (!el.prefDefaultRule) return;
      try {
        const saved = await persistSettingsPatch({ defaultRule: el.prefDefaultRule.value });
        if (saved) syncRuleInputs(saved.defaultRule);
        if (el.prefSaveStatus) {
          el.prefSaveStatus.textContent = "Preferences saved.";
          el.prefSaveStatus.classList.remove("hidden", "err");
        }
        soundCue("copy");
      } catch (err) {
        if (el.prefSaveStatus) {
          el.prefSaveStatus.textContent = String(err);
          el.prefSaveStatus.classList.remove("hidden");
          el.prefSaveStatus.classList.add("err");
        }
        soundCue("error");
      }
    });
  }
  if (el.btnOpenOutputDir) {
    el.btnOpenOutputDir.addEventListener("click", () => window.bbpRevealOutput && window.bbpRevealOutput());
  }

  // Auth modal flow
  if (el.btnCloseAuthModal) {
    el.btnCloseAuthModal.addEventListener("click", closeAuthModal);
  }
  if (el.authModal) {
    el.authModal.addEventListener("mousedown", (e) => {
      if (e.target === el.authModal) closeAuthModal();
    });
  }
  if (el.btnAuthUseKey) {
    el.btnAuthUseKey.addEventListener("click", () => {
      closeAuthModal();
      openSettings("billing");
      if (el.billKeyDrawer) el.billKeyDrawer.classList.remove("hidden");
      if (el.billKeyInput) setTimeout(() => el.billKeyInput.focus(), 60);
    });
  }

  const sendCode = async (e) => {
    if (e) e.preventDefault();
    if (!el.authEmailInput || !window.bbpSendAuthCode) return;
    const email = el.authEmailInput.value.trim();
    if (el.authEmailErr) el.authEmailErr.classList.add("hidden");
    setAuthStep("loading", "Sending verification code…");
    try {
      const [res] = await Promise.all([
        window.bbpSendAuthCode(email),
        new Promise((r) => setTimeout(r, 420)),
      ]);
      state.authEmailPending = res.email;
      if (el.authCodeSentTo) el.authCodeSentTo.textContent = `Code sent to ${res.email}`;
      if (el.authDemoHint) {
        if (res.demoCode) {
          el.authDemoHint.textContent = `Local code: ${formatOtpValue(res.demoCode)}`;
          el.authDemoHint.classList.remove("hidden");
        } else {
          el.authDemoHint.classList.add("hidden");
        }
      }
      setAuthStep("code");
      if (el.authCodeInput) {
        el.authCodeInput.value = "";
        setTimeout(() => el.authCodeInput.focus(), 40);
      }
      soundCue("tick");
    } catch (err) {
      setAuthStep("email");
      if (el.authEmailErr) {
        el.authEmailErr.textContent = String(err);
        el.authEmailErr.classList.remove("hidden");
      }
      soundCue("error");
    }
  };

  if (el.authStepEmail) {
    el.authStepEmail.addEventListener("submit", sendCode);
  }
  if (el.btnAuthResend) {
    el.btnAuthResend.addEventListener("click", () => sendCode());
  }
  if (el.authCodeInput) {
    el.authCodeInput.addEventListener("input", () => {
      el.authCodeInput.value = formatOtpValue(el.authCodeInput.value);
    });
  }
  if (el.authStepCode) {
    el.authStepCode.addEventListener("submit", async (e) => {
      e.preventDefault();
      if (!el.authCodeInput || !window.bbpVerifyAuthCode) return;
      if (el.authCodeErr) el.authCodeErr.classList.add("hidden");
      setAuthStep("loading", "Signing you in…");
      try {
        const [acc] = await Promise.all([
          window.bbpVerifyAuthCode(state.authEmailPending, el.authCodeInput.value),
          new Promise((r) => setTimeout(r, 380)),
        ]);
        state.account = acc;
        closeAuthModal();
        renderAccountAndBilling();
        soundCue("copy");
      } catch (err) {
        setAuthStep("code");
        if (el.authCodeErr) {
          el.authCodeErr.textContent = String(err);
          el.authCodeErr.classList.remove("hidden");
        }
        soundCue("error");
      }
    });
  }
}

// ============================================================
// Exterior Arc Ferris Wheel & Centered Portal Viewport
// ============================================================
const orbitCardEls = new Map();

async function enqueueDroppedFiles(files) {
  try {
    const items = [];
    for (const f of files) {
      if (f.type && !f.type.startsWith("image/") && !/\.(jpe?g|png|webp|bmp|gif|tiff?)$/i.test(f.name || "")) {
        continue;
      }
      const dataURL = await loadFileAsDataURL(f);
      items.push({ fileName: f.name || "image.png", dataURL });
    }
    if (items.length === 0) return;
    state.batchManualLock = false;
    state._pendingSelectId = "";
    const snap = await window.bbpAddBatchFiles(items, currentProcessOptions(0));
    applyBatchSnapshot(snap);
    window.bbpSetExpanded(true);
    soundCue("drop");
  } catch (err) {
    setFeedback("err", String(err));
    soundCue("error");
  }
}

function activeBatchJob() {
  const jobs = (state.batch && state.batch.jobs) || [];
  if (!jobs.length) return null;
  return jobs.find((j) => j.id === state.batch.activeId) || jobs[0];
}

async function rerunActiveBatchJob(nextVar) {
  const j = activeBatchJob();
  if (!j) return;
  try {
    const opts = currentProcessOptions(0);
    const sameConfig =
      j.options &&
      String(j.options.ruleText || "").trim().toLowerCase() === String(opts.ruleText || "").trim().toLowerCase() &&
      j.options.modelId === opts.modelId &&
      Boolean(j.options.ttaMode) === Boolean(opts.ttaMode) &&
      j.options.upscaleMode === opts.upscaleMode &&
      j.options.fitMode === opts.fitMode &&
      j.options.removeBg === opts.removeBg &&
      j.options.faceRestore === opts.faceRestore;
    const snap = await window.bbpRerunBatchJob(j.id, opts, Boolean(nextVar && sameConfig));
    applyBatchSnapshot(snap);
    soundCue("start");
  } catch (err) {
    setFeedback("err", String(err));
    soundCue("error");
  }
}

function capturePortalSnapshot() {
  const pickSrc = (imgA, imgB) => (imgA && imgA.getAttribute("src")) || (imgB && imgB.getAttribute("src")) || "";
  return {
    compactUrl: pickSrc(el.imgAfter, el.imgBefore),
    studioUrl: pickSrc(el.studioImgAfter, el.studioImgBefore),
  };
}

function animateWrapPortal(wrapEl, incomingEls, ghostUrl, enterDir) {
  if (!wrapEl || !enterDir) return;
  const dur = 380;
  const ease = "cubic-bezier(0.22, 1, 0.36, 1)";
  wrapEl.querySelectorAll(".portal-ghost").forEach((g) => g.remove());

  if (ghostUrl) {
    const ghost = document.createElement("img");
    ghost.className = "portal-ghost";
    ghost.src = ghostUrl;
    ghost.alt = "";
    wrapEl.appendChild(ghost);
    const outAnim = ghost.animate(
      [
        { transform: "translateX(0%) rotate(0deg) scale(1)", opacity: 1 },
        { transform: `translateX(${-enterDir * 112}%) rotate(${-enterDir * 5}deg) scale(0.90)`, opacity: 0.15 },
      ],
      { duration: dur, easing: ease, fill: "forwards" },
    );
    outAnim.onfinish = () => ghost.remove();
  }

  incomingEls.forEach((node) => {
    if (!node || node.classList.contains("hidden")) return;
    if (node._portalAnim) node._portalAnim.cancel();
    node._portalAnim = node.animate(
      [
        { transform: `translateX(${enterDir * 112}%) rotate(${enterDir * 5}deg) scale(0.90)`, opacity: 0.25 },
        { transform: "translateX(0%) rotate(0deg) scale(1)", opacity: 1 },
      ],
      { duration: dur, easing: ease, fill: "none" },
    );
  });
}

function triggerPortalTransition(dir, prevSnap) {
  if (!dir) return;
  animateWrapPortal(
    el.compareWrap,
    [el.imgBefore, el.compareAfter, el.compareLine],
    prevSnap ? prevSnap.compactUrl : "",
    dir,
  );
  if (state.studioMode && state.studioTool === "single") {
    animateWrapPortal(
      el.studioCompareWrap,
      [el.studioImgBefore, el.studioCompareAfter, el.studioCompareLine],
      prevSnap ? prevSnap.studioUrl : "",
      dir,
    );
  }
}

function stopAutoOrbitTimers() {
  if (state.autoOrbitTimer) {
    clearInterval(state.autoOrbitTimer);
    state.autoOrbitTimer = null;
  }
  if (state.autoAdvanceOnDoneTimer) {
    clearTimeout(state.autoAdvanceOnDoneTimer);
    state.autoAdvanceOnDoneTimer = null;
  }
}

function shouldAutoOrbitNow() {
  const busy = state.batch && (state.batch.queued + state.batch.running) > 0;
  return Boolean(
    busy &&
    state.batch.total > 1 &&
    state.expanded &&
    !state.pickingFile &&
    state.studioTool !== "stitch",
  );
}

function syncAutoOrbitLoop() {
  if (!shouldAutoOrbitNow()) {
    if (!state.batch || (state.batch.queued + state.batch.running) === 0 || state.batch.total <= 1) {
      stopAutoOrbitTimers();
    }
    return;
  }
  if (!state.autoOrbitTimer) {
    state.autoOrbitTimer = setInterval(() => {
      if (!shouldAutoOrbitNow()) return;
      rotateFerris(1, 0, true);
    }, 1350);
  }
}

function pulseFerrisMoving() {
  if (state._ferrisMoveTimer) clearTimeout(state._ferrisMoveTimer);
  if (el.ferrisOrbitLayer) el.ferrisOrbitLayer.classList.add("is-moving");
  if (el.compareWrap) el.compareWrap.classList.add("is-ferris-moving");
  if (el.studioCompareWrap) el.studioCompareWrap.classList.add("is-ferris-moving");
  if (state.dotSwirlCompact) state.dotSwirlCompact.setBoost(true);
  if (state.dotSwirlStudio) state.dotSwirlStudio.setBoost(true);
  state._ferrisMoveTimer = setTimeout(() => {
    state._ferrisMoveTimer = null;
    if (el.ferrisOrbitLayer) el.ferrisOrbitLayer.classList.remove("is-moving");
    if (el.compareWrap) el.compareWrap.classList.remove("is-ferris-moving");
    if (el.studioCompareWrap) el.studioCompareWrap.classList.remove("is-ferris-moving");
    if (state.dotSwirlCompact) state.dotSwirlCompact.setBoost(false);
    if (state.dotSwirlStudio) state.dotSwirlStudio.setBoost(false);
  }, 440);
}

async function cancelActiveWork() {
  stopAutoOrbitTimers();
  state.batchManualLock = false;
  soundCue("error");
  if (state.batch && (state.batch.queued + state.batch.running) > 0 && window.bbpCancelBatch) {
    try {
      const snap = await window.bbpCancelBatch();
      applyBatchSnapshot(snap);
    } catch (_) {}
  }
  if (state.processing && window.bbpCancelProcess) {
    window.bbpCancelProcess().catch(() => {});
  }
}

function switchActiveBatchJob(nextId, enterDir, isAuto = false) {
  if (!isAuto) {
    state.batchManualLock = true;
    stopAutoOrbitTimers();
  }
  const prevId = state.batch.activeId || state.lastActiveBatchId;
  state.portalSlideDir = enterDir >= 0 ? 1 : -1;
  state._lastOrbitSwap = { outgoingId: prevId, enterSide: state.portalSlideDir };
  state._pendingSelectId = nextId;
  state.batch.activeId = nextId;
  pulseFerrisMoving();
  hydrateActiveBatchJob();
  renderFerrisOrbit();
  if (!isAuto) soundCue("hover");
  window.bbpSelectBatchJob(nextId).catch(() => {});
}

function rotateFerris(delta, explicitDir = 0, isAuto = false) {
  const jobs = (state.batch && state.batch.jobs) || [];
  if (jobs.length <= 1) return;
  let idx = jobs.findIndex((j) => j.id === state.batch.activeId);
  if (idx < 0) idx = 0;
  const next = (idx + delta + jobs.length) % jobs.length;
  switchActiveBatchJob(jobs[next].id, explicitDir || (delta >= 0 ? 1 : -1), isAuto);
}

function selectFerrisJob(jobId, d) {
  if (!jobId || jobId === state.batch.activeId) return;
  switchActiveBatchJob(jobId, d >= 0 ? 1 : -1, false);
}

function syncBatchControls() {
  const jobs = (state.batch && state.batch.jobs) || [];
  const total = jobs.length;
  const inBatch = total > 0 && state.studioTool !== "stitch";
  const multi = inBatch && total > 1;
  const hasDone = inBatch && (state.batch.done || 0) > 0;

  let activeIdx = jobs.findIndex((j) => j.id === state.batch.activeId);
  if (activeIdx < 0) activeIdx = 0;
  const badgeLabel = `${activeIdx + 1} / ${total}`;

  [el.btnBatchPrevCompact, el.btnBatchNextCompact, el.btnBatchPrevStudio, el.btnBatchNextStudio].forEach((b) => {
    if (b) b.classList.toggle("hidden", !multi);
  });
  if (el.compactBatchBadge) {
    el.compactBatchBadge.textContent = badgeLabel;
    el.compactBatchBadge.classList.toggle("hidden", !multi);
  }
  if (el.studioBatchBadge) {
    el.studioBatchBadge.textContent = badgeLabel;
    el.studioBatchBadge.classList.toggle("hidden", !multi);
  }
  if (el.btnApplyAllCompact) el.btnApplyAllCompact.classList.toggle("hidden", !multi);
  if (el.btnApplyAllStudio) el.btnApplyAllStudio.classList.toggle("hidden", !multi);
  if (el.btnSaveAllCompact) el.btnSaveAllCompact.classList.toggle("hidden", !hasDone || total <= 1);
  if (el.btnSaveAllStudio) el.btnSaveAllStudio.classList.toggle("hidden", !hasDone || total <= 1);
}

function hydrateActiveBatchJob() {
  syncBatchControls();
  const active = activeBatchJob();
  if (!active || state.studioTool === "stitch") return;

  const isSwitch = active.id !== state.lastActiveBatchId;
  const switchDir = isSwitch ? (state.portalSlideDir || 1) : 0;
  const prevSnap = isSwitch && state.lastActiveBatchId ? capturePortalSnapshot() : null;
  if (isSwitch) {
    state.portalSlideDir = 0;
    state.lastActiveBatchId = active.id;
    state.variation = 0;
    state.preCrop = DEFAULT_CROP();
    state.postCrop = DEFAULT_CROP();
    state.rotateDeg = 0;
  }

  state.hasImage = true;
  state.sourceInfo = {
    fileName: active.fileName,
    width: active.sourceWidth,
    height: active.sourceHeight,
    previewUrl: active.sourcePreviewUrl,
  };

  el.idleView.classList.add("hidden");
  el.activeView.classList.remove("hidden");
  el.btnResetCompact.classList.remove("hidden");
  el.btnResetSingle.classList.remove("hidden");
  el.sourceMeta.textContent = `${active.fileName} · ${active.sourceWidth}×${active.sourceHeight}`;
  setHoverCue(el.sourceMeta, formatSourceHoverCue(active.fileName, active.sourceWidth, active.sourceHeight));

  const batchBusy = Boolean(state.batch && (state.batch.queued + state.batch.running) > 0);
  const hydrateKey = `${active.id}:${batchBusy ? "batch_busy" : active.status}:${active.result ? active.result.elapsedMs : 0}:${active.outputPreviewUrl || ""}`;
  const stateChanged = state._hydratedJobKey !== hydrateKey;

  if (batchBusy) {
    // Keep glowing dot-matrix animation centered over every active rotating portal image for the whole batch.
    state.hasResult = false;
    state.lastResp = null;
    const pct = Math.round(state.batch.overallPct || active.progress || 0);
    setDotVeils(true);
    setThinkingIndicators(true);
    if (stateChanged) {
      el.imgBefore.src = active.sourcePreviewUrl || "";
      el.imgAfter.removeAttribute("src");
      el.compareAfter.classList.add("hidden");
      el.compareLine.classList.add("hidden");
      clearCompareGestures();
      el.resultBlock.classList.add("hidden");
      el.studioResultActions.classList.add("hidden");
      if (el.studioEngineLine) el.studioEngineLine.classList.add("hidden");
      clearResultHoverCues();
      syncCompareZoom();
      el.compareProgress.classList.add("hidden");
      el.studioCompareProgress.classList.add("hidden");
      el.studioCompareStatus.classList.add("hidden");
      renderStudioSingle();
    }
    const curStep = Math.min((state.batch.done || 0) + 1, state.batch.total || 1);
    const cue = `${stageLabelForPct(pct)} · ${curStep}/${state.batch.total}`;
    setProgress(pct, cue);
    setFeedback("hint", `Processing ${curStep}/${state.batch.total} · ${pct}%`);
  } else if (active.status === "done" && active.result) {
    setDotVeils(false);
    setThinkingIndicators(false);
    const r = active.result;
    state.hasResult = true;
    state.lastResp = {
      result: r,
      beforePreviewUrl: active.beforePreviewUrl || active.sourcePreviewUrl,
      outputPreviewUrl: active.outputPreviewUrl,
      clipboardCopied: false,
    };

    if (stateChanged) {
      el.compareProgress.classList.add("hidden");
      el.studioCompareProgress.classList.add("hidden");
      el.studioCompareStatus.classList.add("hidden");

      el.imgBefore.src = state.lastResp.beforePreviewUrl;
      el.compareAfter.classList.remove("hidden");
      el.imgAfter.src = active.outputPreviewUrl;
      el.compareLine.classList.remove("hidden");

      const isSmallOut = r.outputWidth < 180 || r.outputHeight < 180;
      state.compareZoom = isSmallOut ? "actual" : "fit";
      syncCompareZoom();
      clearCompareGestures();
      applySplit(0);

      renderChecksInto(el.checksLine, r.checks || [], true);
      renderChecksInto(el.studioChecksLine, r.checks || [], true);
      const engineText = formatEngineLine(r);
      const engineCue = formatEngineHoverCue(r);
      el.engineLine.textContent = engineText;
      setHoverCue(el.engineLine, engineCue);
      if (el.studioEngineLine) {
        el.studioEngineLine.textContent = engineText;
        el.studioEngineLine.classList.remove("hidden");
        setHoverCue(el.studioEngineLine, engineCue);
      }
      el.resultBlock.classList.remove("hidden");
      el.studioResultActions.classList.remove("hidden");
      clearCopyResetTimer();
      setCopyButtonsState(false);

      const tinyNote = isSmallOut ? " · 1:1 preview" : "";
      setFeedback("ok", `${r.outputWidth}×${r.outputHeight} · ${formatBytes(r.outputBytes)} · ${r.outputFormat.toUpperCase()}${tinyNote}`);
      const batchOutCue = formatOutputHoverCue(state.lastResp);
      setHoverCue(el.liveLine, batchOutCue);
      setHoverCue(el.studioFeedback, batchOutCue);
      if (state.studioMode && state.studioTool === "single") {
        setSingleStage("compare");
      }
      renderStudioSingle();
    }
  } else if (active.status === "error") {
    setDotVeils(false);
    setThinkingIndicators(false);
    state.hasResult = false;
    state.lastResp = null;
    if (stateChanged) {
      el.imgBefore.src = active.sourcePreviewUrl || "";
      el.compareAfter.classList.add("hidden");
      el.compareLine.classList.add("hidden");
      clearCompareGestures();
      el.compareProgress.classList.add("hidden");
      el.studioCompareProgress.classList.add("hidden");
      el.studioCompareStatus.classList.add("hidden");
      el.resultBlock.classList.add("hidden");
      el.studioResultActions.classList.add("hidden");
      if (el.studioEngineLine) el.studioEngineLine.classList.add("hidden");
      clearResultHoverCues();
      syncCompareZoom();
      setFeedback("err", active.error || "Processing failed");
      renderStudioSingle();
    }
  } else {
    state.hasResult = false;
    state.lastResp = null;
    setDotVeils(false);
    setThinkingIndicators(false);
  }

  state._hydratedJobKey = hydrateKey;
  if (isSwitch && prevSnap) {
    triggerPortalTransition(switchDir, prevSnap);
  }
  syncCardDimensions();
}

function applyBatchSnapshot(snap) {
  if (!snap) return;
  const prevTotal = (state.batch && state.batch.total) || 0;
  const prevActive = activeBatchJob();
  const prevActiveStatus = prevActive ? prevActive.status : "";
  const prevActiveId = prevActive ? prevActive.id : "";

  if (state._pendingSelectId) {
    if (snap.activeId === state._pendingSelectId) {
      state._pendingSelectId = "";
    } else if ((snap.jobs || []).some((j) => j.id === state._pendingSelectId)) {
      snap = { ...snap, activeId: state._pendingSelectId };
    } else {
      state._pendingSelectId = "";
    }
  }

  const busy = (snap.queued + snap.running) > 0;
  const justFinished = state.wasBatchBusy && !busy && snap.total > 0 && snap.done > 0;
  state.wasBatchBusy = busy;
  state.batch = snap;

  if (snap.total === 0) {
    stopAutoOrbitTimers();
    state.batchManualLock = false;
    state.hoveringWing = false;
    if (prevTotal > 0) {
      resetSingleToInitial(true);
    }
    renderFerrisOrbit();
    syncPeekVisuals();
    return;
  }

  const nextActive = activeBatchJob();
  if (
    busy &&
    prevActiveId &&
    nextActive &&
    nextActive.id === prevActiveId &&
    (prevActiveStatus === "running" || prevActiveStatus === "queued") &&
    (nextActive.status === "done" || nextActive.status === "error") &&
    shouldAutoOrbitNow()
  ) {
    if (state.autoAdvanceOnDoneTimer) clearTimeout(state.autoAdvanceOnDoneTimer);
    state.autoAdvanceOnDoneTimer = setTimeout(() => {
      state.autoAdvanceOnDoneTimer = null;
      if (!shouldAutoOrbitNow()) return;
      const curJobs = (state.batch && state.batch.jobs) || [];
      if (curJobs.length <= 1) return;
      const nxt = curJobs.find((j) => j.id !== nextActive.id && (j.status === "running" || j.status === "queued"));
      if (nxt) {
        switchActiveBatchJob(nxt.id, 1, true);
      } else {
        rotateFerris(1, 0, true);
      }
      if (state.autoOrbitTimer) {
        clearInterval(state.autoOrbitTimer);
        state.autoOrbitTimer = null;
      }
      syncAutoOrbitLoop();
    }, 450);
  }

  if (justFinished && !state.expanded) {
    clearAttention();
    clearDoneBulge();
    el.peekDoneBadge.classList.remove("warn");
    el.peekDoneTitle.textContent = `Batch complete · ${snap.done}/${snap.total}`;
    el.peekDoneSub.textContent = "Hover to inspect or save all";
    state.bulging = true;
    state.bulgeTimer = setTimeout(() => {
      state.bulgeTimer = null;
      state.bulging = false;
      syncPeekVisuals();
    }, 2600);
    soundCue("done");
  } else if (justFinished && state.expanded) {
    soundCue("done");
  }

  hydrateActiveBatchJob();
  syncPeekVisuals();
  syncAutoOrbitLoop();
}

function renderFerrisOrbit() {
  if (!el.ferrisOrbitLayer) return;
  const swap = state._lastOrbitSwap || null;
  state._lastOrbitSwap = null;

  const jobs = (state.batch && state.batch.jobs) || [];
  const showLayer = jobs.length > 1 && state.studioTool !== "stitch" && state.studioTool !== "settings";

  el.ferrisOrbitLayer.classList.toggle("hidden", !showLayer);
  el.ferrisOrbitLayer.classList.toggle("is-collapsed", !state.expanded || !showLayer);
  if (!state.expanded) state.hoveringWing = false;
  syncArcZone(currentCardWidth());

  if (!showLayer) {
    for (const [, node] of orbitCardEls) {
      node.remove();
    }
    orbitCardEls.clear();
    return;
  }

  let activeIdx = jobs.findIndex((j) => j.id === state.batch.activeId);
  if (activeIdx < 0) activeIdx = 0;

  const n = jobs.length;
  const maxSide = orbitMaxSide();
  const cardW = currentCardWidth();
  const baseY = orbitBaseY();
  const wallX = orbitWallX(cardW);
  const visibleMap = new Map();

  jobs.forEach((job, idx) => {
    if (idx === activeIdx) return;
    let d = idx - activeIdx;
    if (n > 2) {
      if (d > n / 2) d -= n;
      if (d < -n / 2) d += n;
    } else if (swap && swap.outgoingId === job.id) {
      d = -swap.enterSide;
    } else if (d === -1) {
      d = 1;
    }
    if (Math.abs(d) > maxSide) return;
    visibleMap.set(job.id, { job, d });
  });

  // Cards rotating into center dive cleanly behind the notch wall edge they came from.
  for (const [id, node] of orbitCardEls.entries()) {
    if (!visibleMap.has(id)) {
      const prevD = parseFloat(node.dataset.d || "1");
      const inSign = id === state.batch.activeId && swap ? swap.enterSide : (prevD < 0 ? -1 : 1);
      node.style.setProperty("--orbit-x", `${inSign * wallX}px`);
      node.style.setProperty("--orbit-y", `${baseY - 6}px`);
      node.style.setProperty("--orbit-deg", `${inSign * 1.5}deg`);
      node.style.setProperty("--orbit-scale", "0.92");
      node.style.setProperty("--orbit-opacity", "0");
      orbitCardEls.delete(id);
      setTimeout(() => node.remove(), 380);
    }
  }

  for (const [id, { job, d }] of visibleMap.entries()) {
    const sign = d < 0 ? -1 : 1;
    let card = orbitCardEls.get(id);
    if (!card) {
      card = document.createElement("div");
      card.className = "orbit-card";
      card.dataset.jobId = id;
      card.innerHTML = `
        <button type="button" class="orbit-card-del" title="Remove from batch">×</button>
        <div class="orbit-thumb-wrap">
          <img alt="" draggable="false" />
          <div class="orbit-progress-bar"><div class="orbit-progress-fill"></div></div>
        </div>
        <div class="orbit-card-foot">
          <span class="orbit-status-dot"></span>
          <span class="orbit-card-name"></span>
          <span class="orbit-card-pct"></span>
        </div>
        <span class="orbit-bring-pill">Bring to front</span>
      `;
      card.addEventListener("mouseenter", () => {
        state.hoveringWing = true;
      });
      card.addEventListener("mouseleave", () => {
        state.hoveringWing = false;
      });
      card.addEventListener("click", (e) => {
        if (state.processing || (state.batch && (state.batch.queued + state.batch.running) > 0)) return;
        if (e.target.closest(".orbit-card-del")) {
          e.stopPropagation();
          window.bbpRemoveBatchJob(job.id).then(applyBatchSnapshot).catch(() => {});
          return;
        }
        const curD = parseFloat(card.dataset.d || "1");
        selectFerrisJob(job.id, curD);
      });
      // Outgoing center cards emerge right from inside the opposite notch wall; distant wings spawn tucked out slightly.
      const startX = swap && swap.outgoingId === id ? sign * wallX : sign * (wallX + 26);
      const startY = swap && swap.outgoingId === id ? baseY - 6 : baseY + 8;
      card.style.setProperty("--orbit-x", `${startX}px`);
      card.style.setProperty("--orbit-y", `${startY}px`);
      card.style.setProperty("--orbit-deg", "0deg");
      card.style.setProperty("--orbit-scale", "0.92");
      card.style.setProperty("--orbit-opacity", "0");
      el.ferrisOrbitLayer.appendChild(card);
      orbitCardEls.set(id, card);
      card.getBoundingClientRect();
    }

    card.dataset.d = String(d);
    const absD = Math.abs(d);
    const tx = sign * orbitXOffset(cardW, absD);
    const ty = baseY + (absD === 1 ? 0 : 18);
    const deg = sign * (absD === 1 ? 4.5 : 9.5);
    const sc = absD === 1 ? 1 : 0.88;
    const op = absD === 1 ? 0.96 : 0.68;

    card.style.setProperty("--orbit-x", `${tx}px`);
    card.style.setProperty("--orbit-y", `${ty}px`);
    card.style.setProperty("--orbit-deg", `${deg}deg`);
    card.style.setProperty("--orbit-scale", `${sc}`);
    card.style.setProperty("--orbit-opacity", `${op}`);
    card.style.zIndex = String(10 - absD);

    card.classList.toggle("is-queued", job.status === "queued");
    card.classList.toggle("is-running", job.status === "running");
    card.classList.toggle("is-done", job.status === "done");
    card.classList.toggle("is-error", job.status === "error");

    const thumbURL = job.outputPreviewUrl || job.sourcePreviewUrl || "";
    const imgEl = card.querySelector("img");
    if (thumbURL && imgEl.dataset.src !== thumbURL) {
      imgEl.dataset.src = thumbURL;
      imgEl.src = thumbURL;
    }

    const progBar = card.querySelector(".orbit-progress-bar");
    const progFill = card.querySelector(".orbit-progress-fill");
    const showProg = job.status === "running" || job.status === "queued";
    progBar.classList.toggle("hidden", !showProg);
    progFill.style.width = `${Math.round(job.progress || 0)}%`;

    card.querySelector(".orbit-card-name").textContent = job.fileName;
    card.querySelector(".orbit-card-name").title = job.fileName;
    card.querySelector(".orbit-card-pct").textContent = job.status === "running"
      ? `${Math.round(job.progress)}%`
      : job.status === "done"
        ? "Done"
        : job.status === "error"
          ? "Err"
          : "Queue";
  }
}

function connectBatchEvents() {
  if (typeof EventSource === "undefined") return;
  const es = new EventSource("/events/batch");
  es.onmessage = (ev) => {
    try {
      const snap = JSON.parse(ev.data);
      applyBatchSnapshot(snap);
    } catch (_) {}
  };
}

window.addEventListener("resize", () => {
  if (state.batch && state.batch.total > 1) {
    renderFerrisOrbit();
  }
});

window.addEventListener("DOMContentLoaded", init);
