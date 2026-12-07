/**
 * DotMatrixSwirlOverlay
 * Translucent, edge-to-edge animated dot-matrix canvas matching BoomBoomPaste's
 * smoked obsidian & icy periwinkle (#9EC1FF / #E4ECFF) palette.
 */
(function (global) {
  "use strict";

  class DotMatrixSwirlOverlay {
    constructor(container, opts = {}) {
      if (!container) {
        throw new Error("DotMatrixSwirlOverlay requires a container element");
      }
      this.container = container;
      this.spacing = opts.spacing || 12;
      this.minRadius = opts.minRadius || 0.48;
      this.maxRadius = opts.maxRadius || 1.75;
      this.baseAlpha = opts.baseAlpha || 0.88;
      this.boostAlpha = opts.boostAlpha || 1.0;

      this.canvas = document.createElement("canvas");
      this.canvas.className = "dot-matrix-canvas";
      this.canvas.setAttribute("aria-hidden", "true");
      if (container.firstChild) {
        container.insertBefore(this.canvas, container.firstChild);
      } else {
        container.appendChild(this.canvas);
      }
      this.ctx = this.canvas.getContext("2d", { alpha: true });

      this.running = false;
      this.boosted = false;
      this.rafId = 0;
      this.startTime = 0;
      this.phaseOffset = Math.random() * 6.28;
      this.width = 0;
      this.height = 0;
      this.dpr = 1;

      this._onFrame = this._frame.bind(this);
      if (typeof ResizeObserver !== "undefined") {
        this._ro = new ResizeObserver(() => this.resize());
        this._ro.observe(this.container);
      }
      this.resize();
    }

    resize() {
      const rect = this.container.getBoundingClientRect();
      const w = Math.max(1, Math.round(rect.width || this.container.clientWidth || 184));
      const h = Math.max(1, Math.round(rect.height || this.container.clientHeight || 156));
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      if (w === this.width && h === this.height && dpr === this.dpr) return;
      this.width = w;
      this.height = h;
      this.dpr = dpr;
      this.canvas.width = Math.round(w * dpr);
      this.canvas.height = Math.round(h * dpr);
    }

    start() {
      this.resize();
      if (this.running) return;
      this.running = true;
      if (!this.startTime) this.startTime = performance.now();
      this.rafId = window.requestAnimationFrame(this._onFrame);
    }

    stop() {
      this.running = false;
      if (this.rafId) {
        window.cancelAnimationFrame(this.rafId);
        this.rafId = 0;
      }
      if (this.ctx && this.width > 0 && this.height > 0) {
        this.ctx.setTransform(1, 0, 0, 1, 0, 0);
        this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
      }
    }

    setBoost(active) {
      this.boosted = Boolean(active);
    }

    destroy() {
      this.stop();
      if (this._ro) {
        this._ro.disconnect();
        this._ro = null;
      }
      if (this.canvas.parentNode === this.container) {
        this.container.removeChild(this.canvas);
      }
    }

    _frame(now) {
      if (!this.running) return;
      if (this.width <= 1 || this.height <= 1) {
        this.resize();
      }
      const w = this.width;
      const h = this.height;
      const ctx = this.ctx;
      if (!ctx || w <= 1 || h <= 1) {
        this.rafId = window.requestAnimationFrame(this._onFrame);
        return;
      }

      const speed = this.boosted ? 1.24 : 0.80;
      const t = ((now - this.startTime) * 0.001) * speed + this.phaseOffset;

      ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);
      ctx.clearRect(0, 0, w, h);

      const step = w > 280 ? Math.max(11, this.spacing) : Math.max(9, this.spacing);
      const maxR = (w > 280 ? this.maxRadius : Math.min(this.maxRadius, 1.55)) * (this.boosted ? 1.12 : 1.0);
      const minR = this.minRadius;

      // Full edge-to-edge grid with minimal inset so animation blends flush into the container.
      const insetPad = 4;
      const gridW = Math.max(24, w - insetPad * 2);
      const gridH = Math.max(24, h - insetPad * 2);
      const startX = insetPad + (gridW % step) * 0.5 + step * 0.5;
      const startY = insetPad + (gridH % step) * 0.5 + step * 0.5;
      const opacityMul = this.boosted ? this.boostAlpha : this.baseAlpha;

      const blobs = [
        {
          x: 0.5 + 0.32 * Math.cos(t * 1.02) + 0.05 * Math.sin(t * 2.0),
          y: 0.5 + 0.30 * Math.sin(t * 1.22),
          sigSq: 0.095,
          weight: 0.96,
        },
        {
          x: 0.5 + 0.33 * Math.cos(-t * 0.84 + 2.1),
          y: 0.5 + 0.29 * Math.sin(-t * 1.10 + 0.8) + 0.04 * Math.cos(t * 1.8),
          sigSq: 0.088,
          weight: 0.90,
        },
        {
          x: 0.5 + 0.22 * Math.sin(t * 1.44 + 1.1),
          y: 0.5 + 0.24 * Math.cos(-t * 1.16 + 2.5),
          sigSq: 0.072,
          weight: 0.84,
        },
      ];

      for (let gx = startX; gx < w - insetPad; gx += step) {
        const nx = (gx - insetPad) / gridW;
        const dxCenter = nx - 0.5;
        const edgeX = Math.max(0, Math.min(1, (0.5 - Math.abs(dxCenter)) / 0.08));

        for (let gy = startY; gy < h - insetPad; gy += step) {
          const ny = (gy - insetPad) / gridH;
          const dyCenter = ny - 0.5;
          const edgeY = Math.max(0, Math.min(1, (0.5 - Math.abs(dyCenter)) / 0.08));
          const edgeFade = Math.min(1, Math.min(edgeX, edgeY));
          if (edgeFade <= 0.02) continue;

          const rad = Math.hypot(dxCenter, dyCenter);
          const ang = Math.atan2(dyCenter, dxCenter);
          const swirl = 0.5 + 0.5 * Math.sin(ang * 2.0 + rad * 6.5 - t * 1.9);

          let field = 0;
          for (let i = 0; i < blobs.length; i++) {
            const b = blobs[i];
            const dx = nx - b.x;
            const dy = ny - b.y;
            const d2 = dx * dx + dy * dy;
            field += b.weight * Math.exp(-d2 / b.sigSq);
          }

          field = field * (0.78 + 0.28 * swirl) + 0.05 * swirl;
          const intensity = Math.min(1, Math.pow(Math.max(0, field * 0.68), 1.40)) * (0.28 + 0.72 * edgeFade);

          const wx = gx + Math.sin(t * 2.0 + gy * 0.04 + nx * 2.6) * (0.45 * intensity);
          const wy = gy + Math.cos(t * 1.8 + gx * 0.04 + ny * 2.6) * (0.45 * intensity);
          const r = minR + intensity * (maxR - minR);

          // App palette: soft frosted slate dots at troughs -> icy periwinkle (#9EC1FF) -> pearl (#E4ECFF)
          // with a gentle lavender-rose harmonic tint matching .thinking-dots & notch glow.
          const mist = 0.5 + 0.5 * Math.sin(ang + t * 1.3);
          const red = Math.round(145 + intensity * (75 + mist * 32));
          const green = Math.round(162 + intensity * (56 - mist * 18));
          const blue = Math.round(196 + intensity * 59);
          const alpha = Math.min(1, (0.075 + intensity * 0.78) * opacityMul * edgeFade);

          ctx.beginPath();
          ctx.arc(wx, wy, r, 0, Math.PI * 2);
          ctx.fillStyle = `rgba(${red}, ${green}, ${blue}, ${alpha})`;
          ctx.fill();
        }
      }

      this.rafId = window.requestAnimationFrame(this._onFrame);
    }
  }

  global.DotMatrixSwirlOverlay = DotMatrixSwirlOverlay;
})(window);
