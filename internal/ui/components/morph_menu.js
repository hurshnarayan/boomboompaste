/**
 * Reusable fluid frosted-glass context menu that morphs out of any anchor button
 * and submerges back into it using the same spring physics as Sizzie's notch.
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
    let revealTimer = null;

    function clearTimers() {
      if (closeTimer) {
        clearTimeout(closeTimer);
        closeTimer = null;
      }
      if (hoverTimer) {
        clearTimeout(hoverTimer);
        hoverTimer = null;
      }
      if (revealTimer) {
        clearTimeout(revealTimer);
        revealTimer = null;
      }
    }

    function renderItems(items) {
      if (!listEl) return;
      listEl.innerHTML = "";
      for (const item of items || []) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "morph-menu-row" + (item.active ? " active" : "");
        if (item.title) btn.title = item.title;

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

    function getAnchorRadius(el) {
      if (!el) return "10px";
      const br = getComputedStyle(el).borderRadius;
      return br && br !== "0px" ? br : "10px";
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

      // Measure natural height cleanly without transitions
      cardEl.classList.remove("is-open", "is-submerging");
      cardEl.style.transition = "none";
      cardEl.style.width = `${width}px`;
      cardEl.style.height = "auto";
      cardEl.style.opacity = "1";
      const maxAvailH = Math.max(150, bounds.height - 16);
      const naturalH = Math.min(cardEl.scrollHeight || 340, maxAvailH);

      const r = activeAnchor
        ? activeAnchor.getBoundingClientRect()
        : { left: bounds.left + 12, top: bounds.top + 48, width, height: 34 };
      const startRadius = getAnchorRadius(activeAnchor);

      const minLeft = bounds.left + 8;
      const maxLeft = Math.max(minLeft, bounds.right - width - 8);
      const minTop = bounds.top + 8;
      const maxTop = Math.max(minTop, bounds.bottom - naturalH - 8);
      const targetLeft = Math.max(minLeft, Math.min(r.left, maxLeft));
      const targetTop = Math.max(minTop, Math.min(r.top, maxTop));

      // Snap initial geometry directly to anchor rect
      cardEl.style.left = `${Math.round(r.left)}px`;
      cardEl.style.top = `${Math.round(r.top)}px`;
      cardEl.style.width = `${Math.round(r.width)}px`;
      cardEl.style.height = `${Math.round(r.height)}px`;
      cardEl.style.borderRadius = startRadius;
      void cardEl.offsetWidth;

      // Restore CSS transitions and spring open like the notch
      cardEl.style.transition = "";
      requestAnimationFrame(() => {
        if (!openState) return;
        if (activeAnchor) activeAnchor.classList.add("is-morph-hidden");
        cardEl.classList.add("is-open");
        cardEl.style.left = `${Math.round(targetLeft)}px`;
        cardEl.style.top = `${Math.round(targetTop)}px`;
        cardEl.style.width = `${width}px`;
        cardEl.style.height = `${naturalH}px`;
        cardEl.style.borderRadius = "18px";
      });

      if (onOpenChange) onOpenChange(true);
    }

    function close() {
      if (!openState && layerEl.classList.contains("hidden")) return;
      clearTimers();
      openState = false;
      if (onOpenChange) onOpenChange(false);

      if (!layerEl || !cardEl) return;
      const anchor = activeAnchor;
      const r = anchor ? anchor.getBoundingClientRect() : null;

      if (!r || r.width <= 0) {
        if (anchor) anchor.classList.remove("is-morph-hidden");
        cardEl.classList.remove("is-open", "is-submerging");
        layerEl.classList.add("hidden");
        activeAnchor = null;
        return;
      }

      const endRadius = getAnchorRadius(anchor);
      cardEl.classList.remove("is-open");
      cardEl.classList.add("is-submerging");

      // Shrink shell back into anchor rect first; keep shell opaque while collapsing like notch
      requestAnimationFrame(() => {
        cardEl.style.left = `${Math.round(r.left)}px`;
        cardEl.style.top = `${Math.round(r.top)}px`;
        cardEl.style.width = `${Math.round(r.width)}px`;
        cardEl.style.height = `${Math.round(r.height)}px`;
        cardEl.style.borderRadius = endRadius;
        cardEl.style.opacity = "0";
      });

      // Reveal anchor button smoothly right as the submerged shell lands
      revealTimer = setTimeout(() => {
        if (anchor && !openState) anchor.classList.remove("is-morph-hidden");
      }, 150);

      closeTimer = setTimeout(() => {
        if (openState) return;
        if (anchor) anchor.classList.remove("is-morph-hidden");
        cardEl.classList.remove("is-submerging");
        layerEl.classList.add("hidden");
        activeAnchor = null;
      }, 280);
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
