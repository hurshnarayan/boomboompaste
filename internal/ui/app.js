const state = {
  presets: [],
  models: [],
  hasImage: false,
  hasResult: false,
  expanded: false,
  pinned: false,
  upscaleMode: "auto",
  fitMode: "cover",
  processing: false,
  splitPct: 50,
  ruleText: "200x230 20-50kb jpg",
};

const el = {
  notchCard: document.getElementById("notchCard"),
  dragBar: document.getElementById("dragBar"),
  topStatus: document.getElementById("topStatus"),
  btnPick: document.getElementById("btnPick"),
  btnPin: document.getElementById("btnPin"),
  btnOptions: document.getElementById("btnOptions"),
  btnClose: document.getElementById("btnClose"),

  idleView: document.getElementById("idleView"),
  idleRuleWrap: document.getElementById("idleRuleWrap"),
  ruleInputIdle: document.getElementById("ruleInputIdle"),
  btnRunIdle: document.getElementById("btnRunIdle"),

  activeView: document.getElementById("activeView"),
  compareWrap: document.getElementById("compareWrap"),
  imgBefore: document.getElementById("imgBefore"),
  compareAfter: document.getElementById("compareAfter"),
  compareProgress: document.getElementById("compareProgress"),
  compareProgressFill: document.getElementById("compareProgressFill"),
  imgAfter: document.getElementById("imgAfter"),
  compareLine: document.getElementById("compareLine"),
  tagBefore: document.getElementById("tagBefore"),
  tagAfter: document.getElementById("tagAfter"),
  sourceMeta: document.getElementById("sourceMeta"),
  btnReplace: document.getElementById("btnReplace"),
  btnPasteSwap: document.getElementById("btnPasteSwap"),
  activeRuleWrap: document.getElementById("activeRuleWrap"),
  ruleInputActive: document.getElementById("ruleInputActive"),
  btnRunActive: document.getElementById("btnRunActive"),
  liveLine: document.getElementById("liveLine"),

  resultBlock: document.getElementById("resultBlock"),
  checksLine: document.getElementById("checksLine"),
  engineLine: document.getElementById("engineLine"),
  btnCopy: document.getElementById("btnCopy"),
  btnCopyLabel: document.getElementById("btnCopyLabel"),
  btnSave: document.getElementById("btnSave"),
  btnReveal: document.getElementById("btnReveal"),

  presetsDrawer: document.getElementById("presetsDrawer"),
  presetRow: document.getElementById("presetRow"),
  optionsDrawer: document.getElementById("optionsDrawer"),
  modelSelect: document.getElementById("modelSelect"),

  btnPaste: document.getElementById("btnPaste"),
  footerStatus: document.getElementById("footerStatus"),
  btnPresets: document.getElementById("btnPresets"),
  presetsToggleText: document.getElementById("presetsToggleText"),
};

// Called by Go's Win32 NotchController when cursor enters/leaves the top notch.
window.__setNotchExpanded = function (open) {
  state.expanded = !!open;
  el.notchCard.classList.toggle("expanded", state.expanded);
};

function formatBytes(bytes) {
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  return (bytes / 1024).toFixed(1) + " KB";
}

function syncRuleInputs(val) {
  state.ruleText = val;
  if (el.ruleInputIdle.value !== val) el.ruleInputIdle.value = val;
  if (el.ruleInputActive.value !== val) el.ruleInputActive.value = val;
}

async function validateRuleLive() {
  const res = await window.bbpParseRule(state.ruleText);
  if (res.ok) {
    el.idleRuleWrap.classList.remove("invalid");
    el.activeRuleWrap.classList.remove("invalid");
    el.footerStatus.classList.remove("err");
    el.liveLine.classList.remove("err");
    el.footerStatus.textContent = res.spec.summary;
    el.liveLine.textContent = res.spec.summary;
  } else {
    el.idleRuleWrap.classList.add("invalid");
    el.activeRuleWrap.classList.add("invalid");
    el.footerStatus.classList.add("err");
    el.liveLine.classList.add("err");
    el.footerStatus.textContent = res.error;
    el.liveLine.textContent = res.error;
  }
}

function renderPresets() {
  el.presetRow.innerHTML = "";
  const cur = state.ruleText.trim().toLowerCase();
  for (const p of state.presets) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "preset-chip" + (cur === p.rule.toLowerCase() ? " active" : "");
    btn.textContent = p.label;
    btn.title = p.description;
    btn.addEventListener("click", () => {
      syncRuleInputs(p.rule);
      validateRuleLive();
      renderPresets();
      if (state.hasImage) runProcess();
    });
    el.presetRow.appendChild(btn);
  }
}

function syncCardDimensions() {
  const w = 480;
  let h = state.hasImage ? 248 : 154;
  if (!el.presetsDrawer.classList.contains("hidden")) h += 34;
  if (!el.optionsDrawer.classList.contains("hidden")) h += 40;
  document.documentElement.style.setProperty("--card-w", w + "px");
  document.documentElement.style.setProperty("--card-h", h + "px");
  window.bbpResize(w, h);
}

function updateInteractionLock() {
  const activeTag = document.activeElement?.tagName;
  const typing = activeTag === "INPUT" || activeTag === "SELECT";
  const drawerOpen =
    !el.presetsDrawer.classList.contains("hidden") ||
    !el.optionsDrawer.classList.contains("hidden");
  window.bbpSetInteractionLock(Boolean(typing || state.processing || drawerOpen));
}

function showSource(info) {
  state.hasImage = true;
  state.hasResult = false;
  el.idleView.classList.add("hidden");
  el.activeView.classList.remove("hidden");
  el.resultBlock.classList.add("hidden");

  el.imgBefore.src = info.previewUrl;
  el.imgAfter.removeAttribute("src");
  el.compareAfter.classList.add("hidden");
  el.compareLine.classList.add("hidden");
  el.tagBefore.classList.add("hidden");
  el.tagAfter.classList.add("hidden");

  el.sourceMeta.textContent = `${info.fileName} (${info.width}x${info.height}, ${formatBytes(info.bytes)})`;
  el.footerStatus.textContent = "Ready";
  el.topStatus.textContent = "Local GPU";
  syncCardDimensions();
  window.bbpSetExpanded(true);
}

function applySplit(pct) {
  const clamped = Math.max(4, Math.min(96, pct));
  state.splitPct = clamped;
  el.compareAfter.style.clipPath = `inset(0 0 0 ${clamped}%)`;
  el.compareLine.style.left = `${clamped}%`;
}

function showResult(resp) {
  const r = resp.result;
  state.hasResult = true;

  // Compare the same crop at the same size: plain resize vs Upscayl-enhanced.
  if (resp.beforePreviewUrl) el.imgBefore.src = resp.beforePreviewUrl;
  el.compareAfter.classList.remove("hidden");
  el.imgAfter.src = resp.outputPreviewUrl;
  el.compareLine.classList.remove("hidden");
  el.tagBefore.classList.remove("hidden");
  el.tagAfter.classList.remove("hidden");
  applySplit(50);

  el.checksLine.innerHTML = "";
  for (const c of r.checks) {
    const span = document.createElement("span");
    span.className = "check-item " + (c.passed ? "pass" : "fail");
    span.textContent = c.label;
    span.title = c.detail;
    el.checksLine.appendChild(span);
  }

  const modeNote = r.upscaled ? `Upscayl GPU (${r.upscaleNote})` : r.upscaleNote;
  el.engineLine.textContent = `${modeNote} / ${r.elapsedMs} ms`;
  el.resultBlock.classList.remove("hidden");

  if (resp.clipboardCopied) {
    el.btnCopyLabel.textContent = "Copied";
    el.footerStatus.textContent = "Copied to clipboard. Press Ctrl+V anywhere.";
  } else {
    el.btnCopyLabel.textContent = "Copy";
    el.footerStatus.textContent = resp.clipboardError || "Done";
  }
  el.topStatus.textContent = "Local GPU";
  syncCardDimensions();
}

async function runProcess() {
  if (state.processing) return;
  if (!state.hasImage) {
    el.footerStatus.textContent = "Drop or paste an image first.";
    return;
  }

  state.processing = true;
  updateInteractionLock();
  el.btnRunIdle.disabled = true;
  el.btnRunActive.disabled = true;
  el.btnRunActive.textContent = "Fixing...";
  el.topStatus.textContent = "Running Upscayl GPU...";
  el.footerStatus.textContent = "Processing locally...";

  setProgress(0);
  el.compareProgress.classList.remove("hidden");
  try {
    // Runs in the background so the card keeps animating; progress arrives via
    // window.__bbpProgress and the result via __bbpProcessDone/Failed.
    const resp = await new Promise((resolve, reject) => {
      window.__bbpProcessDone = resolve;
      window.__bbpProcessFailed = (msg) => reject(new Error(msg));
      window
        .bbpStartProcess({
          ruleText: state.ruleText,
          modelId: el.modelSelect.value,
          upscaleMode: state.upscaleMode,
          fitMode: state.fitMode,
          focusX: 0.5,
          focusY: 0.36,
        })
        .catch(reject);
    });
    setProgress(100);
    showResult(resp);
  } catch (err) {
    el.topStatus.textContent = "Local GPU";
    el.footerStatus.textContent = err && err.message ? err.message : String(err);
  } finally {
    window.__bbpProcessDone = null;
    window.__bbpProcessFailed = null;
    el.compareProgress.classList.add("hidden");
    state.processing = false;
    el.btnRunIdle.disabled = false;
    el.btnRunActive.disabled = false;
    el.btnRunActive.textContent = "Fix";
    updateInteractionLock();
  }
}

async function loadImageFile(file) {
  if (!file) return;
  const reader = new FileReader();
  reader.onload = async () => {
    try {
      el.footerStatus.textContent = "Loading...";
      const info = await window.bbpSetSourceDataURL(file.name || "pasted.png", reader.result);
      showSource(info);
    } catch (err) {
      el.footerStatus.textContent = String(err);
    }
  };
  reader.readAsDataURL(file);
}

function setProgress(pct) {
  el.compareProgressFill.style.width = pct + "%";
}

window.__bbpProgress = (pct) => {
  if (!state.processing) return;
  setProgress(pct);
  el.btnRunActive.textContent = pct + "%";
  el.topStatus.textContent = `Upscayl GPU ${pct}%`;
  el.footerStatus.textContent = pct < 100 ? "Upscayl is rebuilding detail..." : "Resizing and compressing...";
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

function wireEvents() {
  el.dragBar.addEventListener("mousedown", (e) => {
    if (e.target.closest("button")) return;
    window.bbpWindowDrag();
  });

  el.btnPin.addEventListener("click", () => {
    state.pinned = !state.pinned;
    el.btnPin.classList.toggle("active", state.pinned);
    window.bbpSetAlwaysOnTop(state.pinned);
  });
  el.btnClose.addEventListener("click", () => window.bbpWindowClose());

  el.btnOptions.addEventListener("click", () => {
    el.optionsDrawer.classList.toggle("hidden");
    el.btnOptions.classList.toggle("active", !el.optionsDrawer.classList.contains("hidden"));
    syncCardDimensions();
    updateInteractionLock();
  });

  el.btnPresets.addEventListener("click", () => {
    const hidden = el.presetsDrawer.classList.toggle("hidden");
    el.presetsToggleText.textContent = hidden ? "Presets +" : "Presets -";
    syncCardDimensions();
    updateInteractionLock();
  });

  const openPicker = async () => {
    try {
      const info = await window.bbpPickFile();
      showSource(info);
    } catch (_) {}
  };
  el.btnPick.addEventListener("click", openPicker);
  el.btnReplace.addEventListener("click", openPicker);

  const pasteAction = async () => {
    const ok = await handlePaste();
    if (!ok) {
      el.footerStatus.textContent = "No image found in clipboard.";
    }
  };
  // Ctrl+V while hovering the card when another app has focus (native hotkey).
  window.__bbpHotkeyPaste = pasteAction;
  el.btnPaste.addEventListener("click", pasteAction);
  el.btnPasteSwap.addEventListener("click", pasteAction);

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
  document.addEventListener("drop", (e) => {
    const file = e.dataTransfer?.files?.[0];
    if (file) loadImageFile(file);
  });

  document.addEventListener("paste", async (e) => {
    const items = e.clipboardData?.items || [];
    for (const item of items) {
      if (item.type && item.type.startsWith("image/")) {
        e.preventDefault();
        loadImageFile(item.getAsFile());
        return;
      }
    }
    // Copied files (e.g. from Explorer) carry no image item; read them natively.
    // In the rule box, let text pastes through untouched.
    const hasText = Array.from(items).some((it) => it.type === "text/plain");
    if (!e.target.closest("input") || !hasText) {
      const ok = await handlePaste();
      if (ok) e.preventDefault();
    }
  });

  [el.ruleInputIdle, el.ruleInputActive].forEach((inp) => {
    inp.addEventListener("focus", updateInteractionLock);
    inp.addEventListener("blur", updateInteractionLock);
    inp.addEventListener("input", () => {
      syncRuleInputs(inp.value);
      validateRuleLive();
      renderPresets();
    });
    inp.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        inp.blur();
        runProcess();
      }
    });
  });

  el.modelSelect.addEventListener("focus", updateInteractionLock);
  el.modelSelect.addEventListener("blur", updateInteractionLock);

  el.btnRunIdle.addEventListener("click", runProcess);
  el.btnRunActive.addEventListener("click", runProcess);

  document.querySelectorAll(".seg-group").forEach((grp) => {
    const key = grp.dataset.group;
    grp.querySelectorAll(".seg-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        grp.querySelectorAll(".seg-btn").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        state[key] = btn.dataset.val;
      });
    });
  });

  let draggingSplit = false;
  const updateSplitFromEvent = (clientX) => {
    const rect = el.compareWrap.getBoundingClientRect();
    const pct = ((clientX - rect.left) / rect.width) * 100;
    applySplit(pct);
  };
  el.compareWrap.addEventListener("mousedown", (e) => {
    if (!state.hasResult) return;
    draggingSplit = true;
    updateSplitFromEvent(e.clientX);
  });
  window.addEventListener("mousemove", (e) => {
    if (draggingSplit) updateSplitFromEvent(e.clientX);
  });
  window.addEventListener("mouseup", () => {
    draggingSplit = false;
  });

  el.btnCopy.addEventListener("click", async () => {
    try {
      await window.bbpCopyAgain();
      el.btnCopyLabel.textContent = "Copied";
      el.footerStatus.textContent = "Copied to clipboard.";
    } catch (err) {
      el.footerStatus.textContent = String(err);
    }
  });
  el.btnSave.addEventListener("click", async () => {
    try {
      const saved = await window.bbpSaveAs();
      el.footerStatus.textContent = "Saved to " + saved;
    } catch (_) {}
  });
  el.btnReveal.addEventListener("click", async () => {
    try {
      await window.bbpRevealOutput();
    } catch (_) {}
  });
}

async function init() {
  const boot = await window.bbpBootstrap();
  state.presets = boot.presets || [];
  state.models = boot.models || [];
  syncRuleInputs(boot.defaultRule || "200x230 20-50kb jpg");

  el.modelSelect.innerHTML = "";
  for (const m of state.models) {
    const opt = document.createElement("option");
    opt.value = m.id;
    opt.textContent = m.label;
    el.modelSelect.appendChild(opt);
  }
  if (state.models.length === 0) {
    const opt = document.createElement("option");
    opt.value = "upscayl-lite-4x";
    opt.textContent = "Upscayl Lite 4x";
    el.modelSelect.appendChild(opt);
  }

  renderPresets();
  await validateRuleLive();
  wireEvents();
  syncCardDimensions();
}

window.addEventListener("DOMContentLoaded", init);
