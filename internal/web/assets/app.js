const state = {
  status: null,
  path: [],
  editor: null,
  pendingRequests: 0
};
const mobileQuery = window.matchMedia("(max-width: 760px)");

const els = {
  version: document.getElementById("version"),
  status: document.getElementById("status"),
  content: document.getElementById("content"),
  reset: document.getElementById("resetBtn"),
  logout: document.getElementById("logoutBtn"),
  progress: document.getElementById("progressBar"),
  urlLine: document.getElementById("urlLine")
};

els.reset.addEventListener("click", async () => {
  if (!confirm("OAuth認証とvault設定をリセットしますか？")) return;
  await api("/api/reset", { method: "POST" });
  state.path = [];
  state.editor = null;
  await boot();
});

els.logout.addEventListener("click", async () => {
  await api("/api/logout", { method: "POST" });
  state.path = [];
  state.editor = null;
  await boot();
});

if ("serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch(() => {});
  });
}

async function boot() {
  try {
    state.status = await api("/api/status");
    els.version.textContent = state.status.version;
    renderHeaderURL();
    els.reset.classList.toggle("hidden", !state.status.webAuthenticated);
    els.logout.classList.toggle("hidden", !state.status.webAuthenticated);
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
  showExplorerMode();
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
  showExplorerMode();
  setStatus("OAuthクライアントJSONを配置してください");
  els.content.innerHTML = `<section class="setup">
    ${state.status.setupHtml}
    <button class="primary" id="reloadBtn" type="button">Reload</button>
  </section>`;
  document.getElementById("reloadBtn").addEventListener("click", boot);
}

function renderAuth() {
  showExplorerMode();
  setStatus("OAuth認証が必要です");
  els.content.innerHTML = `<section class="setup">
    <h1>OAuth</h1>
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
    rows.push(`<button class="row" data-action="folder" data-id="${folder.id}" data-name="${escapeAttr(folder.name)}">📁 ${escapeHTML(folder.name)}</button>`);
  }
  els.content.innerHTML = `<section class="list">${rows.join("")}</section><section class="empty"></section>`;
  els.content.querySelectorAll(".row").forEach(row => {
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
  setStatus(message || `現在のフォルダ：${folderLabel}`);
  const parent = state.path.length > 1 ? "1" : "0";
  const entries = await api(`/api/list?folder=${encodeURIComponent(current.id)}&parent=${parent}`);
  const leadingSpacer = state.path.length === 1 ? `<div class="row-spacer" aria-hidden="true"></div>` : "";
  const rows = entries.map((entry, i) => {
    let label = entry.name;
    if (entry.kind === "folder") label = `📁 ${label}`;
    if (entry.kind === "md") label = `📝 ${label}`;
    if (entry.kind === "other") label = `□ ${label}`;
    return `<button class="row" data-index="${i}">${escapeHTML(label)}</button>`;
  });
  els.content.innerHTML = `<section class="list">${leadingSpacer}${rows.join("")}</section><section id="editorPane" class="empty"></section>`;
  els.content.querySelectorAll(".row").forEach(row => {
    row.addEventListener("click", async () => {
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
}

function renderEditor(doc) {
  state.editor = doc;
  if (mobileQuery.matches) document.body.classList.add("mobile-editor");
  const pane = document.getElementById("editorPane");
  pane.className = "editor";
  pane.innerHTML = `<div class="editorbar">
    <input id="fileName" value="${escapeAttr(doc.name)}" aria-label="file name">
    <button class="primary" id="saveBtn" type="button">Save</button>
    <button id="discardBtn" type="button">戻る</button>
    <span id="discardConfirm" class="confirm hidden">
      変更を破棄しますか？
      <button id="discardYesBtn" type="button">はい</button>
      <button id="discardNoBtn" type="button">いいえ</button>
    </span>
  </div>
  <div class="editorbody">
    <pre id="highlight" class="markdown-highlight" aria-hidden="true"></pre>
    <textarea id="text" class="editor-text" spellcheck="false" placeholder="ここに内容を入力">${escapeHTML(doc.content)}</textarea>
  </div>`;
  const text = document.getElementById("text");
  const fileName = document.getElementById("fileName");
  fileName.addEventListener("input", updateEditorStatus);
  text.addEventListener("input", updateMarkdownHighlight);
  text.addEventListener("scroll", syncMarkdownHighlightScroll);
  updateEditorStatus();
  updateMarkdownHighlight();
  document.getElementById("saveBtn").addEventListener("click", saveEditor);
  document.getElementById("discardBtn").addEventListener("click", () => {
    document.getElementById("discardConfirm").classList.remove("hidden");
  });
  document.getElementById("discardYesBtn").addEventListener("click", async () => {
    const message = discardStatus();
    state.editor = null;
    await renderExplorer(message);
  });
  document.getElementById("discardNoBtn").addEventListener("click", () => {
    document.getElementById("discardConfirm").classList.add("hidden");
  });
}

function showExplorerMode() {
  document.body.classList.remove("mobile-editor");
}

async function saveEditor() {
  const name = document.getElementById("fileName").value;
  const content = document.getElementById("text").value;
  const wasNew = !state.editor.snapshot;
  setStatus(`${displayMarkdownName(name)}を保存しています`);
  const result = await api("/api/save", {
    method: "POST",
    body: JSON.stringify({
      parentId: state.editor.parentId,
      name,
      content,
      snapshot: state.editor.snapshot
    })
  });
  const message = saveStatus(result, wasNew);
  state.editor = null;
  await renderExplorer(message);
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

async function api(path, options = {}) {
  startLoading();
  try {
    const response = await fetch(path, {
      headers: { "Content-Type": "application/json" },
      ...options
    });
    const data = await response.json();
    if (response.status === 401 && path !== "/api/login") {
      state.status = {
        ...(state.status || {}),
        webLoginRequired: true,
        webAuthenticated: false
      };
      renderLogin();
    }
    if (!response.ok) throw new Error(data.error || response.statusText);
    return data;
  } finally {
    stopLoading();
  }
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
