/**
 * Reusable frosted-glass context menu anchored cleanly to any trigger button.
 * Uses GPU-only transform + opacity so animations stay 60fps over blurred backdrops.
 */
(function (global) {
  function createMorphMenu({
    layerEl,
    cardEl,
    listEl,
    boundsEl = null,
    width = 248,
    hoverCloseDelayMs = 95,
    onOpenChange = null,
  }) {
    let openState = false;
    let activeAnchor = null;
    let closeTimer = null;
    let hoverTimer = null;

    function clearTimers() {
      if (closeTimer) {
        clearTimeout(closeTimer);
        closeTimer = null;
      }
      if (hoverTimer) {
        clearTimeout(hoverTimer);
        hoverTimer = null;
      }
    }

    function renderItems(items) {
      if (!listEl) return;
      listEl.innerHTML = "";
      for (const item of items || []) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "morph-menu-row" + (item.active ? " active" : "");

        const textCol = document.createElement("div");
        textCol.className = "morph-row-text";
        const nameEl = document.createElement("span");
        nameEl.className = "morph-row-name";
        nameEl.textContent = item.label || "";
        textCol.appendChild(nameEl);

        if (item.sub) {
          const subEl = document.createElement("span");
          subEl.className = "morph-row-sub";
          subEl.textContent = item.sub;
          textCol.appendChild(subEl);
        }
        btn.appendChild(textCol);

        const rightCol = document.createElement("div");
        rightCol.className = "morph-row-right";
        if (item.badge) {
          const badge = document.createElement("span");
          badge.className = "morph-row-badge";
          badge.textContent = item.badge;
          rightCol.appendChild(badge);
        }
        if (item.active) {
          const chk = document.createElement("span");
          chk.className = "material-symbols-rounded morph-row-check";
          chk.textContent = "check";
          rightCol.appendChild(chk);
        }
        btn.appendChild(rightCol);

        btn.addEventListener("click", (e) => {
          e.stopPropagation();
          if (item.onSelect) item.onSelect(item);
          close();
        });
        listEl.appendChild(btn);
      }
    }

    function open(anchorEl, items) {
      if (!layerEl || !cardEl) return;
      clearTimers();

      if (activeAnchor && activeAnchor !== anchorEl) {
        activeAnchor.classList.remove("is-morph-hidden");
      }
      activeAnchor = anchorEl || activeAnchor;
      openState = true;

      renderItems(items);
      layerEl.classList.remove("hidden");

      const bounds = boundsEl
        ? boundsEl.getBoundingClientRect()
        : {
            left: 0,
            top: 0,
            right: window.innerWidth,
            bottom: window.innerHeight,
            width: window.innerWidth,
            height: window.innerHeight,
          };

      cardEl.classList.remove("is-open");
      cardEl.style.width = `${width}px`;
      cardEl.style.maxHeight = `${Math.max(150, bounds.height - 16)}px`;
      const naturalH = Math.min(cardEl.scrollHeight || 320, Math.max(150, bounds.height - 16));

      const r = activeAnchor
        ? activeAnchor.getBoundingClientRect()
        : { left: bounds.left + 12, top: bounds.top + 48, width, height: 34 };
      const minLeft = bounds.left + 8;
      const maxLeft = Math.max(minLeft, bounds.right - width - 8);
      const minTop = bounds.top + 8;
      const maxTop = Math.max(minTop, bounds.bottom - naturalH - 8);
      const targetLeft = Math.max(minLeft, Math.min(r.left, maxLeft));
      const targetTop = Math.max(minTop, Math.min(r.top, maxTop));

      cardEl.style.left = `${Math.round(targetLeft)}px`;
      cardEl.style.top = `${Math.round(targetTop)}px`;
      void cardEl.offsetWidth;

      requestAnimationFrame(() => {
        if (!openState) return;
        if (activeAnchor) activeAnchor.classList.add("is-morph-hidden");
        cardEl.classList.add("is-open");
      });

      if (onOpenChange) onOpenChange(true);
    }

    function close() {
      if (!openState && layerEl.classList.contains("hidden")) return;
      clearTimers();
      openState = false;
      if (onOpenChange) onOpenChange(false);

      if (activeAnchor) activeAnchor.classList.remove("is-morph-hidden");
      if (cardEl) cardEl.classList.remove("is-open");

      closeTimer = setTimeout(() => {
        if (openState) return;
        if (layerEl) layerEl.classList.add("hidden");
        activeAnchor = null;
      }, 190);
    }

    function toggle(anchorEl, items) {
      if (openState) {
        close();
      } else {
        open(anchorEl, items);
      }
    }

    if (layerEl) {
      layerEl.addEventListener("mousedown", (e) => {
        if (e.target === layerEl) close();
      });
    }
    if (cardEl && hoverCloseDelayMs > 0) {
      cardEl.addEventListener("mouseenter", () => {
        if (hoverTimer) {
          clearTimeout(hoverTimer);
          hoverTimer = null;
        }
      });
      cardEl.addEventListener("mouseleave", () => {
        if (!openState) return;
        if (hoverTimer) clearTimeout(hoverTimer);
        hoverTimer = setTimeout(() => {
          if (openState) close();
        }, hoverCloseDelayMs);
      });
    }

    return {
      open,
      close,
      toggle,
      isOpen: () => openState,
      updateItems: renderItems,
    };
  }

  global.createMorphMenu = createMorphMenu;
})(window);
