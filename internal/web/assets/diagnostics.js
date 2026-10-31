/* Browser-side diagnostics: metadata only, no document content, names or URLs. */
(() => {
  "use strict";
  const storageKey = "vault-edit-diag-events-v1";
  const historyKey = "vault-edit-diag-history-v1";
  const tabKey = "vault-edit-diag-tab-v1";
  const maxEvents = 450;
  const validFieldNames = new Set([
    "operationId", "requestId", "revision", "pending", "queue", "elapsedMs",
    "lagMs", "bytes", "httpStatus", "errorName", "state", "category"
  ]);
  const safeToken = /^[a-zA-Z0-9_.:-]{1,96}$/;
  const now = () => new Date().toISOString().replaceAll(":", "."); // safe token for server
  const id = () => {
    if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID();
    return String(Date.now()) + "-" + Math.random().toString(36).slice(2);
  };
  let sessionId;
  try {
    sessionId = sessionStorage.getItem(tabKey);
    if (!sessionId || !safeToken.test(sessionId)) {
      sessionId = id();
      sessionStorage.setItem(tabKey, sessionId);
    }
  } catch { sessionId = id(); }
  let events = [];
  try {
    const old = JSON.parse(localStorage.getItem(storageKey) || "[]");
    if (Array.isArray(old)) {
      events = old.filter(event => event && safeToken.test(event.sessionId || "") && safeToken.test(event.event || "")).slice(-maxEvents);
    }
  } catch { /* localStorage may be unavailable */ }
  let history = [];
  try {
    const old = JSON.parse(localStorage.getItem(historyKey) || "[]");
    if (Array.isArray(old)) history = old.filter(e => e && safeToken.test(e.event || "")).slice(-maxEvents);
  } catch { /* no persistent history */ }
  let flushTimer = null;
  let persistTimer = null;
  let flushing = false;
  let allowedToFlush = false;
  let lastFlushAttempt = 0;
  let revision = 0;
  let activeDrafts = 0;
  let lastEditorActivity = 0;
  let editorChanges = 0;

  function persist() {
    if (persistTimer !== null) clearTimeout(persistTimer);
    persistTimer = null;
    try {
      localStorage.setItem(storageKey, JSON.stringify(events));
      localStorage.setItem(historyKey, JSON.stringify(history));
    } catch { /* quota/privacy mode */ }
  }
  function schedulePersist() {
    if (persistTimer === null) persistTimer = setTimeout(persist, 150);
  }
  function record(event, details = {}) {
    if (!safeToken.test(event)) return;
    const item = { sessionId, event, at: now() };
    for (const [key, value] of Object.entries(details)) {
      if (!validFieldNames.has(key)) continue;
      if (typeof value === "string") {
        if (safeToken.test(value)) item[key] = value;
      } else if (typeof value === "number" && Number.isFinite(value)) {
        item[key] = Math.max(0, Math.min(1e9, value));
      }
    }
    events.push(item);
    history.push(item);
    if (events.length > maxEvents) events.splice(0, events.length - maxEvents);
    if (history.length > maxEvents) history.splice(0, history.length - maxEvents);
    schedulePersist();
    if (allowedToFlush) scheduleFlush();
  }
  function scheduleFlush(delay = 3500) {
    if (flushTimer !== null || !allowedToFlush) return;
    flushTimer = setTimeout(() => { flushTimer = null; flush(); }, delay);
  }
  async function flush() {
    if (flushing || !allowedToFlush || events.length === 0 || !navigator.onLine) return;
    if (Date.now() - lastFlushAttempt < 5000) {
      scheduleFlush(5500);
      return;
    }
    flushing = true;
    lastFlushAttempt = Date.now();
    const batch = events.slice(0, 40);
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 6000);
    try {
      // Direct fetch bypasses the ordinary API tracer to avoid recursive logging.
      const response = await fetch("/api/diagnostics/events", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ sessionId, events: batch }),
        signal: controller.signal
      });
      if (response.ok) {
        const acknowledged = new Set(batch);
        events = events.filter(item => !acknowledged.has(item));
        persist();
      }
      if (response.status === 401) allowedToFlush = false;
    } catch { /* retained locally until the connection recovers */ }
    finally {
      clearTimeout(timeout);
      flushing = false;
      if (events.length && allowedToFlush) scheduleFlush(9000);
    }
  }
  function setAuthenticated(authenticated) {
    allowedToFlush = !!authenticated;
    if (allowedToFlush) scheduleFlush(250);
  }
  function editorChanged() {
    revision++;
    editorChanges++;
    const current = performance.now();
    if (editorChanges === 1 || editorChanges % 20 === 0 || current - lastEditorActivity > 5000) {
      record("editor.changed", { revision, category: "text", pending: activeDrafts });
    }
    lastEditorActivity = current;
    return revision;
  }
  function draftStarted(operationId, bytes) {
    activeDrafts++;
    record("draft.request.start", { operationId, revision, pending: activeDrafts, bytes });
  }
  function draftFinished(operationId, elapsedMs, state, errorName) {
    activeDrafts = Math.max(0, activeDrafts - 1);
    record("draft.request.finish", { operationId, revision, pending: activeDrafts, elapsedMs, state, errorName });
  }
  function exportEvents() {
    record("diagnostics.export");
    persist();
    const body = JSON.stringify({
      exportedAt: new Date().toISOString(), sessionId, note: "metadata_only",
      bufferedEvents: history,
      unsentEventCount: events.length
    }, null, 2);
    const url = URL.createObjectURL(new Blob([body], { type: "application/json" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = "vault-edit-browser-diagnostics.json";
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 3000);
  }
  let lastBeat = performance.now();
  setInterval(() => {
    const current = performance.now();
    const gap = current - lastBeat;
    if (document.visibilityState === "visible" && gap > 2500) {
      record("browser.loop.lag", { lagMs: Math.round(gap - 1000), revision, pending: activeDrafts });
    }
    lastBeat = current;
  }, 1000);
  // A heartbeat distinguishes an idle browser from a frozen or disconnected one.
  // The existing lag detector above records long event-loop stalls on recovery.
  setInterval(() => {
    if (document.visibilityState === "visible") {
      record("browser.heartbeat", {
        revision, pending: activeDrafts, queue: events.length
      });
    }
  }, 15000);
  addEventListener("online", () => { record("network.online"); scheduleFlush(400); });
  addEventListener("offline", () => record("network.offline"));
  addEventListener("error", e => record("browser.error", { errorName: e.error?.name || "Error" }));
  addEventListener("unhandledrejection", e => record("browser.unhandledrejection", { errorName: e.reason?.name || "Error" }));
  addEventListener("pageshow", e => record("browser.pageshow", { state: e.persisted ? "restored" : "normal" }));
  addEventListener("pagehide", () => { record("browser.pagehide"); persist(); });
  document.addEventListener("visibilitychange", () => {
    record("browser.visibility", { state: document.visibilityState });
    if (document.visibilityState === "visible") scheduleFlush(500);
    else persist();
    lastBeat = performance.now();
  });
  if ("serviceWorker" in navigator) {
    navigator.serviceWorker.addEventListener("controllerchange", () => record("serviceworker.controllerchange"));
  }
  record("browser.diagnostics.started", { state: navigator.onLine ? "online" : "offline" });
  window.VaultEditDiagnostics = {
    record, sessionId, id, setAuthenticated, editorChanged,
    draftStarted, draftFinished, exportEvents,
    get revision() { return revision; },
    get activeDrafts() { return activeDrafts; },
    get bufferedEvents() { return events.length; }
  };
})();
