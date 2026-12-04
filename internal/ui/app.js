const state = {
  presets: [],
  models: [],
  hasImage: false,
  hasResult: false,
  pinned: false,
  upscaleMode: "auto",
  fitMode: "cover",
  processing: false,
  splitPct: 50,
};

const el = {
  dragBar: document.getElementById("dragBar"),
  headerActions: document.getElementById("headerActions"),
  statusDot: document.getElementById("statusDot"),
  headerStatus: document.getElementById("headerStatus"),
  btnPin: document.getElementById("btnPin"),
  btnMin: document.getElementById("btnMin"),
  btnClose: document.getElementById("btnClose"),
  dropZone: document.getElementById("dropZone"),
  dropEmpty: document.getElementById("dropEmpty"),
  btnPick: document.getElementById("btnPick"),
  btnPaste: document.getElementById("btnPaste"),
  previewStage: document.getElementById("previewStage"),
  compareWrap: document.getElementById("compareWrap"),
  imgBefore: document.getElementById("imgBefore"),
  compareAfter: document.getElementById("compareAfter"),
  imgAfter: document.getElementById("imgAfter"),
  compareLine: document.getElementById("compareLine"),
  badgeBefore: document.getElementById("badgeBefore"),
  badgeAfter: document.getElementById("badgeAfter"),
  sourceMeta: document.getElementById("sourceMeta"),
  btnReplace: document.getElementById("btnReplace"),
  btnPasteSwap: document.getElementById("btnPasteSwap"),
  ruleInputWrap: document.getElementById("ruleInputWrap"),
  ruleInput: document.getElementById("ruleInput"),
  btnRun: document.getElementById("btnRun"),
  ruleSummary: document.getElementById("ruleSummary"),
  btnToggleOptions: document.getElementById("btnToggleOptions"),
  presetRow: document.getElementById("presetRow"),
  optionsPanel: document.getElementById("optionsPanel"),
  modelSelect: document.getElementById("modelSelect"),
  resultPanel: document.getElementById("resultPanel"),
  checksRow: document.getElementById("checksRow"),
  resultSub: document.getElementById("resultSub"),
  btnCopy: document.getElementById("btnCopy"),
  btnSave: document.getElementById("btnSave"),
  btnReveal: document.getElementById("btnReveal"),
  footerNote: document.getElementById("footerNote"),
};

function setStatus(mode, text) {
  el.statusDot.className = "status-dot " + mode;
  el.headerStatus.textContent = text;
}

function formatBytes(bytes) {
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  return (bytes / 1024).toFixed(1) + " KB";
}

function renderPresets() {
  el.presetRow.innerHTML = "";
  const cur = el.ruleInput.value.trim().toLowerCase();
  for (const p of state.presets) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "preset-pill" + (cur === p.rule.toLowerCase() ? " active" : "");
    btn.textContent = p.label;
    btn.title = p.description;
    btn.addEventListener("click", () => {
      el.ruleInput.value = p.rule;
      validateRuleLive();
      renderPresets();
      if (state.hasImage) runProcess();
    });
    el.presetRow.appendChild(btn);
  }
}

async function validateRuleLive() {
  const val = el.ruleInput.value;
  const res = await window.bbpParseRule(val);
  if (res.ok) {
    el.ruleInputWrap.classList.remove("invalid");
    el.ruleSummary.classList.remove("err");
    el.ruleSummary.textContent = res.spec.summary;
  } else {
    el.ruleInputWrap.classList.add("invalid");
    el.ruleSummary.classList.add("err");
    el.ruleSummary.textContent = res.error;
  }
}

function showSource(info) {
  state.hasImage = true;
  state.hasResult = false;
  el.dropEmpty.classList.add("hidden");
  el.previewStage.classList.remove("hidden");
  el.resultPanel.classList.add("hidden");

  el.imgBefore.src = info.previewUrl;
  el.imgAfter.removeAttribute("src");
  el.compareAfter.classList.add("hidden");
  el.compareLine.classList.add("hidden");
  el.badgeBefore.classList.add("hidden");
  el.badgeAfter.classList.add("hidden");

  el.sourceMeta.textContent = `${info.fileName} (${info.width}x${info.height}, ${formatBytes(info.bytes)}, ${info.format.toUpperCase()})`;
  setStatus("ready", "Ready");
  syncWindowHeight();
}

function applySplitPosition(pct) {
  const clamped = Math.max(4, Math.min(96, pct));
  state.splitPct = clamped;
  el.compareAfter.style.clipPath = `inset(0 0 0 ${clamped}%)`;
  el.compareLine.style.left = `${clamped}%`;
}

function showResult(resp) {
  const r = resp.result;
  state.hasResult = true;

  el.compareAfter.classList.remove("hidden");
  el.imgAfter.src = resp.outputPreviewUrl;
  el.compareLine.classList.remove("hidden");
  el.badgeBefore.classList.remove("hidden");
  el.badgeAfter.classList.remove("hidden");
  applySplitPosition(50);

  el.checksRow.innerHTML = "";
  for (const c of r.checks) {
    const badge = document.createElement("span");
    badge.className = "check-badge" + (c.passed ? "" : " fail");
    badge.textContent = c.label;
    badge.title = c.detail;
    el.checksRow.appendChild(badge);
  }

  const engineNote = r.upscaled ? `Upscayl GPU (${r.upscaleNote})` : r.upscaleNote;
  el.resultSub.textContent = `${engineNote} | ${r.elapsedMs} ms`;
  el.resultPanel.classList.remove("hidden");

  if (resp.clipboardCopied) {
    el.btnCopy.textContent = "Copied to clipboard";
    el.footerNote.textContent = "Ready to paste (Ctrl+V) into any portal.";
    setStatus("ready", "Copied");
  } else {
    el.btnCopy.textContent = "Copy to clipboard";
    el.footerNote.textContent = resp.clipboardError || "Processed on disk.";
    setStatus("ready", "Done");
  }
  syncWindowHeight();
}

async function runProcess() {
  if (state.processing) return;
  if (!state.hasImage) {
    setStatus("error", "Drop image");
    el.footerNote.textContent = "Drop, pick, or paste an image first.";
    return;
  }

  state.processing = true;
  el.btnRun.disabled = true;
  el.btnRun.textContent = "Fixing...";
  setStatus("busy", "Upscayl GPU");
  el.footerNote.textContent = "Enhancing and fitting to exact rules...";

  try {
    const resp = await window.bbpProcess({
      ruleText: el.ruleInput.value,
      modelId: el.modelSelect.value,
      upscaleMode: state.upscaleMode,
      fitMode: state.fitMode,
      focusX: 0.5,
      focusY: 0.36,
    });
    showResult(resp);
  } catch (err) {
    setStatus("error", "Error");
    el.footerNote.textContent = String(err);
  } finally {
    state.processing = false;
    el.btnRun.disabled = false;
    el.btnRun.textContent = "Run";
  }
}

async function loadImageFile(file) {
  if (!file) return;
  const reader = new FileReader();
  reader.onload = async () => {
    try {
      setStatus("busy", "Loading");
      const info = await window.bbpSetSourceDataURL(file.name || "pasted.png", reader.result);
      showSource(info);
    } catch (err) {
      setStatus("error", "Invalid image");
      el.footerNote.textContent = String(err);
    }
  };
  reader.readAsDataURL(file);
}

async function handlePaste() {
  try {
    const info = await window.bbpPasteClipboard();
    showSource(info);
    return true;
  } catch (_) {
    return false;
  }
}

function syncWindowHeight() {
  let h = 445;
  if (state.hasImage) h += 38;
  if (!el.optionsPanel.classList.contains("hidden")) h += 108;
  if (state.hasResult) h += 116;
  window.bbpResize(410, Math.min(720, h));
}

function wireEvents() {
  el.dragBar.addEventListener("mousedown", (e) => {
    if (el.headerActions.contains(e.target)) return;
    window.bbpWindowDrag();
  });

  el.btnPin.addEventListener("click", () => {
    state.pinned = !state.pinned;
    el.btnPin.classList.toggle("active", state.pinned);
    window.bbpSetAlwaysOnTop(state.pinned);
  });
  el.btnMin.addEventListener("click", () => window.bbpWindowMinimize());
  el.btnClose.addEventListener("click", () => window.bbpWindowClose());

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
      setStatus("error", "No image");
      el.footerNote.textContent = "No image or copied image file found in clipboard.";
    }
  };
  el.btnPaste.addEventListener("click", pasteAction);
  el.btnPasteSwap.addEventListener("click", pasteAction);

  // Drag & Drop
  ["dragenter", "dragover"].forEach((ev) => {
    document.addEventListener(ev, (e) => {
      e.preventDefault();
      el.dropZone.classList.add("drag-over");
    });
  });
  ["dragleave", "drop"].forEach((ev) => {
    document.addEventListener(ev, (e) => {
      e.preventDefault();
      el.dropZone.classList.remove("drag-over");
    });
  });
  document.addEventListener("drop", (e) => {
    const file = e.dataTransfer?.files?.[0];
    if (file) loadImageFile(file);
  });

  // Ctrl+V paste anywhere (unless typing in ruleInput, wait: even then if clipboard has image!)
  document.addEventListener("paste", async (e) => {
    const items = e.clipboardData?.items || [];
    for (const item of items) {
      if (item.type && item.type.startsWith("image/")) {
        e.preventDefault();
        loadImageFile(item.getAsFile());
        return;
      }
    }
    if (document.activeElement !== el.ruleInput) {
      const ok = await handlePaste();
      if (ok) e.preventDefault();
    }
  });

  el.ruleInput.addEventListener("input", () => {
    validateRuleLive();
    renderPresets();
  });
  el.ruleInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      runProcess();
    }
  });
  el.btnRun.addEventListener("click", runProcess);

  el.btnToggleOptions.addEventListener("click", () => {
    el.optionsPanel.classList.toggle("hidden");
    syncWindowHeight();
  });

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

  // Split compare slider drag
  let draggingSplit = false;
  const updateSplitFromEvent = (clientX) => {
    const rect = el.compareWrap.getBoundingClientRect();
    const pct = ((clientX - rect.left) / rect.width) * 100;
    applySplitPosition(pct);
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
      el.btnCopy.textContent = "Copied to clipboard";
      setStatus("ready", "Copied");
    } catch (err) {
      el.footerNote.textContent = String(err);
    }
  });
  el.btnSave.addEventListener("click", async () => {
    try {
      const saved = await window.bbpSaveAs();
      el.footerNote.textContent = "Saved to " + saved;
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
  el.ruleInput.value = boot.defaultRule || "200x230 20-50kb jpg";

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
  syncWindowHeight();
}

window.addEventListener("DOMContentLoaded", init);
