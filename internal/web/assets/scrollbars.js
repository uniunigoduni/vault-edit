(() => {
  const selector = ".list, .contentpane, .fontorder, .changeloglist, .diarypanel, .themelist, .cm-scroller";
  const controllers = new Map();
  const edgeInset = 3;
  const minimumThumbLength = 28;
  let layer = null;
  let frame = 0;

  function createThumb(axis, scroller) {
    const thumb = document.createElement("div");
    thumb.className = `vault-scroll-thumb ${axis}`;
    thumb.dataset.scrollAxis = axis;
    thumb.setAttribute("aria-hidden", "true");
    thumb.addEventListener("pointerdown", event => startDrag(event, scroller, thumb, axis));
    layer.appendChild(thumb);
    return thumb;
  }

  function attach(scroller) {
    if (controllers.has(scroller)) return;
    const controller = {
      vertical: createThumb("vertical", scroller),
      horizontal: createThumb("horizontal", scroller),
      resizeObserver: new ResizeObserver(scheduleUpdate)
    };
    controllers.set(scroller, controller);
    scroller.classList.add("vault-scrollable");
    scroller.addEventListener("scroll", scheduleUpdate, { passive: true });
    controller.resizeObserver.observe(scroller);
  }

  function detach(scroller, controller) {
    controller.resizeObserver.disconnect();
    controller.vertical.remove();
    controller.horizontal.remove();
    controllers.delete(scroller);
  }

  function scan(root = document) {
    if (root instanceof Element && root.matches(selector)) attach(root);
    root.querySelectorAll?.(selector).forEach(attach);
    for (const [scroller, controller] of controllers) {
      if (!scroller.isConnected) detach(scroller, controller);
    }
    scheduleUpdate();
  }

  function thumbMetrics(viewportLength, contentLength, scrollPosition) {
    const trackLength = Math.max(0, viewportLength - edgeInset * 2);
    if (contentLength <= viewportLength + 1 || trackLength <= 0) return null;
    const thumbLength = Math.min(trackLength, Math.max(minimumThumbLength, trackLength * viewportLength / contentLength));
    const travel = Math.max(0, trackLength - thumbLength);
    const maximumScroll = Math.max(1, contentLength - viewportLength);
    return {
      length: thumbLength,
      offset: edgeInset + travel * Math.max(0, Math.min(1, scrollPosition / maximumScroll)),
      travel,
      maximumScroll
    };
  }

  function updateThumbs(scroller, controller) {
    const rect = scroller.getBoundingClientRect();
    const activeModals = document.querySelectorAll(".modal:not(.hidden)");
    const activeModal = activeModals[activeModals.length - 1];
    const obscuredByModal = activeModal && !activeModal.contains(scroller);
    const visible = !obscuredByModal && rect.width > 0 && rect.height > 0 && rect.bottom > 0 && rect.right > 0 && rect.top < window.innerHeight && rect.left < window.innerWidth;
    if (!visible) {
      controller.vertical.classList.remove("visible");
      controller.horizontal.classList.remove("visible");
      return;
    }

    const vertical = thumbMetrics(scroller.clientHeight, scroller.scrollHeight, scroller.scrollTop);
    if (vertical) {
      controller.vertical.style.left = `${rect.right - 11}px`;
      controller.vertical.style.top = `${rect.top + vertical.offset}px`;
      controller.vertical.style.height = `${vertical.length}px`;
      controller.vertical.classList.add("visible");
    } else {
      controller.vertical.classList.remove("visible");
    }

    const horizontal = thumbMetrics(scroller.clientWidth, scroller.scrollWidth, scroller.scrollLeft);
    if (horizontal) {
      controller.horizontal.style.left = `${rect.left + horizontal.offset}px`;
      controller.horizontal.style.top = `${rect.bottom - 11}px`;
      controller.horizontal.style.width = `${horizontal.length}px`;
      controller.horizontal.classList.add("visible");
    } else {
      controller.horizontal.classList.remove("visible");
    }
  }

  function updateAll() {
    frame = 0;
    for (const [scroller, controller] of controllers) updateThumbs(scroller, controller);
  }

  function scheduleUpdate() {
    if (frame) return;
    frame = requestAnimationFrame(updateAll);
  }

  function startDrag(event, scroller, thumb, axis) {
    if (event.button !== 0 || !thumb.classList.contains("visible")) return;
    event.preventDefault();
    event.stopPropagation();
    const vertical = axis === "vertical";
    const viewportLength = vertical ? scroller.clientHeight : scroller.clientWidth;
    const contentLength = vertical ? scroller.scrollHeight : scroller.scrollWidth;
    const scrollPosition = vertical ? scroller.scrollTop : scroller.scrollLeft;
    const metrics = thumbMetrics(viewportLength, contentLength, scrollPosition);
    if (!metrics || metrics.travel <= 0) return;
    const startPointer = vertical ? event.clientY : event.clientX;
    const startScroll = scrollPosition;
    thumb.setPointerCapture(event.pointerId);
    thumb.classList.add("dragging");
    document.body.classList.add("dragging-scroll-thumb");

    const move = moveEvent => {
      const pointer = vertical ? moveEvent.clientY : moveEvent.clientX;
      const next = startScroll + (pointer - startPointer) * metrics.maximumScroll / metrics.travel;
      if (vertical) scroller.scrollTop = next;
      else scroller.scrollLeft = next;
      scheduleUpdate();
    };
    const stop = stopEvent => {
      thumb.removeEventListener("pointermove", move);
      thumb.removeEventListener("pointerup", stop);
      thumb.removeEventListener("pointercancel", stop);
      if (thumb.hasPointerCapture(stopEvent.pointerId)) thumb.releasePointerCapture(stopEvent.pointerId);
      thumb.classList.remove("dragging");
      document.body.classList.remove("dragging-scroll-thumb");
      scheduleUpdate();
    };
    thumb.addEventListener("pointermove", move);
    thumb.addEventListener("pointerup", stop);
    thumb.addEventListener("pointercancel", stop);
  }

  function start() {
    if (layer) return;
    layer = document.createElement("div");
    layer.className = "vault-scroll-layer";
    layer.setAttribute("aria-hidden", "true");
    document.body.appendChild(layer);
    scan();
    const mutations = new MutationObserver(records => {
      if (!records.some(record => !layer.contains(record.target))) return;
      records.forEach(record => record.addedNodes.forEach(node => {
        if (node instanceof Element) scan(node);
      }));
      scheduleUpdate();
    });
    mutations.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["class", "style"] });
    window.addEventListener("resize", scheduleUpdate, { passive: true });
    document.addEventListener("scroll", scheduleUpdate, { passive: true, capture: true });
  }

  start();
})();
