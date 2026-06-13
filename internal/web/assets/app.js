const state = {
  status: null,
  path: [],
  editor: null,
  drafts: [],
  draftTimer: null,
  draftPromise: null,
  pendingRequests: 0,
  unsavedExit: null
};
const mobileQuery = window.matchMedia("(max-width: 900px)");
const fontStorageKey = "vault-edit-font-choice";
const fontChoices = new Set(["gothic", "mincho"]);
const defaultFontChoice = "gothic";
const oauthReauthRequiredCode = "oauth_reauth_required";

const els = {
  version: document.getElementById("version"),
  status: document.getElementById("status"),
  content: document.getElementById("content"),
  list: document.getElementById("listPane"),
  settings: document.getElementById("settingsBtn"),
  settingsMenu: document.getElementById("settingsMenu"),
  fontButtons: document.querySelectorAll("[data-font-choice]"),
  resetOAuth: document.getElementById("resetOAuthBtn"),
  resetVault: document.getElementById("resetVaultBtn"),
  logout: document.getElementById("logoutBtn"),
  progress: document.getElementById("progressBar"),
  urlLine: document.getElementById("urlLine")
};

applyFontChoice(loadFontChoice());

els.fontButtons.forEach(button => {
  button.addEventListener("click", () => {
    saveFontChoice(button.dataset.fontChoice);
  });
});

els.settings.addEventListener("click", event => {
  event.stopPropagation();
  els.settingsMenu.classList.toggle("hidden");
});

document.addEventListener("click", event => {
  if (els.settings.contains(event.target) || els.settingsMenu.contains(event.target)) return;
  els.settingsMenu.classList.add("hidden");
});

document.addEventListener("click", event => {
  if (!(event.target instanceof Element)) return;
  const link = event.target.closest("a[href]");
  if (!link || event.defaultPrevented || link.target === "_blank") return;
  if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  if (!state.editor) return;
  event.preventDefault();
  confirmUnsavedExit(async () => {
    window.location.href = link.href;
  });
});

els.resetOAuth.addEventListener("click", async () => {
  if (!confirm("OAuth認証をリセットしますか？")) return;
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/reset/oauth", { method: "POST" });
    state.path = [];
    state.editor = null;
    els.settingsMenu.classList.add("hidden");
    await boot();
  });
});

els.resetVault.addEventListener("click", async () => {
  if (!confirm("ルートフォルダをリセットしますか？")) return;
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/reset/vault", { method: "POST" });
    state.path = [];
    state.editor = null;
    els.settingsMenu.classList.add("hidden");
    await boot();
  });
});

els.logout.addEventListener("click", async () => {
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/logout", { method: "POST" });
    state.path = [];
    state.editor = null;
    els.settingsMenu.classList.add("hidden");
    await boot();
  });
});

if ("serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").then(registration => {
      registration.update().catch(() => {});
    }).catch(() => {});
  });
}

window.addEventListener("pagehide", () => flushDraft(true));
window.addEventListener("beforeunload", event => {
  flushDraft(true);
  if (!hasUnsavedEditorChanges()) return;
  event.preventDefault();
  event.returnValue = "";
  return "";
});
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "hidden") flushDraft(true);
});

async function boot() {
  try {
    state.status = await api("/api/status");
    els.version.textContent = state.status.version;
    renderHeaderURL();
    els.settings.classList.toggle("hidden", !state.status.webAuthenticated);
    els.settingsMenu.classList.add("hidden");
    if (state.status.webLoginRequired && !state.status.webAuthenticated) return renderLogin();
    if (!state.status.oauthClientExists) return renderMissingClient();
    if (!state.status.authenticated) return renderAuth();
    if (!state.status.vault.vaultRootId) return renderVaultPicker([{ id: "root", name: "マイドライブ" }]);
    state.path = [{ id: state.status.vault.vaultRootId, name: state.status.vault.vaultRootName }];
    await renderExplorer();
  } catch (err) {
    setStatus(err.message);
  }
}

function renderLogin() {
  showSetupMode();
  setStatus("Web UIへのログインが必要です");
  const lan = (state.status.lanUrls || []).map(url => `<code>${escapeHTML(url)}</code>`).join("");
  els.content.innerHTML = `<section class="setup">
    <h1>Web UI Login</h1>
    <p>ログインパスワードは実行端末の次のファイルに保存されています。</p>
    <code>${escapeHTML(state.status.webPasswordFile)}</code>
    <p>ローカルネットワーク内の別端末からは、必要に応じて次のURLを開いてください。</p>
    ${lan || "<p>LAN用URLを検出できませんでした。</p>"}
    <form id="loginForm" class="loginform">
      <input id="passwordInput" type="password" autocomplete="current-password" placeholder="Password" autofocus>
      <button class="primary" type="submit">Login</button>
    </form>
  </section>`;
  document.getElementById("loginForm").addEventListener("submit", async event => {
    event.preventDefault();
    const password = document.getElementById("passwordInput").value;
    await api("/api/login", { method: "POST", body: JSON.stringify({ password }) });
    await boot();
  });
}

function renderMissingClient() {
  showSetupMode();
  setStatus("OAuthクライアントJSONを配置してください");
  els.content.innerHTML = `<section class="setup">
    ${state.status.setupHtml}
    <button class="primary" id="reloadBtn" type="button">Reload</button>
  </section>`;
  document.getElementById("reloadBtn").addEventListener("click", boot);
}

function renderAuth(message = "") {
  showSetupMode();
  setStatus(message || "OAuth認証が必要です");
  const reason = message ? `<p class="authreason">${escapeHTML(message)}</p>` : "";
  els.content.innerHTML = `<section class="setup">
    <h1>OAuth</h1>
    ${reason}
    <button class="primary" id="authBtn" type="button">Start OAuth</button>
    <div id="authLink"></div>
  </section>`;
  document.getElementById("authBtn").addEventListener("click", async () => {
    const result = await api("/api/auth/start", { method: "POST" });
    const link = document.getElementById("authLink");
    link.innerHTML = `<p><a href="${escapeAttr(result.url)}" target="_blank" rel="noreferrer">認証ページを開く</a></p>
      <p>別端末で認証して <code>127.0.0.1</code> のエラー画面になった場合は、アドレスバーのURLをここに貼り付けてください。</p>
      <form id="callbackForm" class="callbackform">
        <input id="callbackUrlInput" type="url" inputmode="url" placeholder="http://127.0.0.1:.../oauth2callback?state=...&code=...">
        <button class="primary" type="submit">認証を完了</button>
      </form>`;
    setStatus("認証ページを開いてください");
    document.getElementById("callbackForm").addEventListener("submit", async event => {
      event.preventDefault();
      const callbackUrl = document.getElementById("callbackUrlInput").value;
      await api("/api/auth/complete", { method: "POST", body: JSON.stringify({ callbackUrl }) });
      setStatus("OAuth認証が完了しました");
      await boot();
    });
    const timer = setInterval(async () => {
      const next = await api("/api/status");
      if (next.authenticated) {
        clearInterval(timer);
        await boot();
      }
    }, 1500);
  });
}

async function renderVaultPicker(path) {
  showExplorerMode();
  setStatus(`vault root選択: ${path[path.length - 1].name}`);
  const folders = await api(`/api/vault/folders?parent=${encodeURIComponent(path[path.length - 1].id)}`);
  const rows = [];
  rows.push(`<button class="row primary" data-action="select">このフォルダをvaultに設定</button>`);
  if (path.length > 1) rows.push(`<button class="row" data-action="parent">親フォルダへ戻る</button>`);
  for (const folder of folders) {
    rows.push(`<button class="row" data-action="folder" data-id="${escapeAttr(folder.id)}" data-name="${escapeAttr(folder.name)}">📁 ${escapeHTML(folder.name)}</button>`);
  }
  els.list.innerHTML = rows.join("");
  renderEmptyEditorPane();
  els.list.querySelectorAll(".row").forEach(row => {
    row.addEventListener("click", async () => {
      const action = row.dataset.action;
      if (action === "select") {
        const current = path[path.length - 1];
        await api("/api/vault/select", { method: "POST", body: JSON.stringify({ id: current.id, name: current.name }) });
        state.path = [current];
        await renderExplorer();
      } else if (action === "parent") {
        await renderVaultPicker(path.slice(0, -1));
      } else {
        await renderVaultPicker([...path, { id: row.dataset.id, name: row.dataset.name }]);
      }
    });
  });
}

async function renderExplorer(message = "") {
  showExplorerMode();
  const current = state.path[state.path.length - 1];
  const folderLabel = state.path.length === 1 ? `${current.name}（ルートフォルダ）` : current.name;
  setStatus(message || `現在のフォルダ: ${folderLabel}`);
  const parent = state.path.length > 1 ? "1" : "0";
  const entries = await api(`/api/list?folder=${encodeURIComponent(current.id)}&parent=${parent}`);
  state.drafts = state.path.length === 1 ? await api("/api/drafts") : [];
  const leadingSpacer = state.path.length === 1 ? `<div class="row-spacer" aria-hidden="true"></div>` : "";
  const rows = entries.map((entry, i) => {
    let label = entry.name;
    if (entry.kind === "folder") label = `📁 ${label}`;
    if (entry.kind === "md") label = `📝 ${label}`;
    if (entry.kind === "other") label = `□ ${label}`;
    return `<button class="row" data-index="${i}">${escapeHTML(label)}</button>`;
  });
  els.list.innerHTML = `${leadingSpacer}${rows.join("")}${renderDraftWarning()}`;
  renderEmptyEditorPane();
  els.list.querySelectorAll(".row").forEach(row => {
    row.addEventListener("click", async () => {
      await confirmUnsavedExit(async () => {
        const entry = entries[Number(row.dataset.index)];
        if (entry.kind === "parent") {
          state.path.pop();
          await renderExplorer();
        } else if (entry.kind === "folder") {
          state.path.push({ id: entry.file.id, name: entry.file.name });
          await renderExplorer();
        } else if (entry.kind === "new-folder") {
          const name = prompt("フォルダ名を入力してください");
          if (!name) return;
          const result = await api("/api/folder", {
            method: "POST",
            body: JSON.stringify({ parentId: current.id, name })
          });
          await renderExplorer(`フォルダを作成しました: ${result.name}`);
        } else if (entry.kind === "new-md") {
          renderEditor({ name: "untitled.md", content: "", snapshot: null, parentId: current.id, isNew: true });
        } else if (entry.kind === "md") {
          setStatus(`${entry.file.name}を読み込んでいます`);
          const file = await api(`/api/file?id=${encodeURIComponent(entry.file.id)}&parent=${encodeURIComponent(current.id)}`);
          renderEditor({ name: file.snapshot.name, content: file.content, snapshot: file.snapshot, parentId: current.id, isNew: false });
        }
      });
    });
  });
  els.list.querySelectorAll("[data-draft-action]").forEach(button => {
    button.addEventListener("click", async () => {
      await confirmUnsavedExit(async () => {
        const draft = state.drafts.find(item => item.id === button.dataset.id);
        if (!draft) return;
        const action = button.dataset.draftAction;
        if (action === "open") {
          renderEditor({
            name: draft.name,
            content: draft.content,
            snapshot: draft.snapshot,
            parentId: draft.parentId,
            draftId: draft.id,
            originalName: draft.originalName,
            originalContent: draft.originalContent,
            isNew: !draft.snapshot
          });
        } else if (action === "save") {
          const result = await api("/api/draft/save", { method: "POST", body: JSON.stringify({ id: draft.id }) });
          await renderExplorer(saveStatus(result, !draft.snapshot));
        } else if (action === "discard") {
          if (!confirm("変更を破棄しますか？")) return;
          await api(`/api/draft?id=${encodeURIComponent(draft.id)}`, { method: "DELETE" });
          await renderExplorer(`${displayMarkdownName(draft.name)}の変更を破棄しました`);
        }
      });
    });
  });
}

function renderEditor(doc) {
  state.editor = normalizeEditorDoc(doc);
  if (mobileQuery.matches) document.body.classList.add("mobile-editor");
  let pane = document.getElementById("editorPane");
  if (!pane) {
    renderEmptyEditorPane();
    pane = document.getElementById("editorPane");
  }
  pane.className = "editor";
  pane.innerHTML = `<div class="editorbar">
    <input id="fileName" value="${escapeAttr(state.editor.name)}" aria-label="file name">
    <button class="primary" id="saveBtn" type="button">保存</button>
    <button id="discardBtn" type="button">戻る</button>
  </div>
  <div class="editorbody">
    <pre id="highlight" class="markdown-highlight" aria-hidden="true"></pre>
    <textarea id="text" class="editor-text" spellcheck="false" placeholder="ここに内容を入力">${escapeHTML(state.editor.content)}</textarea>
  </div>`;
  const text = document.getElementById("text");
  const fileName = document.getElementById("fileName");
  fileName.addEventListener("input", () => {
    updateEditorStatus();
    scheduleDraftSave();
  });
  text.addEventListener("input", () => {
    updateMarkdownHighlight();
    scheduleDraftSave();
  });
  text.addEventListener("scroll", syncMarkdownHighlightScroll);
  updateEditorStatus();
  updateMarkdownHighlight();
  document.getElementById("saveBtn").addEventListener("click", saveEditor);
  document.getElementById("discardBtn").addEventListener("click", async () => {
    await confirmUnsavedExit(renderExplorer);
  });
}

function showExplorerMode() {
  document.body.classList.remove("mobile-editor", "setup-mode");
}

function showSetupMode() {
  document.body.classList.remove("mobile-editor");
  document.body.classList.add("setup-mode");
  els.list.innerHTML = "";
}

function renderEmptyEditorPane() {
  els.content.innerHTML = `<section id="editorPane" class="empty"></section>`;
}

async function confirmUnsavedExit(action) {
  if (!state.editor) {
    await action();
    return true;
  }
  if (!hasUnsavedEditorChanges()) {
    await discardCurrentEditor();
    await action();
    return true;
  }
  if (state.unsavedExit) return false;
  return showUnsavedExitDialog(action);
}

function showUnsavedExitDialog(action) {
  const dialog = ensureUnsavedExitDialog();
  const previousFocus = document.activeElement;
  const saveButton = dialog.querySelector('[data-unsaved-action="save"]');
  const discardButton = dialog.querySelector('[data-unsaved-action="discard"]');
  const cancelButton = dialog.querySelector('[data-unsaved-action="cancel"]');
  const status = dialog.querySelector("[data-unsaved-status]");

  return new Promise(resolve => {
    const close = () => {
      saveButton.removeEventListener("click", onSave);
      discardButton.removeEventListener("click", onDiscard);
      cancelButton.removeEventListener("click", onCancel);
      document.removeEventListener("keydown", onKeyDown);
      dialog.classList.add("hidden");
      document.body.classList.remove("modal-open");
      state.unsavedExit = null;
    };

    const restoreFocus = () => {
      if (previousFocus && typeof previousFocus.focus === "function") {
        try {
          previousFocus.focus();
        } catch {}
      }
    };

    const cancel = () => {
      close();
      restoreFocus();
      resolve(false);
    };

    const proceed = async mode => {
      setUnsavedExitBusy(dialog, true, mode === "save" ? "保存しています..." : "終了しています...");
      try {
        if (mode === "save") {
          await saveEditor({ refresh: false });
        } else {
          await discardCurrentEditor();
        }
        close();
        try {
          await action();
          resolve(true);
        } catch (err) {
          setStatus(err.message);
          resolve(false);
        }
      } catch (err) {
        if (err.code === oauthReauthRequiredCode) {
          close();
          resolve(false);
          return;
        }
        status.textContent = err.message;
        setStatus(err.message);
        setUnsavedExitBusy(dialog, false, err.message);
      }
    };

    function onSave() {
      proceed("save");
    }

    function onDiscard() {
      proceed("discard");
    }

    function onCancel() {
      cancel();
    }

    function onKeyDown(event) {
      if (event.key !== "Escape" || state.unsavedExit?.busy) return;
      event.preventDefault();
      cancel();
    }

    state.unsavedExit = { busy: false };
    status.textContent = "";
    setUnsavedExitBusy(dialog, false, "");
    dialog.classList.remove("hidden");
    document.body.classList.add("modal-open");
    saveButton.addEventListener("click", onSave);
    discardButton.addEventListener("click", onDiscard);
    cancelButton.addEventListener("click", onCancel);
    document.addEventListener("keydown", onKeyDown);
    saveButton.focus();
  });
}

function ensureUnsavedExitDialog() {
  let dialog = document.getElementById("unsavedExitDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "unsavedExitDialog";
  dialog.className = "modal hidden";
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true"></div>
  <section class="modalpanel" role="dialog" aria-modal="true" aria-labelledby="unsavedExitTitle">
    <h2 id="unsavedExitTitle">未保存の変更があります</h2>
    <div class="modalstatus" data-unsaved-status></div>
    <div class="modalactions">
      <button class="primary" type="button" data-unsaved-action="save">保存して終了</button>
      <button class="danger" type="button" data-unsaved-action="discard">保存せず終了</button>
      <button type="button" data-unsaved-action="cancel">キャンセル</button>
    </div>
  </section>`;
  document.body.appendChild(dialog);
  return dialog;
}

function setUnsavedExitBusy(dialog, busy, message) {
  state.unsavedExit = { ...(state.unsavedExit || {}), busy };
  dialog.querySelectorAll("button").forEach(button => {
    button.disabled = busy;
  });
  dialog.querySelector("[data-unsaved-status]").textContent = message;
}

async function discardCurrentEditor() {
  const editor = state.editor;
  if (!editor) return;
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  if (state.draftPromise) await state.draftPromise;
  await api(`/api/draft?id=${encodeURIComponent(editor.draftId)}`, { method: "DELETE" });
  state.editor = null;
}

function hasUnsavedEditorChanges() {
  const payload = currentDraftPayload();
  if (!payload) return false;
  return payload.name !== payload.originalName || payload.content !== payload.originalContent;
}

async function saveEditor(options = {}) {
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  if (state.draftPromise) await state.draftPromise;
  const editor = state.editor;
  if (!editor) return null;
  const name = document.getElementById("fileName").value;
  const content = document.getElementById("text").value;
  const wasNew = !editor.snapshot;
  setStatus(`${displayMarkdownName(name)}を保存しています`);
  const result = await api("/api/save", {
    method: "POST",
    body: JSON.stringify({
      parentId: editor.parentId,
      name,
      content,
      snapshot: editor.snapshot
    })
  });
  const message = saveStatus(result, wasNew);
  await api(`/api/draft?id=${encodeURIComponent(editor.draftId)}`, { method: "DELETE" });
  state.editor = null;
  if (options.refresh !== false) await renderExplorer(message);
  return { result, message, wasNew };
}

function updateEditorStatus() {
  const input = document.getElementById("fileName");
  if (!input || !state.editor) return;
  const name = displayMarkdownName(input.value);
  setStatus(state.editor.snapshot ? `${name}を編集中` : `${name}を新規作成中`);
}

function displayMarkdownName(name) {
  const trimmed = String(name || "").trim();
  if (!trimmed) return "無題.md";
  return /\.md$/i.test(trimmed) ? trimmed : `${trimmed}.md`;
}

function discardStatus() {
  const name = displayMarkdownName(document.getElementById("fileName")?.value || state.editor?.name || "");
  return `${name}の変更を破棄しました`;
}

function saveStatus(result, wasNew) {
  if (result.conflict) {
    return wasNew
      ? `同名ファイルがあるため ${result.name} として新規作成しました`
      : `競合を検知したため ${result.name} として別名保存しました`;
  }
  return wasNew || result.created ? `${result.name}を新規作成しました` : `${result.name}を保存しました`;
}

function updateMarkdownHighlight() {
  const text = document.getElementById("text");
  const highlight = document.getElementById("highlight");
  if (!text || !highlight) return;
  highlight.innerHTML = renderMarkdownHighlight(text.value);
  syncMarkdownHighlightScroll();
}

function syncMarkdownHighlightScroll() {
  const text = document.getElementById("text");
  const highlight = document.getElementById("highlight");
  if (!text || !highlight) return;
  highlight.scrollTop = text.scrollTop;
  highlight.scrollLeft = text.scrollLeft;
}

function renderMarkdownHighlight(value) {
  if (!value) return "";
  return value.split("\n").map(line => {
    const escaped = escapeHTML(line);
    if (/^ {0,3}#{1,6}(\s|$)/.test(line)) {
      return `<span class="markdown-heading">${escaped}</span>`;
    }
    return escaped;
  }).join("\n");
}

function normalizeEditorDoc(doc) {
  const name = doc.name || "untitled.md";
  const content = doc.content || "";
  return {
    ...doc,
    name,
    content,
    draftId: doc.draftId || (doc.snapshot ? `file:${doc.snapshot.id}` : `new:${newDraftID()}`),
    originalName: doc.originalName ?? name,
    originalContent: doc.originalContent ?? content
  };
}

function currentDraftPayload() {
  if (!state.editor) return null;
  const fileName = document.getElementById("fileName");
  const text = document.getElementById("text");
  if (!fileName || !text) return null;
  return {
    id: state.editor.draftId,
    parentId: state.editor.parentId,
    name: fileName.value,
    content: text.value,
    originalName: state.editor.originalName,
    originalContent: state.editor.originalContent,
    snapshot: state.editor.snapshot
  };
}

function newDraftID() {
  if (globalThis.crypto && typeof globalThis.crypto.randomUUID === "function") {
    return globalThis.crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function scheduleDraftSave() {
  clearTimeout(state.draftTimer);
  state.draftTimer = setTimeout(() => saveDraft(false), 700);
}

function flushDraft(useBeacon) {
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  saveDraft(useBeacon);
}

function saveDraft(useBeacon) {
  const payload = currentDraftPayload();
  if (!payload) return;
  const body = JSON.stringify(payload);
  if (useBeacon && navigator.sendBeacon) {
    navigator.sendBeacon("/api/draft", new Blob([body], { type: "application/json" }));
    return;
  }
  if (useBeacon) {
    fetch("/api/draft", { method: "POST", headers: { "Content-Type": "application/json" }, body, keepalive: true }).catch(() => {});
    return;
  }
  state.draftPromise = api("/api/draft", { method: "POST", body })
    .catch(err => setStatus(err.message))
    .finally(() => {
      state.draftPromise = null;
    });
}

function renderDraftWarning() {
  if (!state.drafts.length) return "";
  const hasChanged = state.drafts.some(draft => draft.snapshot);
  const hasNew = state.drafts.some(draft => !draft.snapshot);
  const title = hasChanged && hasNew
    ? "未保存の変更と未保存の新規作成があります"
    : hasNew
      ? "未保存の新規作成があります"
      : "未保存の変更があります";
  const items = state.drafts.map(draft => `<div class="draftitem">
    <div>
      <strong>${escapeHTML(displayMarkdownName(draft.name))}</strong>
    </div>
    <div class="draftactions">
      <button type="button" data-draft-action="open" data-id="${escapeAttr(draft.id)}">開く</button>
      <button class="primary" type="button" data-draft-action="save" data-id="${escapeAttr(draft.id)}">保存</button>
      <button type="button" data-draft-action="discard" data-id="${escapeAttr(draft.id)}">破棄</button>
    </div>
  </div>`).join("");
  return `<div class="draftbox">
    <h2>${title}</h2>
    ${items}
  </div>`;
}

async function api(path, options = {}) {
  startLoading();
  try {
    const response = await fetch(path, {
      headers: { "Content-Type": "application/json" },
      ...options
    });
    const data = await response.json();
    if (!response.ok) {
      const err = new Error(data.error || response.statusText);
      err.code = data.code || "";
      if (response.status === 401 && data.code === oauthReauthRequiredCode) {
        handleOAuthReauthRequired(err.message);
      } else if (response.status === 401 && path !== "/api/login") {
        state.status = {
          ...(state.status || {}),
          webLoginRequired: true,
          webAuthenticated: false
        };
        renderLogin();
      }
      throw err;
    }
    return data;
  } finally {
    stopLoading();
  }
}

function handleOAuthReauthRequired(message) {
  flushDraft(true);
  const dialog = document.getElementById("unsavedExitDialog");
  if (dialog) dialog.remove();
  document.body.classList.remove("modal-open");
  state.unsavedExit = null;
  state.editor = null;
  state.status = {
    ...(state.status || {}),
    authenticated: false,
    oauthClientExists: true
  };
  renderAuth(message);
}

function startLoading() {
  state.pendingRequests++;
  els.progress.classList.add("active");
}

function stopLoading() {
  state.pendingRequests = Math.max(0, state.pendingRequests - 1);
  if (state.pendingRequests === 0) {
    els.progress.classList.remove("active");
  }
}

function setStatus(text) {
  els.status.textContent = text;
}

function renderHeaderURL() {
  if (!state.status || !els.urlLine) return;
  const lan = state.status.lanUrls || [];
  if (lan.length === 0) {
    els.urlLine.textContent = "";
    return;
  }
  const safeURL = escapeAttr(lan[0]);
  els.urlLine.innerHTML = `LAN: <a href="${safeURL}">${escapeHTML(lan[0])}</a>`;
}

function loadFontChoice() {
  try {
    const saved = localStorage.getItem(fontStorageKey);
    return fontChoices.has(saved) ? saved : defaultFontChoice;
  } catch {
    return defaultFontChoice;
  }
}

function saveFontChoice(choice) {
  const next = fontChoices.has(choice) ? choice : defaultFontChoice;
  try {
    localStorage.setItem(fontStorageKey, next);
  } catch {}
  applyFontChoice(next);
}

function applyFontChoice(choice) {
  const next = fontChoices.has(choice) ? choice : defaultFontChoice;
  document.body.classList.toggle("font-gothic", next === "gothic");
  document.body.classList.toggle("font-mincho", next === "mincho");
  els.fontButtons.forEach(button => {
    const selected = button.dataset.fontChoice === next;
    button.classList.toggle("active", selected);
    button.setAttribute("aria-pressed", selected ? "true" : "false");
  });
}

function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function escapeAttr(value) {
  return escapeHTML(value).replaceAll("'", "&#39;");
}

boot();
