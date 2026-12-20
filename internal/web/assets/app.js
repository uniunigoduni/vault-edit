const state = {
  status: null,
  path: [],
  editor: null,
  codeEditor: null,
  drafts: [],
  draftTimer: null,
  draftPromise: null,
  savePromise: null,
  diaryMutationVersion: 0,
  diaryOptimisticEntries: new Map(),
  diaryRefreshInFlight: false,
  diaryCreating: false,
  listLoadSeq: 0,
  listSkeletonTimer: null,
  pendingRequests: 0,
  unsavedExit: null,
  themeSaving: false,
  themeModeFilter: "dark",
  languageSaving: false,
  returnView: null,
  diarySettingsSaving: false,
  diaryNotice: null,
  diaryEntriesCache: null,
  diaryFetchSeq: 0,
  fontDialogOrder: null,
  fontDrag: null,
  fontSaving: false,
  navSeq: 0,
  navStack: [],
  currentNav: null,
  fileLoadSeq: 0,
  listScrollPositions: new Map(),
  restoringScrollKey: null
};
const diag = window.VaultEditDiagnostics;
document.getElementById("diagnosticExportBtn")?.addEventListener("click", () => diag?.exportEvents());
const mobileQuery = window.matchMedia("(max-width: 900px)");
const fontStorageKey = "vault-edit-font-choice";
const fontStackStorageKey = "vault-edit-font-stack-v1";
const sidebarWidthStorageKey = "vault-edit-sidebar-width";
const fontCatalog = [
  { id: "system", name: "System", family: 'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", "Hiragino Sans", "Yu Gothic", Meiryo, sans-serif', source: "system" },
  { id: "noto-sans-mono", name: "Noto Sans Mono", family: '"Vault Noto Sans Mono"', source: "bundled" },
  { id: "shippori-mincho", name: "しっぽり明朝", family: '"Vault Shippori Mincho"', source: "bundled" },
  { id: "noto-sans-jp", name: "Noto Sans JP", family: '"Vault Noto Sans JP"', source: "bundled" },
  { id: "noto-serif-jp", name: "Noto Serif JP", family: '"Vault Noto Serif JP"', source: "bundled" },
  { id: "zen-kaku-gothic-new", name: "Zen Kaku Gothic New", family: '"Vault Zen Kaku Gothic New"', source: "bundled" },
  { id: "zen-maru-gothic", name: "Zen Maru Gothic", family: '"Vault Zen Maru Gothic"', source: "bundled" },
  { id: "zen-old-mincho", name: "Zen Old Mincho", family: '"Vault Zen Old Mincho"', source: "bundled" },
  { id: "kh-dot-akihabara-16", name: "KH Dot Akihabara 16", family: '"Vault KH Dot Akihabara 16"', source: "dot" },
  { id: "kh-dot-dougenzaka-12", name: "KH Dot Dougenzaka 12", family: '"Vault KH Dot Dougenzaka 12"', source: "dot" },
  { id: "kh-dot-dougenzaka-16", name: "KH Dot Dougenzaka 16", family: '"Vault KH Dot Dougenzaka 16"', source: "dot" },
  { id: "kh-dot-hatchoubori-16", name: "KH Dot Hatchoubori 16", family: '"Vault KH Dot Hatchoubori 16"', source: "dot" },
  { id: "kh-dot-kabutochou-16", name: "KH Dot Kabutochou 16", family: '"Vault KH Dot Kabutochou 16"', source: "dot" },
  { id: "kh-dot-kagurazaka-12", name: "KH Dot Kagurazaka 12", family: '"Vault KH Dot Kagurazaka 12"', source: "dot" },
  { id: "kh-dot-kagurazaka-16", name: "KH Dot Kagurazaka 16", family: '"Vault KH Dot Kagurazaka 16"', source: "dot" },
  { id: "kh-dot-kodenmachou-12", name: "KH Dot Kodenmachou 12", family: '"Vault KH Dot Kodenmachou 12"', source: "dot" },
  { id: "kh-dot-kodenmachou-12-ki", name: "KH Dot Kodenmachou 12 Ki", family: '"Vault KH Dot Kodenmachou 12 Ki"', source: "dot" },
  { id: "kh-dot-kodenmachou-12-ko", name: "KH Dot Kodenmachou 12 Ko", family: '"Vault KH Dot Kodenmachou 12 Ko"', source: "dot" },
  { id: "kh-dot-kodenmachou-16", name: "KH Dot Kodenmachou 16", family: '"Vault KH Dot Kodenmachou 16"', source: "dot" },
  { id: "kh-dot-kodenmachou-16-ki", name: "KH Dot Kodenmachou 16 Ki", family: '"Vault KH Dot Kodenmachou 16 Ki"', source: "dot" },
  { id: "kh-dot-ningyouchou-16", name: "KH Dot Ningyouchou 16", family: '"Vault KH Dot Ningyouchou 16"', source: "dot" }
];
const fontCatalogByID = new Map(fontCatalog.map(font => [font.id, font]));
const defaultFontStack = fontCatalog.map(font => font.id);
const defaultThemeID = "default";
const defaultLanguage = "ja";
const languageChoices = new Set(["ja", "en"]);
const oauthReauthRequiredCode = "oauth_reauth_required";
const sidebarMinWidth = 240;
const sidebarMaxRatio = 0.62;

const text = {
  ja: {
    versionLabel: "変更履歴",
    settings: "設定",
    font: "フォント設定",
    fontTitle: "フォント設定",
    fontHelp: "上にあるフォントほど優先されます。つまみをドラッグするか、矢印ボタンで並べ替えてください。Shiftを押しながら矢印ボタンをクリックすると、先頭または末尾へ移動します。",
    fontPreviewLabel: "プレビュー",
    fontPreviewText: "今日は vault-edit で Markdown 123 を編集します。",
    fontSystem: "システムフォント",
    fontBundled: "同梱フォント",
    fontDot: "同梱ドットフォント",
    fontMove: name => `${name}を並べ替え`,
    fontMoveUp: name => `${name}を上へ移動（Shift+クリックで先頭へ）`,
    fontMoveDown: name => `${name}を下へ移動（Shift+クリックで末尾へ）`,
    fontDragStarted: name => `${name}を移動中です`,
    fontDragPosition: (name, position, count) => `${name}の移動先は${count}件中${position}番目です`,
    fontDragDropped: (name, position) => `${name}を${position}番目に移動しました`,
    fontReset: "初期順序に戻す",
    fontApply: "適用",
    fontSaved: "フォント設定を保存しました",
    theme: "テーマ選択",
    themeModeLabel: "テーマの明暗",
    logout: "ログアウト",
    resetOAuth: "OAuthをリセット",
    resetVault: "ルートフォルダをリセット",
    loginRequired: "Web UIへのログインが必要です",
    loginInvalidPassword: "パスワードが違います。もう一度入力してください。",
    loginSubmit: "ログイン",
    loginSubmitting: "確認中…",
    loginDescription: "ログインパスワードは実行端末の次のファイルに保存されています。",
    loginLAN: "ローカルネットワーク内の別端末からは、必要に応じて次のURLを開いてください。",
    noLAN: "LAN用URLを検出できませんでした。",
    oauthClientMissing: "OAuthクライアントJSONを配置してください",
    oauthRequired: "OAuth認証が必要です",
    authOpen: "認証ページを開く",
    authPasteHelp: "別端末で認証して 127.0.0.1 のエラー画面になった場合は、アドレスバーのURLをここに貼り付けてください。",
    authComplete: "認証を完了",
    authOpenStatus: "認証ページを開いてください",
    authDone: "OAuth認証が完了しました",
    vaultSelecting: name => `vault root選択: ${name}`,
    vaultSelectCurrent: "このフォルダをvaultに設定",
    parentFolder: "親フォルダへ戻る",
    currentFolder: name => `現在のフォルダ: ${name}`,
    rootSuffix: "（ルートフォルダ）",
    promptFolderName: "フォルダ名を入力してください",
    folderCreated: name => `フォルダを作成しました: ${name}`,
    loadingFile: name => `${name}を読み込んでいます`,
    editorLoadError: "エディタを読み込めませんでした。ページを再読み込みしてください。",
    editorPlaceholder: "ここに内容を入力",
    save: "保存",
    back: "戻る",
    oauthResetConfirm: "OAuth認証をリセットしますか？",
    vaultResetConfirm: "ルートフォルダをリセットしますか？",
    unsavedTitle: "未保存の変更があります",
    saveAndExit: "保存して終了",
    discardAndExit: "保存せず終了",
    cancel: "キャンセル",
    saving: "保存しています...",
    exiting: "終了しています...",
    savingFile: name => `${name}を保存しています`,
    editing: name => `${name}を編集中`,
    creating: name => `${name}を新規作成中`,
    untitled: "無題.md",
    discarded: name => `${name}の変更を破棄しました`,
    duplicateCreated: name => `同名ファイルがあるため ${name} として新規作成しました`,
    conflictSaved: name => `競合を検知したため ${name} として別名保存しました`,
    created: name => `${name}を新規作成しました`,
    saved: name => `${name}を保存しました`,
    discardConfirm: "変更を破棄しますか？",
    draftDiscarded: name => `${name}の変更を破棄しました`,
    draftBoth: "未保存の変更と未保存の新規作成があります",
    draftNew: "未保存の新規作成があります",
    draftChanged: "未保存の変更があります",
    open: "開く",
    discard: "破棄",
    versionTitle: "変更履歴",
    cpuTemp: celsius => `CPU温度: ${celsius}度`,
    close: "閉じる",
    changelogMissing: "変更履歴を読み込めませんでした。",
    themeMissing: "テーマ一覧を読み込めませんでした",
    themeTitle: "テーマ選択",
    themeSaving: "保存しています...",
    themeSaved: name => `保存しました: ${name}`,
    themeChanged: name => `テーマを変更しました: ${name}`,
    languageChanged: "言語を変更しました",
    upCompact: "←up",
    newFolderCompact: "new subfolder",
    newMDCompact: "new md",
    diaryIconTitle: "日記",
    diarySettingsMenu: "📔 Instant Diary",
    diarySettingsTitle: "Instant Diary 設定",
    diaryEnableLabel: "Instant Diaryを有効にする",
    diaryEnableDesc: "オンにすると、今日の日記を自動作成し、古い月フォルダを年フォルダにまとめます。オフの間は何もしません。",
    diaryRootFolderLabel: "ルートフォルダ",
    diaryRootFolderDesc: "日記を保存する基準フォルダです（例: diary）。「参照」から選ぶか、vaultのルートフォルダ自体を使う場合は「.」と入力してください。",
    diaryTemplateLabel: "テンプレートファイル",
    diaryTemplateDesc: "新規作成時に読み込むテンプレートファイルのパス（任意、例: templates/diary.md）。",
    diarySettingsSaved: "設定を保存しました",
    browse: "参照...",
    diaryFolderPickerTitle: "日記フォルダを選択",
    diaryFolderSelectRoot: "vaultのルートフォルダを日記フォルダにする",
    diaryFolderSelectHere: "このフォルダを日記フォルダにする",
    diaryViewTitle: "日記",
    diaryBackToExplorer: "← エクスプローラーへ戻る",
    diaryCreateToday: "今日の日記を作成",
    diaryEmpty: "日記がまだありません",
    diaryCreated: name => `作成しました: ${name}`,
    diaryListMissing: "日記一覧を読み込めませんでした",
    loadingView: "読み込み中",
    listRefreshFailed: "一覧を更新できませんでした",
    diaryAutoCreated: name => `今日の日記を自動作成しました: ${name}`
  },
  en: {
    versionLabel: "Changelog",
    settings: "Settings",
    font: "Font settings",
    fontTitle: "Font settings",
    fontHelp: "Fonts higher in the list take priority. Drag a handle or use the arrow buttons to reorder them. Shift-click an arrow to move a font to the first or last position.",
    fontPreviewLabel: "Preview",
    fontPreviewText: "Editing Markdown 123 in vault-edit today. 日本語も表示します。",
    fontSystem: "System font",
    fontBundled: "Bundled font",
    fontDot: "Bundled dot font",
    fontMove: name => `Reorder ${name}`,
    fontMoveUp: name => `Move ${name} up (Shift-click to move first)`,
    fontMoveDown: name => `Move ${name} down (Shift-click to move last)`,
    fontDragStarted: name => `Moving ${name}`,
    fontDragPosition: (name, position, count) => `${name} will move to position ${position} of ${count}`,
    fontDragDropped: (name, position) => `${name} moved to position ${position}`,
    fontReset: "Reset order",
    fontApply: "Apply",
    fontSaved: "Font settings saved",
    theme: "Theme",
    themeModeLabel: "Theme mode",
    logout: "Logout",
    resetOAuth: "Reset OAuth",
    resetVault: "Reset root folder",
    loginRequired: "Web UI login is required",
    loginInvalidPassword: "Incorrect password. Please try again.",
    loginSubmit: "Login",
    loginSubmitting: "Signing in...",
    loginDescription: "The login password is saved in this file on the machine running vault-edit.",
    loginLAN: "From another device on the local network, open one of these URLs if needed.",
    noLAN: "No LAN URL was detected.",
    oauthClientMissing: "Place the OAuth client JSON file",
    oauthRequired: "OAuth authentication is required",
    authOpen: "Open authentication page",
    authPasteHelp: "If you authenticate from another device and land on a 127.0.0.1 error page, paste the address-bar URL here.",
    authComplete: "Complete authentication",
    authOpenStatus: "Open the authentication page",
    authDone: "OAuth authentication completed",
    vaultSelecting: name => `Select vault root: ${name}`,
    vaultSelectCurrent: "Use this folder as vault root",
    parentFolder: "up",
    currentFolder: name => `Current folder: ${name}`,
    rootSuffix: " (root folder)",
    promptFolderName: "Enter folder name",
    folderCreated: name => `Created folder: ${name}`,
    loadingFile: name => `Loading ${name}`,
    editorLoadError: "Could not load the editor. Reload the page.",
    editorPlaceholder: "Type here",
    save: "Save",
    back: "Back",
    oauthResetConfirm: "Reset OAuth authentication?",
    vaultResetConfirm: "Reset root folder?",
    unsavedTitle: "You have unsaved changes",
    saveAndExit: "Save and leave",
    discardAndExit: "Leave without saving",
    cancel: "Cancel",
    saving: "Saving...",
    exiting: "Leaving...",
    savingFile: name => `Saving ${name}`,
    editing: name => `Editing ${name}`,
    creating: name => `Creating ${name}`,
    untitled: "untitled.md",
    discarded: name => `Discarded changes to ${name}`,
    duplicateCreated: name => `A file with the same name exists, so ${name} was created instead`,
    conflictSaved: name => `A conflict was detected, so ${name} was saved as a separate file`,
    created: name => `Created ${name}`,
    saved: name => `Saved ${name}`,
    discardConfirm: "Discard changes?",
    draftDiscarded: name => `Discarded changes to ${name}`,
    draftBoth: "There are unsaved changes and an unsaved new file",
    draftNew: "There is an unsaved new file",
    draftChanged: "There are unsaved changes",
    open: "Open",
    discard: "Discard",
    versionTitle: "Changelog",
    cpuTemp: celsius => `CPU temp: ${celsius}°C`,
    close: "Close",
    changelogMissing: "Could not load the changelog.",
    themeMissing: "Could not load themes",
    themeTitle: "Theme",
    themeSaving: "Saving...",
    themeSaved: name => `Saved: ${name}`,
    themeChanged: name => `Changed theme: ${name}`,
    languageChanged: "Language was changed",
    upCompact: "up",
    newFolderCompact: "new folder",
    newMDCompact: "new md",
    diaryIconTitle: "Diary",
    diarySettingsMenu: "📔 Instant Diary",
    diarySettingsTitle: "Instant Diary settings",
    diaryEnableLabel: "Enable Instant Diary",
    diaryEnableDesc: "When on, automatically creates today's diary and archives old month folders into year folders. Does nothing while off.",
    diaryRootFolderLabel: "Root folder",
    diaryRootFolderDesc: "The base folder where diaries are saved (e.g. diary). Use Browse to pick one, or enter \".\" to use the vault root itself.",
    diaryTemplateLabel: "Template file",
    diaryTemplateDesc: "Path to a template file to use for new diaries (optional, e.g. templates/diary.md).",
    diarySettingsSaved: "Settings saved",
    browse: "Browse...",
    diaryFolderPickerTitle: "Select diary folder",
    diaryFolderSelectRoot: "Use the vault root as the diary folder",
    diaryFolderSelectHere: "Use this folder as the diary folder",
    diaryViewTitle: "Diary",
    diaryBackToExplorer: "← Back to Explorer",
    diaryCreateToday: "Create today's diary",
    diaryEmpty: "No diary entries yet",
    diaryCreated: name => `Created: ${name}`,
    diaryListMissing: "Could not load the diary list",
    loadingView: "Loading",
    listRefreshFailed: "Could not refresh the list",
    diaryAutoCreated: name => `Automatically created today's diary: ${name}`
  }
};

const els = {
  version: document.getElementById("version"),
  status: document.getElementById("status"),
  content: document.getElementById("content"),
  list: document.getElementById("listPane"),
  shell: document.querySelector(".shell"),
  sidebarResize: document.getElementById("sidebarResize"),
  settings: document.getElementById("settingsBtn"),
  settingsMenu: document.getElementById("settingsMenu"),
  font: document.getElementById("fontBtn"),
  theme: document.getElementById("themeBtn"),
  diary: document.getElementById("diaryBtn"),
  diarySettings: document.getElementById("diarySettingsBtn"),
  languageButtons: document.querySelectorAll("[data-language-choice]"),
  resetOAuth: document.getElementById("resetOAuthBtn"),
  resetVault: document.getElementById("resetVaultBtn"),
  logout: document.getElementById("logoutBtn"),
  progress: document.getElementById("progressBar"),
  urlLine: document.getElementById("urlLine")
};

applyFontStack(loadLegacyFontStack());
applySidebarWidth(loadSidebarWidth());

mobileQuery.addEventListener("change", () => {
  applySidebarWidth(loadSidebarWidth());
  updateEditorMetrics();
});

window.addEventListener("resize", updateEditorMetrics);

els.languageButtons.forEach(button => {
  button.addEventListener("click", () => {
    selectLanguage(button.dataset.languageChoice);
  });
});

els.version.addEventListener("click", showVersionDialog);
els.version.addEventListener("keydown", event => {
  if (event.key !== "Enter" && event.key !== " ") return;
  event.preventDefault();
  showVersionDialog();
});

els.sidebarResize.addEventListener("pointerdown", startSidebarResize);
els.sidebarResize.addEventListener("keydown", event => {
  if (mobileQuery.matches) return;
  const current = loadSidebarWidth() || Math.round(els.shell.getBoundingClientRect().width * 0.32);
  let next = current;
  if (event.key === "ArrowLeft") next = current - 24;
  if (event.key === "ArrowRight") next = current + 24;
  if (event.key === "Home") next = sidebarMinWidth;
  if (event.key === "End") next = Math.round(els.shell.getBoundingClientRect().width * sidebarMaxRatio);
  if (next === current) return;
  event.preventDefault();
  saveSidebarWidth(next);
});

els.theme.addEventListener("click", () => {
  els.settingsMenu.classList.add("hidden");
  showThemeDialog();
});

els.diary.addEventListener("click", () => {
  saveListScrollPosition();
  if (state.returnView === renderDiaryView && !state.editor) {
    renderDiaryView();
    return;
  }
  state.listScrollPositions.set("diary", 0);
  if (state.editor) {
    replaceNavState("editor", {
      returnView: "diary",
      file: state.editor.snapshot,
      parentId: state.editor.parentId
    });
  } else {
    pushNavState("diary");
  }
  renderDiaryView();
});

els.list.addEventListener("scroll", () => {
  if (!isListVisible() || state.restoringScrollKey || els.list.getAttribute("aria-busy") === "true") return;
  saveListScrollPosition();
}, { passive: true });

window.addEventListener("popstate", event => {
  handlePopState(event);
});

els.font.addEventListener("click", () => {
  els.settingsMenu.classList.add("hidden");
  showFontDialog();
});

els.diarySettings.addEventListener("click", () => {
  els.settingsMenu.classList.add("hidden");
  showDiarySettingsDialog();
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
  if (!confirm(t("oauthResetConfirm"))) return;
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/reset/oauth", { method: "POST" });
    state.path = [];
    clearEditorState();
    els.settingsMenu.classList.add("hidden");
    await boot();
  });
});

els.resetVault.addEventListener("click", async () => {
  if (!confirm(t("vaultResetConfirm"))) return;
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/reset/vault", { method: "POST" });
    state.path = [];
    clearEditorState();
    els.settingsMenu.classList.add("hidden");
    await boot();
  });
});

els.logout.addEventListener("click", async () => {
  await confirmUnsavedExit(async () => {
    flushDraft(true);
    await api("/api/logout", { method: "POST" });
    state.path = [];
    clearEditorState();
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

const skeletonListMarkup = `<div class="skeleton-list" aria-hidden="true">${Array.from({ length: 8 }, (_, i) => `
  <div class="skeleton-row">
    <span class="skeleton-shape skeleton-icon"></span>
    <span class="skeleton-shape skeleton-label" style="width:${[66, 48, 78, 57, 72, 42, 61, 53][i]}%"></span>
  </div>`).join("")}</div>`;

const skeletonEditorMarkup = `<section id="editorPane" class="skeleton-editor" aria-busy="true" aria-label="読み込み中">
  <div class="skeleton-editor-toolbar" aria-hidden="true">
    <span class="skeleton-shape skeleton-file-name"></span>
    <span class="skeleton-shape skeleton-button"></span>
    <span class="skeleton-shape skeleton-button"></span>
  </div>
  <div class="skeleton-editor-lines" aria-hidden="true">
    <span class="skeleton-shape skeleton-heading"></span>
    <span class="skeleton-shape skeleton-line" style="width:88%"></span>
    <span class="skeleton-shape skeleton-line" style="width:74%"></span>
    <span class="skeleton-shape skeleton-line" style="width:92%"></span>
    <span class="skeleton-shape skeleton-line" style="width:57%"></span>
    <span class="skeleton-shape skeleton-heading skeleton-section"></span>
    <span class="skeleton-shape skeleton-line" style="width:82%"></span>
    <span class="skeleton-shape skeleton-line" style="width:65%"></span>
  </div>
</section>`;

function beginListLoad(placeholder = true) {
  const seq = ++state.listLoadSeq;
  clearTimeout(state.listSkeletonTimer);
  state.listSkeletonTimer = null;
  if (!placeholder) {
    if (els.list.querySelector(".skeleton-list")) els.list.innerHTML = "";
    els.list.removeAttribute("aria-busy");
    return seq;
  }
  if (els.list.querySelector(".skeleton-list")) {
    els.list.setAttribute("aria-busy", "true");
  } else {
    state.listSkeletonTimer = setTimeout(() => {
      if (seq !== state.listLoadSeq) return;
      els.list.innerHTML = skeletonListMarkup;
      els.list.setAttribute("aria-busy", "true");
    }, 140);
  }
  return seq;
}
function finishListLoad(seq) {
  if (seq !== state.listLoadSeq) return false;
  clearTimeout(state.listSkeletonTimer);
  state.listSkeletonTimer = null;
  if (els.list.querySelector(".skeleton-list")) els.list.innerHTML = "";
  els.list.removeAttribute("aria-busy");
  return true;
}
function showEditorSkeleton() {
  if (mobileQuery.matches) document.body.classList.add("mobile-editor");
  els.content.innerHTML = skeletonEditorMarkup;
  els.content.setAttribute("aria-busy", "true");
}
function clearEditorSkeleton() {
  els.content.removeAttribute("aria-busy");
  if (document.getElementById("editorPane")?.classList.contains("skeleton-editor")) {
    renderEmptyEditorPane();
  }
}

async function boot() {
  diag?.record("app.boot.start");
  try {
    state.status = await api("/api/status");
    diag?.setAuthenticated(state.status.webAuthenticated);
    diag?.record("app.boot.status", { state: state.status.webAuthenticated ? "authenticated" : "login" });
    applyLanguageFromStatus();
    applyThemeFromStatus();
    await syncFontStackFromStatus();
    els.version.textContent = state.status.version;
    els.version.setAttribute("aria-label", `${t("versionLabel")} ${state.status.version}`);
    renderHeaderURL();
    els.settings.classList.toggle("hidden", !state.status.webAuthenticated);
    els.settingsMenu.classList.add("hidden");
    updateDiaryButtonVisibility();
    if (state.status.webLoginRequired && !state.status.webAuthenticated) return renderLogin();
    if (!state.status.oauthClientExists) return renderMissingClient();
    if (!state.status.authenticated) return renderAuth();
    if (!state.status.vault.vaultRootId) return renderVaultPicker([{ id: "root", name: isEnglish() ? "My Drive" : "マイドライブ" }]);
    state.path = [{ id: state.status.vault.vaultRootId, name: state.status.vault.vaultRootName }];
    state.navStack = [];
    state.currentNav = null;
    state.listScrollPositions.clear();
    replaceNavState("explorer");
    await renderExplorer();
  } catch (err) {
    finishListLoad(state.listLoadSeq);
    clearEditorSkeleton();
    setStatus(err.message);
  }
}


function cloneNavPath(path = state.path) {
  return Array.isArray(path) ? path.map(item => ({ id: item.id, name: item.name })) : [];
}

function sameNavPath(a, b) {
  if (!Array.isArray(a) || !Array.isArray(b) || a.length !== b.length) return false;
  return a.every((item, i) => item && b[i] && item.id === b[i].id);
}

function currentListScrollKey() {
  if (state.returnView === renderDiaryView) return "diary";
  const current = Array.isArray(state.path) && state.path.length ? state.path[state.path.length - 1] : null;
  return current ? `explorer:${current.id}` : null;
}

function isListVisible() {
  if (!els.list) return false;
  const classes = document.body?.classList;
  if (classes && (classes.contains("mobile-editor") || classes.contains("setup-mode"))) return false;
  return true;
}

function saveListScrollPosition(key = currentListScrollKey()) {
  if (!key || !isListVisible()) return;
  if (!state.listScrollPositions) state.listScrollPositions = new Map();
  state.listScrollPositions.set(key, els.list.scrollTop || 0);
}

function restoreListScrollPosition(key = currentListScrollKey()) {
  if (!key || !els.list || !isListVisible()) return;
  const saved = state.listScrollPositions?.get(key);
  if (typeof saved !== "number") return;
  state.restoringScrollKey = key;
  els.list.scrollTop = saved;
  const finish = () => {
    if (state.restoringScrollKey === key && currentListScrollKey() === key && isListVisible() && els.list) {
      els.list.scrollTop = saved;
    }
    if (state.restoringScrollKey === key) state.restoringScrollKey = null;
  };
  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(finish);
  } else {
    state.restoringScrollKey = null;
  }
}

function makeNavState(kind, extra = {}) {
  state.navSeq = (state.navSeq || 0) + 1;
  return {
    vaultEditNav: true,
    navId: state.navSeq,
    kind,
    path: cloneNavPath(extra.path || state.path),
    returnView: extra.returnView || (state.returnView === renderDiaryView ? "diary" : "explorer"),
    file: extra.file ? { id: extra.file.id, name: extra.file.name } : null,
    parentId: extra.parentId || null
  };
}

function replaceNavState(kind, extra = {}) {
  const entry = makeNavState(kind, extra);
  state.currentNav = entry;
  if (!Array.isArray(state.navStack) || state.navStack.length === 0) {
    state.navStack = [entry];
  } else {
    state.navStack[state.navStack.length - 1] = entry;
  }
  if (typeof window !== "undefined" && window.history && typeof window.history.replaceState === "function") {
    try { window.history.replaceState(entry, ""); } catch {}
  }
  return entry;
}

function pushNavState(kind, extra = {}) {
  const entry = makeNavState(kind, extra);
  if (!Array.isArray(state.navStack)) state.navStack = [];
  state.navStack.push(entry);
  state.currentNav = entry;
  if (typeof window !== "undefined" && window.history && typeof window.history.pushState === "function") {
    try { window.history.pushState(entry, ""); } catch {}
  }
  return entry;
}

function ensureEditorNavState(doc) {
  const extra = {
    returnView: state.returnView === renderDiaryView ? "diary" : "explorer",
    file: doc?.snapshot || null,
    parentId: doc?.parentId || null
  };
  if (state.currentNav?.kind === "editor") {
    return replaceNavState("editor", extra);
  }
  return pushNavState("editor", extra);
}

function popNavToTarget(target) {
  if (!Array.isArray(state.navStack)) state.navStack = [];
  if (target && typeof target.navId === "number") {
    const idx = state.navStack.findIndex(item => item.navId === target.navId);
    if (idx >= 0) {
      state.navStack = state.navStack.slice(0, idx + 1);
      state.currentNav = state.navStack[idx];
      return;
    }
  }
  if (state.navStack.length > 1) {
    state.navStack.pop();
    state.currentNav = state.navStack[state.navStack.length - 1];
  } else if (target) {
    state.navStack = [target];
    state.currentNav = target;
  }
}

function syncHistoryBackToPrevious(expectedKind = null, expectedPath = null) {
  if (!Array.isArray(state.navStack) || state.navStack.length <= 1) return false;
  const prev = state.navStack[state.navStack.length - 2];
  if (expectedKind && prev.kind !== expectedKind) return false;
  if (expectedPath && !sameNavPath(prev.path, expectedPath)) return false;
  state.navStack.pop();
  state.currentNav = prev;
  if (typeof window !== "undefined" && window.history && typeof window.history.back === "function") {
    try { window.history.back(); } catch {}
  }
  return true;
}

function fallbackBackTarget() {
  if (Array.isArray(state.navStack) && state.navStack.length > 1) {
    return state.navStack[state.navStack.length - 2];
  }
  return {
    vaultEditNav: true,
    kind: state.returnView === renderDiaryView ? "diary" : "explorer",
    path: cloneNavPath(state.path)
  };
}

async function applyNavTarget(target) {
  state.fileLoadSeq = (state.fileLoadSeq || 0) + 1;
  if (target.kind === "diary") {
    if (Array.isArray(target.path) && target.path.length) state.path = cloneNavPath(target.path);
    await renderDiaryView();
    return;
  }
  if (target.kind === "explorer") {
    if (Array.isArray(target.path) && target.path.length) state.path = cloneNavPath(target.path);
    await renderExplorer();
    return;
  }
  if (target.kind === "editor") {
    if (target.file && target.parentId) {
      if (Array.isArray(target.path) && target.path.length) state.path = cloneNavPath(target.path);
      state.returnView = target.returnView === "diary" ? renderDiaryView : null;
      await loadFileIntoEditor(target.file, target.parentId, { skipHistory: true });
      return;
    }
    if (!syncHistoryBackToPrevious()) {
      await renderExplorer();
    }
  }
}

async function exitEditorBack() {
  const targetView = state.returnView || renderExplorer;
  const targetKind = targetView === renderDiaryView ? "diary" : "explorer";
  await confirmUnsavedExit(async () => {
    if (state.currentNav?.kind === "editor") {
      if (!syncHistoryBackToPrevious(targetKind)) {
        replaceNavState(targetKind);
      }
    }
    await targetView();
  }, { skipDiaryRefresh: targetView === renderDiaryView });
}

async function handlePopState(event) {
  const incoming = event?.state;
  if (incoming && incoming.vaultEditNav && state.currentNav && incoming.navId === state.currentNav.navId) {
    return;
  }
  if (state.editor) {
    const target = incoming && incoming.vaultEditNav ? incoming : fallbackBackTarget();
    if (state.unsavedExit) {
      if (state.currentNav && typeof window !== "undefined" && window.history && typeof window.history.pushState === "function") {
        try { window.history.pushState(state.currentNav, ""); } catch {}
      }
      return;
    }
    const needsWarningOrWait = hasUnsavedEditorChanges() || !!state.savePromise;
    if (needsWarningOrWait) {
      if (state.currentNav && typeof window !== "undefined" && window.history && typeof window.history.pushState === "function") {
        try { window.history.pushState(state.currentNav, ""); } catch {}
      }
    }
    await confirmUnsavedExit(async () => {
      popNavToTarget(target);
      if (needsWarningOrWait && typeof window !== "undefined" && window.history && typeof window.history.back === "function") {
        try { window.history.back(); } catch {}
      }
      await applyNavTarget(target);
    }, { skipDiaryRefresh: target.kind === "diary" });
    return;
  }
  if (!incoming || !incoming.vaultEditNav) return;
  saveListScrollPosition();
  popNavToTarget(incoming);
  await applyNavTarget(incoming);
}

function renderLogin() {
  showSetupMode();
  setStatus(t("loginRequired"));
  const lan = (state.status.lanUrls || []).map(url => `<code>${escapeHTML(url)}</code>`).join("");
  els.content.innerHTML = `<section class="setup">
    <h1>Web UI Login</h1>
    <p>${escapeHTML(t("loginDescription"))}</p>
    <code>${escapeHTML(state.status.webPasswordFile)}</code>
    <p>${escapeHTML(t("loginLAN"))}</p>
    ${lan || `<p>${escapeHTML(t("noLAN"))}</p>`}
    <form id="loginForm" class="loginform">
      <input id="passwordInput" type="password" autocomplete="current-password" aria-describedby="loginError" placeholder="Password" autofocus>
      <button class="primary" type="submit">${escapeHTML(t("loginSubmit"))}</button>
    </form>
    <p id="loginError" class="loginerror hidden" role="alert" aria-live="assertive"></p>
  </section>`;
  const form = document.getElementById("loginForm");
  const passwordInput = document.getElementById("passwordInput");
  const submitButton = form.querySelector('button[type="submit"]');
  const errorLabel = document.getElementById("loginError");
  const setLoginError = message => {
    errorLabel.textContent = message;
    errorLabel.classList.toggle("hidden", !message);
    if (message) passwordInput.setAttribute("aria-invalid", "true");
    else passwordInput.removeAttribute("aria-invalid");
  };
  passwordInput.addEventListener("input", () => setLoginError(""));
  let submitting = false;
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (submitting) return;
    submitting = true;
    submitButton.disabled = true;
    submitButton.textContent = t("loginSubmitting");
    form.setAttribute("aria-busy", "true");
    setLoginError("");
    try {
      await api("/api/login", { method: "POST", body: JSON.stringify({ password: passwordInput.value }) });
      await boot();
    } catch (err) {
      setLoginError(err.httpStatus === 401 ? t("loginInvalidPassword") : (err.message || String(err)));
      passwordInput.focus();
      passwordInput.select();
    } finally {
      submitting = false;
      submitButton.disabled = false;
      submitButton.textContent = t("loginSubmit");
      form.removeAttribute("aria-busy");
    }
  });
}

function renderMissingClient() {
  showSetupMode();
  setStatus(t("oauthClientMissing"));
  els.content.innerHTML = `<section class="setup">
    ${state.status.setupHtml}
    <button class="primary" id="reloadBtn" type="button">Reload</button>
  </section>`;
  document.getElementById("reloadBtn").addEventListener("click", boot);
}

function renderAuth(message = "") {
  showSetupMode();
  setStatus(message || t("oauthRequired"));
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
    link.innerHTML = `<p><a href="${escapeAttr(result.url)}" target="_blank" rel="noreferrer">${escapeHTML(t("authOpen"))}</a></p>
      <p>${escapeHTML(t("authPasteHelp")).replace("127.0.0.1", "<code>127.0.0.1</code>")}</p>
      <form id="callbackForm" class="callbackform">
        <input id="callbackUrlInput" type="url" inputmode="url" placeholder="http://127.0.0.1:.../oauth2callback?state=...&code=...">
        <button class="primary" type="submit">${escapeHTML(t("authComplete"))}</button>
      </form>`;
    setStatus(t("authOpenStatus"));
    document.getElementById("callbackForm").addEventListener("submit", async event => {
      event.preventDefault();
      const callbackUrl = document.getElementById("callbackUrlInput").value;
      await api("/api/auth/complete", { method: "POST", body: JSON.stringify({ callbackUrl }) });
      setStatus(t("authDone"));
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
  setStatus(t("vaultSelecting", path[path.length - 1].name));
  const loadSeq = beginListLoad();
  let folders;
  try {
    folders = await api(`/api/vault/folders?parent=${encodeURIComponent(path[path.length - 1].id)}`);
  } catch (err) {
    if (finishListLoad(loadSeq)) {
      setStatus(err.message);
      renderEmptyEditorPane();
    }
    return;
  }
  if (!finishListLoad(loadSeq)) return;
  const rows = [];
  rows.push(`<button class="row primary" data-action="select">${escapeHTML(t("vaultSelectCurrent"))}</button>`);
  if (path.length > 1) rows.push(`<button class="row" data-action="parent">${escapeHTML(t("parentFolder"))}</button>`);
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
  const preserveEditor = !!state.editor;
  state.returnView = null;
  if (!preserveEditor) showExplorerMode();
  const current = state.path[state.path.length - 1];
  const folderLabel = state.path.length === 1 ? `${current.name}${t("rootSuffix")}` : current.name;
  setStatus(message || t("currentFolder", folderLabel));
  const parent = state.path.length > 1 ? "1" : "0";
  const isRoot = state.path.length === 1;
  const loadSeq = beginListLoad();
  let entries;
  try {
    if (isRoot) {
      const [listRes, draftsRes, noticeRes] = await Promise.all([
        api(`/api/list?folder=${encodeURIComponent(current.id)}&parent=${parent}`),
        api("/api/drafts"),
        fetchDiaryNotice()
      ]);
      entries = listRes;
      state.drafts = draftsRes;
      state.diaryNotice = noticeRes;
    } else {
      entries = await api(`/api/list?folder=${encodeURIComponent(current.id)}&parent=${parent}`);
      state.drafts = [];
      state.diaryNotice = null;
    }
  } catch (err) {
    if (finishListLoad(loadSeq)) setStatus(err.message);
    throw err;
  }
  if (!finishListLoad(loadSeq)) return;
  renderExplorerEntries(entries, current, preserveEditor);
}

function renderExplorerEntries(entries, current = state.path[state.path.length - 1], preserveEditor = !!state.editor) {
  const leadingSpacer = state.path.length === 1 ? `<div class="row-spacer" aria-hidden="true"></div>` : "";
  const rows = entries.map((entry, i) => {
    const label = explorerLabel(entry, false);
    const compactLabel = explorerLabel(entry, true);
    const icon = explorerIcon(entry.kind);
    return `<button class="row row-${escapeAttr(entry.kind)}" data-index="${i}" title="${escapeAttr(label)}">
      ${icon ? `<span class="rowicon" aria-hidden="true">${escapeHTML(icon)}</span>` : ""}
      <span class="rowlabel rowlabel-full">${escapeHTML(label)}</span>
      <span class="rowlabel rowlabel-compact">${escapeHTML(compactLabel)}</span>
    </button>`;
  });
  els.list.innerHTML = `${leadingSpacer}${rows.join("")}${renderDiaryNotice()}${renderDraftWarning()}`;
  if (typeof restoreListScrollPosition === "function" && current) {
    restoreListScrollPosition(`explorer:${current.id}`);
  }
  if (!preserveEditor) renderEmptyEditorPane();
  els.list.querySelectorAll(".row").forEach(row => {
    row.addEventListener("click", async () => {
      const entry = entries[Number(row.dataset.index)];
      if (entry.kind === "parent") {
        state.path.pop();
        if (!state.editor) {
          if (!syncHistoryBackToPrevious("explorer", state.path)) replaceNavState("explorer");
        }
        await renderExplorer();
        return;
      }
      if (entry.kind === "folder") {
        saveListScrollPosition();
        state.path.push({ id: entry.file.id, name: entry.file.name });
        state.listScrollPositions.set(`explorer:${entry.file.id}`, 0);
        if (!state.editor) pushNavState("explorer");
        await renderExplorer();
        return;
      }
      if (entry.kind === "new-folder") {
        const name = prompt(t("promptFolderName"));
        if (!name) return;
        const result = await api("/api/folder", {
          method: "POST",
          body: JSON.stringify({ parentId: current.id, name })
        });
        await renderExplorer(t("folderCreated", result.name));
        return;
      }
      if (entry.kind === "other") return;
      await confirmUnsavedExit(async () => {
        if (entry.kind === "new-md") {
          renderEditor({ name: "untitled.md", content: "", snapshot: null, parentId: current.id, isNew: true });
        } else if (entry.kind === "md") {
          await loadFileIntoEditor(entry.file, current.id);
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
          if (!confirm(t("discardConfirm"))) return;
          await api(`/api/draft?id=${encodeURIComponent(draft.id)}`, { method: "DELETE" });
          await renderExplorer(t("draftDiscarded", displayMarkdownName(draft.name)));
        }
      });
    });
  });
  const diaryNoticeBtn = els.list.querySelector("[data-diary-notice-open]");
  if (diaryNoticeBtn) {
    diaryNoticeBtn.addEventListener("click", async () => {
      await confirmUnsavedExit(async () => {
        const notice = state.diaryNotice;
        if (!notice) return;
        state.diaryNotice = null;
        await api("/api/diary/notice/dismiss", { method: "POST" });
        await openDiaryFile(notice.file, notice.parentId, renderExplorer);
      });
    });
  }
}

async function fetchDiaryNotice() {
  try {
    const notice = await api("/api/diary/notice");
    return notice && notice.file ? notice : null;
  } catch {
    return null;
  }
}

function renderEditor(doc, options = {}) {
  els.content.removeAttribute("aria-busy");
  diag?.record("editor.open", { state: doc.snapshot ? "existing" : "new" });
  if (!options.skipHistory) {
    if (typeof saveListScrollPosition === "function") saveListScrollPosition();
    if (typeof ensureEditorNavState === "function") ensureEditorNavState(doc);
  }
  state.editor = normalizeEditorDoc(doc);
  if (mobileQuery.matches) document.body.classList.add("mobile-editor");
  let pane = document.getElementById("editorPane");
  if (!pane) {
    renderEmptyEditorPane();
    pane = document.getElementById("editorPane");
  }
  const canReuse = pane.className === "editor" &&
    document.getElementById("fileName") &&
    document.getElementById("text") &&
    state.codeEditor &&
    typeof state.codeEditor.setDoc === "function";

  if (canReuse) {
    const fileName = document.getElementById("fileName");
    fileName.value = state.editor.name;
    fileName.disabled = !!state.savePromise;
    state.codeEditor.setDoc(state.editor.content, {
      placeholderText: t("editorPlaceholder"),
      editable: !state.savePromise
    });
  } else {
    destroyCodeEditor();
    pane.className = "editor";
    pane.innerHTML = `<div class="editorbar">
      <input id="fileName" value="${escapeAttr(state.editor.name)}" aria-label="file name">
      <button class="primary" id="saveBtn" type="button">${escapeHTML(t("save"))}</button>
      <button id="discardBtn" type="button">${escapeHTML(t("back"))}</button>
    </div>
    <div class="editorbody">
      <div id="text" class="code-editor"></div>
    </div>`;
    const fileName = document.getElementById("fileName");
    fileName.addEventListener("input", () => {
      updateEditorStatus();
      scheduleDraftSave();
    });
    fileName.addEventListener("keydown", event => {
      if (event.key !== "Enter" || event.isComposing || event.keyCode === 229) return;
      event.preventDefault();
      state.codeEditor?.focus();
    });
    mountCodeEditor(state.editor.content);
    document.getElementById("saveBtn").addEventListener("click", () => { saveEditor().catch(err => setStatus(err.message)); });
    document.getElementById("discardBtn").addEventListener("click", async () => {
      if (typeof exitEditorBack === "function") {
        await exitEditorBack();
      } else {
        await confirmUnsavedExit(state.returnView || renderExplorer);
      }
    });
  }
  updateEditorStatus();
  updateEditorMetrics();
}

function showExplorerMode() {
  document.body.classList.remove("mobile-editor", "setup-mode");
  if (typeof restoreListScrollPosition === "function") restoreListScrollPosition();
}

function updateDiaryButtonVisibility() {
  const enabled = !!(state.status && state.status.webAuthenticated && state.status.diary && state.status.diary.enabled);
  els.diary.classList.toggle("hidden", !enabled);
}

async function renderDiaryView(message = "", options = {}) {
  const preserveEditor = !!state.editor;
  state.returnView = renderDiaryView;
  if (!preserveEditor) showExplorerMode();
  if (!options.silent) setStatus(message || t("diaryViewTitle"));
  const mySeq = ++state.diaryFetchSeq;
  const loadSeq = beginListLoad(!options.silent);
  let entries;
  try {
    entries = await api(options.refresh ? "/api/diary/list?refresh=1" : "/api/diary/list",
      { silentRequest: !!options.silent });
  } catch (err) {
    if (mySeq !== state.diaryFetchSeq || state.returnView !== renderDiaryView) return;
    if (!finishListLoad(loadSeq)) return;
    state.diaryEntriesCache = null;
    const errorMessage = err.message || t("diaryListMissing");
    renderDiaryRows([]);
    const notice = els.list.querySelector(".diaryempty");
    if (notice) notice.textContent = errorMessage;
    setStatus(errorMessage);
    return;
  }
  if (mySeq !== state.diaryFetchSeq || state.returnView !== renderDiaryView || !finishListLoad(loadSeq)) return;
  state.diaryEntriesCache = entries;
  renderDiaryRows(entries);
}

function sameDiaryEntries(a, b) {
  return Array.isArray(a) && Array.isArray(b) && a.length === b.length &&
    a.every((entry, i) => {
      const other = b[i];
      return entry.file.id === other.file.id &&
        entry.file.name === other.file.name &&
        entry.file.modifiedTime === other.file.modifiedTime &&
        entry.parentId === other.parentId;
    });
}

// Keep locally confirmed Drive writes visible until the listing API sees them.
function mergeDiaryServerEntries(serverEntries) {
  const next = [...serverEntries];
  const now = Date.now();
  for (const [id, pending] of state.diaryOptimisticEntries) {
    if (now - pending.savedAt > 180000) {
      state.diaryOptimisticEntries.delete(id);
      continue;
    }
    const index = next.findIndex(entry => entry.file.id === id);
    if (index >= 0 && next[index].file.name === pending.entry.file.name) {
      state.diaryOptimisticEntries.delete(id);
    } else if (index >= 0) {
      next[index] = pending.entry;
    } else {
      next.push(pending.entry);
    }
  }
  next.sort((a, b) => a.file.name < b.file.name ? 1 : a.file.name > b.file.name ? -1 : 0);
  next.forEach((entry, i) => { entry.dayBoundary = i === next.length - 1 || entry.date !== next[i+1].date; });
  return next;
}

function applySavedDiaryFile(file, parentId) {
  if (state.returnView !== renderDiaryView) return;
  const date = /^(\d{4}-\d{2}-\d{2})(?: \(\d+\))?\.md$/i.exec(file.name)?.[1];
  const entries = Array.isArray(state.diaryEntriesCache) ? [...state.diaryEntriesCache] : [];
  const index = entries.findIndex(entry => entry.file.id === file.id);
  if (index >= 0) entries.splice(index, 1);
  if (date) {
    const entry = { file, parentId, date, dayBoundary: false };
    entries.push(entry);
    state.diaryOptimisticEntries.set(file.id, { entry, savedAt: Date.now() });
  } else {
    state.diaryOptimisticEntries.delete(file.id);
  }
  entries.sort((a, b) => a.file.name < b.file.name ? 1 : a.file.name > b.file.name ? -1 : 0);
  entries.forEach((entry, i) => { entry.dayBoundary = i === entries.length - 1 || entry.date !== entries[i+1].date; });
  state.diaryEntriesCache = entries;
  state.diaryMutationVersion++;
  renderDiaryRows(entries);
}

// Other tabs' updates become visible as the background server cache is refreshed.
setInterval(() => {
  if (state.returnView === renderDiaryView && document.visibilityState === "visible" &&
      !state.savePromise && !state.diaryRefreshInFlight) {
    state.diaryRefreshInFlight = true;
    renderDiaryView("", { silent: true }).finally(() => { state.diaryRefreshInFlight = false; });
  }
}, 12000);

function renderDiaryRows(entries) {
  finishListLoad(state.listLoadSeq);
  const preserveEditor = !!state.editor;
  const backRow = `<button class="row" data-action="back">${escapeHTML(t("diaryBackToExplorer"))}</button>`;
  const createRow = `<button class="row row-new-md" data-action="create-today">＋ ${escapeHTML(t("diaryCreateToday"))}</button>`;
  const rows = entries.map((entry, i) => `<button class="row row-md diary-row${entry.dayBoundary ? " diary-day-divider" : ""}" data-index="${i}" title="${escapeAttr(entry.file.name)}">
      <span class="rowicon" aria-hidden="true">📝</span>
      <span class="rowlabel rowlabel-full">${escapeHTML(entry.file.name)}</span>
      <span class="rowlabel rowlabel-compact">${escapeHTML(entry.file.name)}</span>
    </button>`);
  const emptyNotice = entries.length ? "" : `<p class="diaryempty">${escapeHTML(t("diaryEmpty"))}</p>`;
  els.list.innerHTML = `${backRow}${createRow}${emptyNotice}${rows.join("")}`;
  if (typeof restoreListScrollPosition === "function") restoreListScrollPosition("diary");
  if (!preserveEditor) renderEmptyEditorPane();
  els.list.querySelector('[data-action="back"]').addEventListener("click", async () => {
    saveListScrollPosition("diary");
    if (state.editor) {
      replaceNavState("editor", {
        returnView: "explorer",
        file: state.editor.snapshot,
        parentId: state.editor.parentId
      });
    } else if (state.currentNav?.kind === "diary") {
      if (!syncHistoryBackToPrevious("explorer", state.path)) replaceNavState("explorer");
    }
    await renderExplorer();
  });
  const createButton = els.list.querySelector('[data-action="create-today"]');
  createButton.addEventListener("click", async () => {
    if (state.diaryCreating) return;
    state.diaryCreating = true;
    createButton.disabled = true;
    try {
      await confirmUnsavedExit(async () => {
        const result = await api("/api/diary/create-today", { method: "POST" });
        applySavedDiaryFile(result.file, result.parentId);
        await openDiaryFile(result.file, result.parentId);
        void renderDiaryView(t("diaryCreated", result.file.name));
      });
    } catch (err) {
      setStatus(err.message);
    } finally {
      state.diaryCreating = false;
      if (createButton.isConnected) createButton.disabled = false;
    }
  });
  els.list.querySelectorAll("[data-index]").forEach(row => {
    row.addEventListener("click", async () => {
      await confirmUnsavedExit(async () => {
        const entry = entries[Number(row.dataset.index)];
        await openDiaryFile(entry.file, entry.parentId);
      });
    });
  });
}

async function loadFileIntoEditor(fileMeta, parentId, options = {}) {
  const hasState = typeof state !== "undefined";
  if (typeof saveListScrollPosition === "function") saveListScrollPosition();
  const pushed = hasState && !options.skipHistory && state.currentNav?.kind !== "editor";
  if (!options.skipHistory && typeof ensureEditorNavState === "function") {
    ensureEditorNavState({ snapshot: fileMeta, parentId });
  }
  const loadSeq = hasState ? ++state.fileLoadSeq : 0;
  setStatus(t("loadingFile", fileMeta.name));
  showEditorSkeleton();
  try {
    const file = await api(`/api/file?id=${encodeURIComponent(fileMeta.id)}&parent=${encodeURIComponent(parentId)}`);
    if (hasState && loadSeq !== state.fileLoadSeq) return;
    els.content.removeAttribute("aria-busy");
    renderEditor({ name: file.snapshot.name, content: file.content, snapshot: file.snapshot, parentId, isNew: false }, { skipHistory: true });
  } catch (err) {
    if (hasState && loadSeq !== state.fileLoadSeq) return;
    clearEditorSkeleton();
    if (pushed && !state.editor && state.currentNav?.kind === "editor" && typeof syncHistoryBackToPrevious === "function") {
      syncHistoryBackToPrevious();
    }
    showExplorerMode();
    setStatus(err.message);
    throw err;
  }
}

async function openDiaryFile(fileMeta, parentId, returnView = renderDiaryView) {
  state.returnView = returnView;
  await loadFileIntoEditor(fileMeta, parentId);
}

function showDiarySettingsDialog() {
  const dialog = ensureDiarySettingsDialog();
  renderDiarySettingsFields(dialog);
  dialog.classList.remove("hidden");
  document.body.classList.add("modal-open");
  dialog.querySelector("#diaryEnableInput")?.focus();
}

function ensureDiarySettingsDialog() {
  let dialog = document.getElementById("diarySettingsDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "diarySettingsDialog";
  dialog.className = "modal hidden";
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true" data-diary-close></div>
  <section class="modalpanel diarypanel" role="dialog" aria-modal="true" aria-labelledby="diarySettingsTitle">
    <div class="diaryhead">
      <h2 id="diarySettingsTitle">${escapeHTML(t("diarySettingsTitle"))}</h2>
      <button class="iconbtn" type="button" aria-label="${escapeAttr(t("close"))}" title="${escapeAttr(t("close"))}" data-diary-close>×</button>
    </div>
    <form data-diary-form>
      <div class="diaryfield">
        <div class="diarytogglerow">
          <label class="toggleswitch">
            <input type="checkbox" id="diaryEnableInput">
            <span class="toggleslider" aria-hidden="true"></span>
          </label>
          <label for="diaryEnableInput">${escapeHTML(t("diaryEnableLabel"))}</label>
        </div>
        <p class="diaryfielddesc">${escapeHTML(t("diaryEnableDesc"))}</p>
      </div>
      <div class="diaryfield">
        <label for="diaryRootFolderInput">${escapeHTML(t("diaryRootFolderLabel"))}</label>
        <div class="diaryfieldrow">
          <input id="diaryRootFolderInput" type="text" placeholder="diary">
          <button type="button" class="ghost" id="diaryRootFolderBrowseBtn">${escapeHTML(t("browse"))}</button>
        </div>
        <p class="diaryfielddesc">${escapeHTML(t("diaryRootFolderDesc"))}</p>
      </div>
      <div class="diaryfield">
        <label for="diaryTemplateInput">${escapeHTML(t("diaryTemplateLabel"))}</label>
        <input id="diaryTemplateInput" type="text" placeholder="templates/diary.md">
        <p class="diaryfielddesc">${escapeHTML(t("diaryTemplateDesc"))}</p>
      </div>
      <div class="modalstatus" data-diary-status></div>
      <div class="modalactions">
        <button class="primary" type="submit">${escapeHTML(t("save"))}</button>
      </div>
    </form>
  </section>`;
  dialog.addEventListener("click", event => {
    if (!event.target.closest("[data-diary-close]") || state.diarySettingsSaving) return;
    closeDiarySettingsDialog();
  });
  dialog.addEventListener("keydown", event => {
    if (event.key !== "Escape" || state.diarySettingsSaving) return;
    event.preventDefault();
    closeDiarySettingsDialog();
  });
  dialog.querySelector("[data-diary-form]").addEventListener("submit", event => {
    event.preventDefault();
    saveDiarySettingsForm(dialog);
  });
  dialog.querySelector("#diaryRootFolderBrowseBtn").addEventListener("click", () => {
    showDiaryFolderPickerDialog();
  });
  document.body.appendChild(dialog);
  return dialog;
}

function renderDiarySettingsFields(dialog) {
  const settings = state.status?.diary || {};
  dialog.querySelector("#diaryEnableInput").checked = !!settings.enabled;
  dialog.querySelector("#diaryRootFolderInput").value = settings.rootFolder || "diary";
  dialog.querySelector("#diaryTemplateInput").value = settings.templateFile || "";
  dialog.querySelector("[data-diary-status]").textContent = "";
}

async function saveDiarySettingsForm(dialog) {
  if (state.diarySettingsSaving) return;
  state.diarySettingsSaving = true;
  setDiarySettingsBusy(dialog, true, t("saving"));
  const payload = {
    enabled: dialog.querySelector("#diaryEnableInput").checked,
    rootFolder: dialog.querySelector("#diaryRootFolderInput").value,
    templateFile: dialog.querySelector("#diaryTemplateInput").value
  };
  try {
    const result = await api("/api/diary/settings", { method: "POST", body: JSON.stringify(payload) });
    state.status = { ...(state.status || {}), diary: result.settings };
    updateDiaryButtonVisibility();
    renderDiarySettingsFields(dialog);
    dialog.querySelector("[data-diary-status]").textContent = t("diarySettingsSaved");
    setStatus(t("diarySettingsSaved"));
  } catch (err) {
    dialog.querySelector("[data-diary-status]").textContent = err.message;
    setStatus(err.message);
  } finally {
    state.diarySettingsSaving = false;
    setDiarySettingsBusy(dialog, false, dialog.querySelector("[data-diary-status]").textContent);
  }
}

function setDiarySettingsBusy(dialog, busy, message) {
  dialog.querySelectorAll("button, input").forEach(el => {
    el.disabled = busy;
  });
  dialog.querySelector("[data-diary-status]").textContent = message;
}

function closeDiarySettingsDialog() {
  const dialog = document.getElementById("diarySettingsDialog");
  if (!dialog) return;
  dialog.classList.add("hidden");
  document.body.classList.remove("modal-open");
}

function ensureDiaryFolderPickerDialog() {
  let dialog = document.getElementById("diaryFolderPickerDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "diaryFolderPickerDialog";
  dialog.className = "modal hidden";
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true" data-diaryfolder-close></div>
  <section class="modalpanel diaryfolderpanel" role="dialog" aria-modal="true" aria-labelledby="diaryFolderPickerTitle">
    <div class="diaryhead">
      <h2 id="diaryFolderPickerTitle">${escapeHTML(t("diaryFolderPickerTitle"))}</h2>
      <button class="iconbtn" type="button" aria-label="${escapeAttr(t("close"))}" title="${escapeAttr(t("close"))}" data-diaryfolder-close>×</button>
    </div>
    <div class="modalstatus" data-diaryfolder-status></div>
    <div class="list diaryfolderlist" data-diaryfolder-list></div>
  </section>`;
  dialog.addEventListener("click", event => {
    if (!event.target.closest("[data-diaryfolder-close]")) return;
    closeDiaryFolderPickerDialog();
  });
  dialog.addEventListener("keydown", event => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    closeDiaryFolderPickerDialog();
  });
  document.body.appendChild(dialog);
  return dialog;
}

function closeDiaryFolderPickerDialog() {
  const dialog = document.getElementById("diaryFolderPickerDialog");
  if (!dialog) return;
  dialog.classList.add("hidden");
  document.body.classList.remove("modal-open");
}

async function showDiaryFolderPickerDialog() {
  const dialog = ensureDiaryFolderPickerDialog();
  dialog.classList.remove("hidden");
  document.body.classList.add("modal-open");
  const vault = state.status.vault;
  await renderDiaryFolderPicker(dialog, [{ id: vault.vaultRootId, name: vault.vaultRootName }]);
}

async function renderDiaryFolderPicker(dialog, path) {
  const statusEl = dialog.querySelector("[data-diaryfolder-status]");
  const listEl = dialog.querySelector("[data-diaryfolder-list]");
  const current = path[path.length - 1];
  statusEl.textContent = t("currentFolder", path.length === 1 ? `${current.name}${t("rootSuffix")}` : current.name);
  let folders;
  try {
    folders = await api(`/api/diary/folders?parent=${encodeURIComponent(current.id)}`);
  } catch (err) {
    statusEl.textContent = err.message;
    return;
  }
  const rows = [];
  const selectLabel = path.length === 1 ? t("diaryFolderSelectRoot") : t("diaryFolderSelectHere");
  rows.push(`<button type="button" class="row primary" data-action="select">${escapeHTML(selectLabel)}</button>`);
  if (path.length > 1) rows.push(`<button type="button" class="row" data-action="parent">${escapeHTML(t("parentFolder"))}</button>`);
  for (const folder of folders) {
    rows.push(`<button type="button" class="row" data-action="folder" data-id="${escapeAttr(folder.id)}" data-name="${escapeAttr(folder.name)}">📁 ${escapeHTML(folder.name)}</button>`);
  }
  listEl.innerHTML = rows.join("");
  listEl.querySelectorAll(".row").forEach(row => {
    row.addEventListener("click", async () => {
      const action = row.dataset.action;
      if (action === "select") {
        const relPath = path.length === 1 ? "." : path.slice(1).map(p => p.name).join("/");
        document.getElementById("diaryRootFolderInput").value = relPath;
        closeDiaryFolderPickerDialog();
      } else if (action === "parent") {
        await renderDiaryFolderPicker(dialog, path.slice(0, -1));
      } else {
        await renderDiaryFolderPicker(dialog, [...path, { id: row.dataset.id, name: row.dataset.name }]);
      }
    });
  });
}

function showSetupMode() {
  beginListLoad(false);
  els.content.removeAttribute("aria-busy");
  document.body.classList.remove("mobile-editor");
  document.body.classList.add("setup-mode");
  els.list.innerHTML = "";
}

function renderEmptyEditorPane() {
  els.content.removeAttribute("aria-busy");
  destroyCodeEditor();
  els.content.innerHTML = `<section id="editorPane" class="empty"></section>`;
}

function mountCodeEditor(content) {
  const host = document.getElementById("text");
  if (!host) return;
  if (!globalThis.VaultEditEditor || typeof globalThis.VaultEditEditor.createEditor !== "function") {
    host.textContent = t("editorLoadError");
    return;
  }
  state.codeEditor = globalThis.VaultEditEditor.createEditor({
    parent: host,
    doc: content,
    placeholderText: t("editorPlaceholder"),
    onChange: scheduleDraftSave
  });
}

function destroyCodeEditor() {
  if (!state.codeEditor) return;
  diag?.record("editor.destroy", { revision: diag?.revision || 0 });
  state.codeEditor.destroy();
  state.codeEditor = null;
}

function clearEditorState() {
  destroyCodeEditor();
  state.editor = null;
}

function getEditorContent() {
  return state.codeEditor ? state.codeEditor.getValue() : state.editor?.content || "";
}

async function confirmUnsavedExit(action, options = {}) {
  if (state.savePromise) {
    try { await state.savePromise; } catch (err) { setStatus(err.message); return false; }
  }
  if (!state.editor) {
    await action();
    return true;
  }
  if (!hasUnsavedEditorChanges()) {
    await discardCurrentEditor(options);
    await action();
    return true;
  }
  if (state.unsavedExit) return false;
  return showUnsavedExitDialog(action, options);
}

function showUnsavedExitDialog(action, options = {}) {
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
      setUnsavedExitBusy(dialog, true, mode === "save" ? t("saving") : t("exiting"));
      try {
        if (mode === "save") {
          await saveEditor({ refresh: false });
          clearEditorState();
        } else {
          await discardCurrentEditor(options);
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
    <h2 id="unsavedExitTitle">${escapeHTML(t("unsavedTitle"))}</h2>
    <div class="modalstatus" data-unsaved-status></div>
    <div class="modalactions">
      <button class="primary" type="button" data-unsaved-action="save">${escapeHTML(t("saveAndExit"))}</button>
      <button class="danger" type="button" data-unsaved-action="discard">${escapeHTML(t("discardAndExit"))}</button>
      <button type="button" data-unsaved-action="cancel">${escapeHTML(t("cancel"))}</button>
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

async function discardCurrentEditor(options = {}) {
  diag?.record("editor.discard.start", { pending: diag?.activeDrafts || 0 });
  const editor = state.editor;
  if (!editor) return;
  const refreshDiary = !options.skipDiaryRefresh && state.returnView === renderDiaryView;
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  if (state.draftPromise) await state.draftPromise;
  await api(`/api/draft?id=${encodeURIComponent(editor.draftId)}`, { method: "DELETE" });
  state.diaryEntriesCache = null;
  clearEditorState();
  if (refreshDiary) await renderDiaryView("", { refresh: true });
}

function hasUnsavedEditorChanges() {
  const payload = currentDraftPayload();
  if (!payload) return false;
  return payload.name !== payload.originalName || payload.content !== payload.originalContent;
}

function setSaveBusy(busy) {
  const save = document.getElementById("saveBtn");
  const discard = document.getElementById("discardBtn");
  const pane = document.getElementById("editorPane");
  if (save) {
    save.disabled = busy;
    save.textContent = busy ? t("saving") : t("save");
    save.setAttribute("aria-busy", String(busy));
  }
  if (discard) discard.disabled = busy;
  const fileName = document.getElementById("fileName");
  if (fileName) fileName.disabled = busy;
  state.codeEditor?.setEditable?.(!busy);
  if (pane) pane.setAttribute("aria-busy", String(busy));
}

function saveEditor(options = {}) {
  if (state.savePromise) return state.savePromise;
  setSaveBusy(true);
  setStatus(t("savingFile", displayMarkdownName(document.getElementById("fileName")?.value || state.editor?.name || "")));
  const promise = performSaveEditor(options)
    .catch(err => { setStatus(err.message); throw err; })
    .finally(() => { state.savePromise = null; setSaveBusy(false); });
  state.savePromise = promise;
  return promise;
}

async function performSaveEditor(options = {}) {
  const saveOperationId = diag?.id() || "";
  diag?.record("editor.save.start", {
    operationId: saveOperationId, revision: diag?.revision || 0,
    pending: diag?.activeDrafts || 0
  });
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  if (state.draftPromise) {
    diag?.record("editor.save.waitdraft.start", { operationId: saveOperationId, pending: diag?.activeDrafts || 0 });
    await state.draftPromise;
    diag?.record("editor.save.waitdraft.finish", { operationId: saveOperationId, pending: diag?.activeDrafts || 0 });
  }
  const editor = state.editor;
  if (!editor) return null;
  const name = document.getElementById("fileName").value;
  const content = getEditorContent();
  const wasNew = !editor.snapshot;
  setStatus(t("savingFile", displayMarkdownName(name)));
  const returnView = state.returnView || renderExplorer;
  const currentFolder = Array.isArray(state.path) && state.path.length ? state.path[state.path.length - 1] : null;
  const wantRefresh = options.refresh !== false;
  const refreshView = !wantRefresh ? "" : (returnView === renderDiaryView ? "diary" : "explorer");
  const result = await api("/api/save", {
    diagOperationId: saveOperationId,
    method: "POST",
    body: JSON.stringify({
      parentId: editor.parentId,
      name,
      content,
      snapshot: editor.snapshot,
      clientMutationId: editor.mutationId,
      draftId: editor.draftId || "",
      refreshView,
      refreshFolderId: refreshView === "explorer" && currentFolder ? currentFolder.id : "",
      refreshParent: refreshView === "explorer" && Array.isArray(state.path) && state.path.length > 1
    })
  });
  const message = saveStatus(result, wasNew);
  const savedName = result.name || result.file.name;
  document.getElementById("fileName").value = savedName;
  // Finalize the returned file ID before unrelated draft/list network calls.
  // A transient failure there must not trigger another new-file create.
  state.editor = {
    ...editor,
    name: savedName,
    draftId: `file:${result.file.id}`,
    originalName: savedName,
    originalContent: content,
    snapshot: {
      id: result.file.id,
      parentId: editor.parentId,
      name: savedName,
      modifiedTime: result.file.modifiedTime,
      md5Checksum: result.file.md5Checksum
    },
    isNew: false,
    mutationId: newDraftID()
  };
  if (!result.draftDeleted && editor.draftId) {
    try {
      await api(`/api/draft?id=${encodeURIComponent(editor.draftId)}`, { method: "DELETE" });
    } catch (err) {
      diag?.record("draft.cleanup.error", { operationId: saveOperationId, errorName: err?.name || "Error" });
    }
  }
  if (!wantRefresh) {
    setStatus(message);
  } else if (result.refreshError) {
    diag?.record("list.refresh.error", { errorName: "RefreshError" });
    setStatus(message + " (" + t("listRefreshFailed") + ": " + result.refreshError + ")");
  } else if (refreshView === "diary" && Array.isArray(result.diaryEntries)) {
    state.diaryEntriesCache = result.diaryEntries;
    renderDiaryRows(result.diaryEntries);
    setStatus(message);
  } else if (refreshView === "explorer" && Array.isArray(result.explorerEntries)) {
    if (Array.isArray(result.drafts)) state.drafts = result.drafts;
    if (result.diaryNotice) state.diaryNotice = result.diaryNotice.file ? result.diaryNotice : null;
    renderExplorerEntries(result.explorerEntries, currentFolder, true);
    setStatus(message);
  } else {
    try {
      await returnView(message);
    } catch (err) {
      diag?.record("list.refresh.error", { errorName: err?.name || "Error" });
      if (err.code === oauthReauthRequiredCode) throw err;
      setStatus(message + " (" + t("listRefreshFailed") + ")");
    }
  }
  diag?.record("editor.save.finish", { operationId: saveOperationId, revision: diag?.revision || 0 });
  return { result, message, wasNew };
}

function updateEditorStatus() {
  if (state.savePromise) return;
  const input = document.getElementById("fileName");
  if (!input || !state.editor) return;
  const name = displayMarkdownName(input.value);
  setStatus(state.editor.snapshot ? t("editing", name) : t("creating", name));
}

function displayMarkdownName(name) {
  const trimmed = String(name || "").trim();
  if (!trimmed) return t("untitled");
  return /\.md$/i.test(trimmed) ? trimmed : `${trimmed}.md`;
}

function explorerLabel(entry, compact) {
  if (isEnglish()) {
    if (entry.kind === "parent") return t("upCompact");
    if (entry.kind === "new-folder") return t("newFolderCompact");
    if (entry.kind === "new-md") return t("newMDCompact");
    return entry.name;
  }
  if (!compact) return entry.name;
  if (entry.kind === "parent") return t("upCompact");
  if (entry.kind === "new-folder") return t("newFolderCompact");
  if (entry.kind === "new-md") return t("newMDCompact");
  return entry.name;
}

function explorerIcon(kind) {
  if (kind === "folder") return "📁";
  if (kind === "md") return "📝";
  if (kind === "other") return "□";
  return "";
}

function discardStatus() {
  const name = displayMarkdownName(document.getElementById("fileName")?.value || state.editor?.name || "");
  return t("discarded", name);
}

function saveStatus(result, wasNew) {
  if (result.conflict) {
    return wasNew
      ? t("duplicateCreated", result.name)
      : t("conflictSaved", result.name);
  }
  return wasNew || result.created ? t("created", result.name) : t("saved", result.name);
}

function updateEditorMetrics() {
  const scroller = document.querySelector("#text .cm-scroller");
  if (!scroller) return;
  const scrollbarWidth = Math.max(0, scroller.offsetWidth - scroller.clientWidth);
  const scrollbarHeight = Math.max(0, scroller.offsetHeight - scroller.clientHeight);
  document.documentElement.style.setProperty("--editor-scrollbar-width", `${scrollbarWidth}px`);
  document.documentElement.style.setProperty("--editor-scrollbar-height", `${scrollbarHeight}px`);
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
    originalContent: doc.originalContent ?? content,
    mutationId: doc.mutationId || newDraftID()
  };
}

function currentDraftPayload() {
  if (!state.editor) return null;
  const fileName = document.getElementById("fileName");
  if (!fileName || !state.codeEditor) return null;
  return {
    id: state.editor.draftId,
    parentId: state.editor.parentId,
    name: fileName.value,
    content: getEditorContent(),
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
  const revision = diag?.editorChanged() || 0;
  clearTimeout(state.draftTimer);
  diag?.record("draft.timer.scheduled", { revision, pending: diag?.activeDrafts || 0 });
  state.draftTimer = setTimeout(() => saveDraft(false), 700);
}

function flushDraft(useBeacon) {
  diag?.record("draft.flush", { state: useBeacon ? "beacon" : "regular", pending: diag?.activeDrafts || 0 });
  clearTimeout(state.draftTimer);
  state.draftTimer = null;
  saveDraft(useBeacon);
}

function saveDraft(useBeacon) {
  const payload = currentDraftPayload();
  if (!payload) return;
  const body = JSON.stringify(payload);
  const draftOperationId = diag?.id() || "";
  if (useBeacon && navigator.sendBeacon) {
    const queued = navigator.sendBeacon("/api/draft", new Blob([body], { type: "application/json" }));
    diag?.record("draft.beacon", { operationId: draftOperationId, state: queued ? "queued" : "rejected", bytes: body.length });
    return;
  }
  if (useBeacon) {
    diag?.record("draft.keepalive.start", { operationId: draftOperationId, bytes: body.length });
    fetch("/api/draft", { method: "POST", headers: { "Content-Type": "application/json" }, body, keepalive: true })
      .then(response => diag?.record("draft.keepalive.finish", { operationId: draftOperationId, httpStatus: response.status }))
      .catch(err => diag?.record("draft.keepalive.error", { operationId: draftOperationId, errorName: err?.name || "Error" }));
    return;
  }
  const started = performance.now();
  diag?.draftStarted(draftOperationId, body.length);
  state.draftPromise = api("/api/draft", { method: "POST", body, diagOperationId: draftOperationId })
    .then(() => diag?.draftFinished(draftOperationId, performance.now() - started, "ok"))
    .catch(err => {
      diag?.draftFinished(draftOperationId, performance.now() - started, "failed", err?.name || "Error");
      setStatus(err.message);
    })
    .finally(() => {
      diag?.record("draft.promise.cleared", { operationId: draftOperationId, pending: diag?.activeDrafts || 0 });
      state.draftPromise = null;
    });
}

function renderDiaryNotice() {
  if (!state.diaryNotice) return "";
  const name = displayMarkdownName(state.diaryNotice.file.name);
  return `<div class="diarynoticebox">
    <button type="button" class="diarynoticebtn" data-diary-notice-open>
      <span class="rowicon" aria-hidden="true">📔</span>
      <span>${escapeHTML(t("diaryAutoCreated", name))}</span>
    </button>
  </div>`;
}

function renderDraftWarning() {
  const drafts = state.editor
    ? state.drafts.filter(draft => draft.id !== state.editor.draftId)
    : state.drafts;
  if (!drafts.length) return "";
  const hasChanged = drafts.some(draft => draft.snapshot);
  const hasNew = drafts.some(draft => !draft.snapshot);
  const title = hasChanged && hasNew
    ? t("draftBoth")
    : hasNew
      ? t("draftNew")
      : t("draftChanged");
  const items = drafts.map(draft => `<div class="draftitem">
    <div>
      <strong>${escapeHTML(displayMarkdownName(draft.name))}</strong>
    </div>
    <div class="draftactions">
      <button type="button" data-draft-action="open" data-id="${escapeAttr(draft.id)}">${escapeHTML(t("open"))}</button>
      <button class="primary" type="button" data-draft-action="save" data-id="${escapeAttr(draft.id)}">${escapeHTML(t("save"))}</button>
      <button type="button" data-draft-action="discard" data-id="${escapeAttr(draft.id)}">${escapeHTML(t("discard"))}</button>
    </div>
  </div>`).join("");
  return `<div class="draftbox">
    <h2>${title}</h2>
    ${items}
  </div>`;
}

async function api(path, options = {}) {
  const { diagOperationId = "", silentRequest = false, ...fetchOptions } = options;
  const requestId = diag?.id() || "";
  const started = performance.now();
  const route = path.split("?")[0].replaceAll("/", ".");
  let httpStatus = 0;
  let requestState = "finished";
  if (!silentRequest) startLoading();
  diag?.record("http.request.start", {
    operationId: diagOperationId, requestId, category: route,
    pending: state.pendingRequests
  });
  const slowTimer = setTimeout(() => diag?.record("http.request.slow", {
    operationId: diagOperationId, requestId, category: route,
    elapsedMs: performance.now() - started, pending: state.pendingRequests
  }), 10000);
  try {
    const response = await fetch(path, {
      ...fetchOptions,
      headers: {
        "Content-Type": "application/json",
        "X-Vault-Request-ID": requestId,
        "X-Vault-Session-ID": diag?.sessionId || "",
        ...(diagOperationId ? { "X-Vault-Operation-ID": diagOperationId } : {}),
        ...(fetchOptions.headers || {})
      }
    });
    httpStatus = response.status;
    diag?.record("http.response.headers", {
      operationId: diagOperationId, requestId, category: route,
      elapsedMs: performance.now() - started, httpStatus
    });
    const data = await response.json();
    if (!response.ok) {
      requestState = "http_error";
      const err = new Error(data.error || response.statusText);
      err.httpStatus = response.status;
      err.code = data.code || "";
      if (response.status === 401 && data.code === oauthReauthRequiredCode) {
        handleOAuthReauthRequired(err.message);
      } else if (response.status === 401 && path !== "/api/login") {
        diag?.setAuthenticated(false);
        state.status = {
          ...(state.status || {}),
          webLoginRequired: true,
          webAuthenticated: false
        };
        clearEditorState();
        renderLogin();
      }
      throw err;
    }
    return data;
  } catch (err) {
    if (requestState !== "http_error") requestState = "network_error";
    diag?.record("http.request.error", {
      operationId: diagOperationId, requestId, category: route,
      httpStatus, errorName: err?.name || "Error", elapsedMs: performance.now() - started
    });
    throw err;
  } finally {
    clearTimeout(slowTimer);
    if (!silentRequest) stopLoading();
    diag?.record("http.request.finish", {
      operationId: diagOperationId, requestId, category: route,
      state: requestState, httpStatus, elapsedMs: performance.now() - started,
      pending: state.pendingRequests
    });
  }
}

function handleOAuthReauthRequired(message) {
  flushDraft(true);
  const dialog = document.getElementById("unsavedExitDialog");
  if (dialog) dialog.remove();
  const themeDialog = document.getElementById("themeDialog");
  if (themeDialog) themeDialog.remove();
  const fontDialog = document.getElementById("fontDialog");
  if (fontDialog) state.fontDrag?.cancel?.();
  if (fontDialog) fontDialog.remove();
  const versionDialog = document.getElementById("versionDialog");
  if (versionDialog) versionDialog.remove();
  document.body.classList.remove("modal-open");
  state.unsavedExit = null;
  state.themeSaving = false;
  state.fontDialogOrder = null;
  state.fontDrag = null;
  clearEditorState();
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

function currentLanguage() {
  return languageChoices.has(state.status?.language) ? state.status.language : defaultLanguage;
}

function isEnglish() {
  return currentLanguage() === "en";
}

function t(key, ...args) {
  const value = (text[currentLanguage()] || text[defaultLanguage])[key] ?? text[defaultLanguage][key] ?? key;
  return typeof value === "function" ? value(...args) : value;
}

function applyLanguageFromStatus() {
  if (!languageChoices.has(state.status?.language)) {
    state.status = { ...(state.status || {}), language: defaultLanguage };
  }
  applyStaticLanguage();
}

function applyStaticLanguage() {
  document.documentElement.lang = currentLanguage();
  els.version.setAttribute("aria-label", `${t("versionLabel")} ${state.status?.version || ""}`.trim());
  els.version.setAttribute("title", t("versionLabel"));
  els.settings.setAttribute("aria-label", t("settings"));
  els.settings.setAttribute("title", t("settings"));
  els.font.textContent = t("font");
  els.theme.textContent = t("theme");
  els.logout.textContent = t("logout");
  els.resetOAuth.textContent = t("resetOAuth");
  els.resetVault.textContent = t("resetVault");
  els.languageButtons.forEach(button => {
    const selected = button.dataset.languageChoice === currentLanguage();
    button.classList.toggle("active", selected);
    button.setAttribute("aria-pressed", selected ? "true" : "false");
  });
  updateEditorButtons();
  updateOpenDialogsLanguage();
}

function updateEditorButtons() {
  const save = document.getElementById("saveBtn");
  const discard = document.getElementById("discardBtn");
  if (save) save.textContent = state.savePromise ? t("saving") : t("save");
  if (discard) discard.textContent = t("back");
}

function updateOpenDialogsLanguage() {
  const unsaved = document.getElementById("unsavedExitDialog");
  if (unsaved) unsaved.remove();
  const version = document.getElementById("versionDialog");
  if (version) version.remove();
  const theme = document.getElementById("themeDialog");
  if (theme) theme.remove();
  const font = document.getElementById("fontDialog");
  if (font) {
    state.fontDrag?.cancel?.();
    font.remove();
    state.fontDialogOrder = null;
    state.fontDrag = null;
  }
  const diarySettings = document.getElementById("diarySettingsDialog");
  if (diarySettings) diarySettings.remove();
  if (!document.querySelector(".modal:not(.hidden)")) document.body.classList.remove("modal-open");
}

async function selectLanguage(language) {
  const next = languageChoices.has(language) ? language : defaultLanguage;
  if (state.languageSaving || next === currentLanguage()) return;
  state.languageSaving = true;
  try {
    const result = await api("/api/language", { method: "POST", body: JSON.stringify({ id: next }) });
    state.status = {
      ...(state.status || {}),
      language: result.language,
      languages: Array.isArray(result.languages) ? result.languages : state.status?.languages
    };
    applyStaticLanguage();
    setStatus(t("languageChanged"));
    if (state.editor) {
      updateEditorStatus();
    } else {
      await boot();
    }
  } catch (err) {
    setStatus(err.message);
  } finally {
    state.languageSaving = false;
  }
}

function showVersionDialog() {
  const dialog = ensureVersionDialog();
  renderVersionChanges(dialog);
  dialog.classList.remove("hidden");
  document.body.classList.add("modal-open");
  dialog.querySelector("[data-version-close]")?.focus();
  startCpuTempPolling();
}

let cpuTempTimer = null;

function startCpuTempPolling() {
  stopCpuTempPolling();
  fetchCpuTemp();
  cpuTempTimer = setInterval(fetchCpuTemp, 1000);
}

function stopCpuTempPolling() {
  if (cpuTempTimer === null) return;
  clearInterval(cpuTempTimer);
  cpuTempTimer = null;
}

async function fetchCpuTemp() {
  const el = document.querySelector("[data-cpu-temp]");
  if (!el) return;
  try {
    const response = await fetch("/api/system/cpu-temp", {
      headers: { "Content-Type": "application/json" }
    });
    const data = await response.json();
    if (!response.ok || !data.available || typeof data.celsius !== "number") {
      el.classList.add("hidden");
      stopCpuTempPolling();
      return;
    }
    el.textContent = t("cpuTemp", data.celsius);
    el.classList.remove("hidden");
  } catch {
    el.classList.add("hidden");
  }
}

function ensureVersionDialog() {
  let dialog = document.getElementById("versionDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "versionDialog";
  dialog.className = "modal hidden";
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true" data-version-close></div>
  <section class="modalpanel versionpanel" role="dialog" aria-modal="true" aria-labelledby="versionTitle">
    <div class="versiontop">
      <p class="cputemp hidden" data-cpu-temp></p>
      <div class="versionhead">
        <h2 id="versionTitle">${escapeHTML(t("versionTitle"))}</h2>
        <button class="iconbtn" type="button" aria-label="${escapeAttr(t("close"))}" title="${escapeAttr(t("close"))}" data-version-close>×</button>
      </div>
    </div>
    <div class="changeloglist" data-version-list></div>
  </section>`;
  dialog.addEventListener("click", event => {
    if (!event.target.closest("[data-version-close]")) return;
    closeVersionDialog();
  });
  dialog.addEventListener("keydown", event => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    closeVersionDialog();
  });
  document.body.appendChild(dialog);
  return dialog;
}

function renderVersionChanges(dialog) {
  const notes = Array.isArray(state.status?.changelog) ? state.status.changelog : [];
  const list = dialog.querySelector("[data-version-list]");
  if (!notes.length) {
    list.innerHTML = `<p class="modalstatus">${escapeHTML(t("changelogMissing"))}</p>`;
    return;
  }
  list.innerHTML = notes.map(note => {
    const changes = Array.isArray(note.changes) ? note.changes : [];
    return `<section class="releaseitem">
      <h3>${escapeHTML(note.version || "")}<span>${escapeHTML(note.date || "")}</span></h3>
      <ul>${changes.map(change => `<li>${escapeHTML(change)}</li>`).join("")}</ul>
    </section>`;
  }).join("");
}

function closeVersionDialog() {
  const dialog = document.getElementById("versionDialog");
  if (!dialog) return;
  stopCpuTempPolling();
  dialog.classList.add("hidden");
  document.body.classList.remove("modal-open");
  els.version.focus();
}

function startSidebarResize(event) {
  if (mobileQuery.matches || event.button !== 0) return;
  event.preventDefault();
  els.sidebarResize.setPointerCapture(event.pointerId);
  document.body.classList.add("resizing-sidebar");

  const onPointerMove = moveEvent => {
    saveSidebarWidth(sidebarWidthFromPointer(moveEvent));
  };
  const stop = () => {
    els.sidebarResize.removeEventListener("pointermove", onPointerMove);
    els.sidebarResize.removeEventListener("pointerup", stop);
    els.sidebarResize.removeEventListener("pointercancel", stop);
    document.body.classList.remove("resizing-sidebar");
  };

  els.sidebarResize.addEventListener("pointermove", onPointerMove);
  els.sidebarResize.addEventListener("pointerup", stop);
  els.sidebarResize.addEventListener("pointercancel", stop);
  saveSidebarWidth(sidebarWidthFromPointer(event));
}

function sidebarWidthFromPointer(event) {
  const shellLeft = els.shell?.getBoundingClientRect().left || 0;
  return event.clientX - shellLeft;
}

function loadSidebarWidth() {
  try {
    const saved = Number.parseInt(localStorage.getItem(sidebarWidthStorageKey), 10);
    return Number.isFinite(saved) ? saved : 0;
  } catch {
    return 0;
  }
}

function saveSidebarWidth(width) {
  const next = clampSidebarWidth(width);
  try {
    localStorage.setItem(sidebarWidthStorageKey, String(next));
  } catch {}
  applySidebarWidth(next);
}

function applySidebarWidth(width) {
  if (!els.shell) return;
  if (mobileQuery.matches) {
    els.shell.style.removeProperty("--sidebar-width");
    updateEditorMetrics();
    return;
  }
  const next = clampSidebarWidth(width || 360);
  els.shell.style.setProperty("--sidebar-width", `${next}px`);
  if (els.sidebarResize) {
    els.sidebarResize.setAttribute("aria-valuemin", String(sidebarMinWidth));
    els.sidebarResize.setAttribute("aria-valuemax", String(clampSidebarWidth(Number.MAX_SAFE_INTEGER)));
    els.sidebarResize.setAttribute("aria-valuenow", String(next));
  }
  updateEditorMetrics();
}

function clampSidebarWidth(width) {
  const shellWidth = Math.max(0, els.shell?.getBoundingClientRect().width || window.innerWidth || 0);
  const max = Math.max(sidebarMinWidth, Math.round(shellWidth * sidebarMaxRatio));
  const min = Math.min(sidebarMinWidth, max);
  return Math.min(max, Math.max(min, Math.round(Number(width) || 360)));
}

function themes() {
  return Array.isArray(state.status?.themes) ? state.status.themes : [];
}

function activeThemeID() {
  const ids = new Set(themes().map(theme => theme.id));
  return ids.has(state.status?.themeId) ? state.status.themeId : defaultThemeID;
}

function currentTheme() {
  return themes().find(theme => theme.id === activeThemeID()) || themes()[0] || null;
}

function applyThemeFromStatus() {
  applyTheme(currentTheme());
}

function applyTheme(theme) {
  if (!theme || !theme.colors) return;
  const colors = theme.colors;
  const variables = {
    bg: colors.bg,
    panel: colors.panel,
    "panel-2": colors.panel2,
    surface: colors.surface,
    text: colors.text,
    muted: colors.muted,
    line: colors.line,
    accent: colors.accent,
    "accent-2": colors.accent2,
    danger: colors.danger
  };
  Object.entries(variables).forEach(([name, value]) => {
    if (value) document.documentElement.style.setProperty(`--${name}`, value);
  });
  document.documentElement.style.setProperty("--accent-text", contrastText(colors.accent));
  document.documentElement.style.setProperty("--accent-soft", rgba(colors.accent, 0.16));
  document.documentElement.style.setProperty("--active-bg", rgba(colors.accent2, 0.14));
  document.documentElement.style.setProperty("--progress-track", rgba(colors.accent, 0.14));
  document.documentElement.style.setProperty("--progress-glow", rgba(colors.accent, 0.72));
  document.documentElement.style.setProperty("--selection", rgba(colors.accent2, 0.34));
  document.documentElement.style.setProperty("--placeholder", rgba(colors.text, 0.36));
  document.documentElement.style.setProperty("--danger-bg", rgba(colors.danger, 0.08));
  document.documentElement.style.setProperty("--danger-line", rgba(colors.danger, 0.55));
  document.documentElement.style.setProperty("--danger-item-line", rgba(colors.danger, 0.24));
  document.documentElement.style.setProperty("--shadow", theme.mode === "light" ? "rgba(0, 0, 0, 0.18)" : "rgba(0, 0, 0, 0.36)");
  document.documentElement.style.setProperty("--backdrop", theme.mode === "light" ? "rgba(0, 0, 0, 0.24)" : "rgba(0, 0, 0, 0.46)");
  document.documentElement.style.colorScheme = theme.mode === "light" ? "light" : "dark";
  document.documentElement.dataset.theme = theme.id;
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) meta.setAttribute("content", colors.panel || colors.bg);
}

function showThemeDialog() {
  const available = themes();
  if (!available.length) {
    setStatus(t("themeMissing"));
    return;
  }
  const dialog = ensureThemeDialog();
  state.themeModeFilter = currentTheme()?.mode === "light" ? "light" : "dark";
  renderThemeChoices(dialog);
  dialog.classList.remove("hidden");
  document.body.classList.add("modal-open");
  dialog.querySelector(".themeoption.active, .themeoption")?.focus();
}

function ensureThemeDialog() {
  let dialog = document.getElementById("themeDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "themeDialog";
  dialog.className = "modal hidden";
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true" data-theme-close></div>
  <section class="modalpanel themepanel" role="dialog" aria-modal="true" aria-labelledby="themeTitle">
    <div class="themehead">
      <h2 id="themeTitle">${escapeHTML(t("themeTitle"))}</h2>
      <button class="iconbtn" type="button" aria-label="${escapeAttr(t("close"))}" title="${escapeAttr(t("close"))}" data-theme-close>×</button>
    </div>
    <div class="thememodebar" role="group" aria-label="${escapeAttr(t("themeModeLabel"))}">
      <button type="button" data-theme-mode="light" aria-pressed="false">Light</button>
      <button type="button" data-theme-mode="dark" aria-pressed="true">Dark</button>
    </div>
    <div class="themelist" data-theme-list></div>
    <div class="modalstatus" data-theme-status></div>
  </section>`;
  dialog.addEventListener("click", event => {
    const modeButton = event.target.closest("[data-theme-mode]");
    if (modeButton && !state.themeSaving) {
      state.themeModeFilter = modeButton.dataset.themeMode === "light" ? "light" : "dark";
      renderThemeChoices(dialog);
      dialog.querySelector(`[data-theme-mode="${state.themeModeFilter}"]`)?.focus();
      return;
    }
    if (!event.target.closest("[data-theme-close]") || state.themeSaving) return;
    closeThemeDialog();
  });
  dialog.addEventListener("keydown", event => {
    if (event.key !== "Escape" || state.themeSaving) return;
    event.preventDefault();
    closeThemeDialog();
  });
  document.body.appendChild(dialog);
  return dialog;
}

function renderThemeChoices(dialog) {
  const activeID = activeThemeID();
  const mode = state.themeModeFilter === "light" ? "light" : "dark";
  dialog.querySelectorAll("[data-theme-mode]").forEach(button => {
    const selected = button.dataset.themeMode === mode;
    button.classList.toggle("active", selected);
    button.setAttribute("aria-pressed", selected ? "true" : "false");
  });
  const list = dialog.querySelector("[data-theme-list]");
  list.innerHTML = themes().filter(theme => theme.mode === mode).map(theme => {
    const colors = theme.colors || {};
    const selected = theme.id === activeID;
    const sampleStyle = [
      `--sample-bg: ${escapeAttr(colors.bg || "#000000")}`,
      `--sample-panel: ${escapeAttr(colors.panel || "#000000")}`,
      `--sample-text: ${escapeAttr(colors.text || "#ffffff")}`,
      `--sample-accent: ${escapeAttr(colors.accent || "#ffffff")}`,
      `--sample-accent-2: ${escapeAttr(colors.accent2 || "#ffffff")}`
    ].join("; ");
    return `<button class="themeoption${selected ? " active" : ""}" type="button" data-theme-id="${escapeAttr(theme.id)}" aria-pressed="${selected ? "true" : "false"}">
      <span class="themesample" style="${sampleStyle}">
        <span class="samplepanel">
          <span class="sampleline strong"></span>
          <span class="sampleline"></span>
          <span class="sampledots">
            <span></span><span></span><span></span>
          </span>
        </span>
      </span>
      <span class="themename">
        <strong>${escapeHTML(theme.name)}</strong>
        <span>${theme.mode === "light" ? "Light" : "Dark"}</span>
      </span>
      <span class="themecheck" aria-hidden="true">${selected ? "✓" : ""}</span>
    </button>`;
  }).join("");
  list.querySelectorAll("[data-theme-id]").forEach(button => {
    button.addEventListener("click", () => selectTheme(button.dataset.themeId));
  });
  dialog.querySelector("[data-theme-status]").textContent = "";
}

async function selectTheme(themeID) {
  if (state.themeSaving) return;
  const previousID = activeThemeID();
  const next = themes().find(theme => theme.id === themeID);
  if (!next || next.id === previousID) return;
  state.themeSaving = true;
  state.status.themeId = next.id;
  applyTheme(next);
  const dialog = ensureThemeDialog();
  renderThemeChoices(dialog);
  setThemeDialogBusy(dialog, true, t("themeSaving"));
  let finalMessage = "";
  try {
    const result = await api("/api/theme", { method: "POST", body: JSON.stringify({ id: next.id }) });
    state.status.themeId = result.themeId;
    if (Array.isArray(result.themes)) state.status.themes = result.themes;
    applyThemeFromStatus();
    renderThemeChoices(dialog);
    finalMessage = t("themeSaved", currentTheme()?.name || result.themeId);
    dialog.querySelector("[data-theme-status]").textContent = finalMessage;
    setStatus(t("themeChanged", currentTheme()?.name || result.themeId));
  } catch (err) {
    state.status.themeId = previousID;
    applyThemeFromStatus();
    renderThemeChoices(dialog);
    finalMessage = err.message;
    dialog.querySelector("[data-theme-status]").textContent = finalMessage;
    setStatus(err.message);
  } finally {
    state.themeSaving = false;
    setThemeDialogBusy(dialog, false, finalMessage);
  }
}

function setThemeDialogBusy(dialog, busy, message) {
  dialog.querySelectorAll("button").forEach(button => {
    button.disabled = busy;
  });
  dialog.querySelector("[data-theme-status]").textContent = message;
}

function closeThemeDialog() {
  const dialog = document.getElementById("themeDialog");
  if (!dialog) return;
  dialog.classList.add("hidden");
  document.body.classList.remove("modal-open");
}

function rgba(hex, alpha) {
  const rgb = parseHexColor(hex);
  if (!rgb) return `rgba(0, 0, 0, ${alpha})`;
  return `rgba(${rgb.r}, ${rgb.g}, ${rgb.b}, ${alpha})`;
}

function contrastText(hex) {
  const rgb = parseHexColor(hex);
  if (!rgb) return "#000000";
  const channel = value => {
    const next = value / 255;
    return next <= 0.03928 ? next / 12.92 : ((next + 0.055) / 1.055) ** 2.4;
  };
  const luminance = 0.2126 * channel(rgb.r) + 0.7152 * channel(rgb.g) + 0.0722 * channel(rgb.b);
  return luminance > 0.55 ? "#000000" : "#ffffff";
}

function parseHexColor(hex) {
  const value = String(hex || "").trim().replace(/^#/, "");
  if (!/^[0-9a-f]{6}$/i.test(value)) return null;
  return {
    r: Number.parseInt(value.slice(0, 2), 16),
    g: Number.parseInt(value.slice(2, 4), 16),
    b: Number.parseInt(value.slice(4, 6), 16)
  };
}

function normalizeFontStack(value) {
  const saved = Array.isArray(value) ? value : [];
  const seen = new Set();
  const normalized = [];
  saved.forEach(id => {
    if (!fontCatalogByID.has(id) || seen.has(id)) return;
    seen.add(id);
    normalized.push(id);
  });
  defaultFontStack.forEach(id => {
    if (seen.has(id)) return;
    seen.add(id);
    normalized.push(id);
  });
  return normalized;
}

function migratedFontStack(choice) {
  if (choice !== "mincho") return [...defaultFontStack];
  return normalizeFontStack(["shippori-mincho", "noto-serif-jp", "system"]);
}

function loadLegacyFontStack() {
  try {
    const saved = localStorage.getItem(fontStackStorageKey);
    if (saved) return normalizeFontStack(JSON.parse(saved));
    const migrated = migratedFontStack(localStorage.getItem(fontStorageKey));
    localStorage.setItem(fontStackStorageKey, JSON.stringify(migrated));
    localStorage.removeItem(fontStorageKey);
    return migrated;
  } catch {
    return [...defaultFontStack];
  }
}

function clearLegacyFontStack() {
  try {
    localStorage.removeItem(fontStackStorageKey);
    localStorage.removeItem(fontStorageKey);
  } catch {}
}

function fontStackFromStatus() {
  const stack = state.status?.fontStack;
  return Array.isArray(stack) && stack.length > 0 ? normalizeFontStack(stack) : null;
}

function loadFontStack() {
  return fontStackFromStatus() || loadLegacyFontStack();
}

async function syncFontStackFromStatus() {
  const configured = fontStackFromStatus();
  if (configured) {
    applyFontStack(configured);
    clearLegacyFontStack();
    return;
  }
  const migrated = loadLegacyFontStack();
  applyFontStack(migrated);
  if (!state.status?.webAuthenticated) return;
  try {
    const result = await api("/api/font", { method: "POST", body: JSON.stringify({ fontStack: migrated }) });
    state.status.fontStack = normalizeFontStack(result.fontStack);
    applyFontStack(state.status.fontStack);
    clearLegacyFontStack();
  } catch {}
}

async function saveFontStack(order) {
  const next = normalizeFontStack(order);
  const result = await api("/api/font", { method: "POST", body: JSON.stringify({ fontStack: next }) });
  state.status.fontStack = normalizeFontStack(result.fontStack);
  clearLegacyFontStack();
  applyFontStack(state.status.fontStack);
  return state.status.fontStack;
}

function fontFamilyValue(order) {
  const families = normalizeFontStack(order).map(id => fontCatalogByID.get(id).family);
  return `${families.join(", ")}, sans-serif`;
}

function applyFontStack(order) {
  const family = fontFamilyValue(order);
  document.documentElement.style.setProperty("--app-font", family);
  document.documentElement.style.setProperty("--editor-font", family);
}

function showFontDialog() {
  const dialog = ensureFontDialog();
  state.fontDialogOrder = [...loadFontStack()];
  renderFontDialog(dialog);
  dialog.classList.remove("hidden");
  document.body.classList.add("modal-open");
  dialog.querySelector("[data-font-drag]")?.focus();
}

function ensureFontDialog() {
  let dialog = document.getElementById("fontDialog");
  if (dialog) return dialog;
  dialog = document.createElement("div");
  dialog.id = "fontDialog";
  dialog.className = "modal hidden";
  dialog.addEventListener("click", async event => {
    const close = event.target.closest("[data-font-close]");
    if (close) {
      closeFontDialog();
      return;
    }
    if (event.target.closest("[data-font-reset]")) {
      state.fontDialogOrder = [...defaultFontStack];
      renderFontDialog(dialog);
      dialog.querySelector("[data-font-drag]")?.focus();
      return;
    }
    if (event.target.closest("[data-font-apply]")) {
      if (state.fontSaving) return;
      const previous = loadFontStack();
      state.fontSaving = true;
      try {
        state.fontDialogOrder = await saveFontStack(state.fontDialogOrder);
        closeFontDialog();
        setStatus(t("fontSaved"));
      } catch (err) {
        applyFontStack(previous);
        setStatus(err.message);
      } finally {
        state.fontSaving = false;
      }
      return;
    }
    const move = event.target.closest("[data-font-move]");
    if (!move) return;
    const row = move.closest("[data-font-id]");
    moveFontInDialog(dialog, row?.dataset.fontId, move.dataset.fontMove === "up" ? -1 : 1, move.dataset.fontMove, event.shiftKey);
  });
  dialog.addEventListener("keydown", event => {
    if (event.key === "Escape") {
      event.preventDefault();
      closeFontDialog();
      return;
    }
    const handle = event.target.closest("[data-font-drag]");
    if (!handle || (event.key !== "ArrowUp" && event.key !== "ArrowDown")) return;
    event.preventDefault();
    const row = handle.closest("[data-font-id]");
    moveFontInDialog(dialog, row?.dataset.fontId, event.key === "ArrowUp" ? -1 : 1, "drag");
  });
  dialog.addEventListener("pointerdown", event => {
    const handle = event.target.closest("[data-font-drag]");
    const row = handle?.closest("[data-font-id]");
    if (!handle || !row || event.button !== 0) return;
    startFontDrag(event, dialog, handle, row);
  });
  document.body.appendChild(dialog);
  return dialog;
}

function renderFontDialog(dialog) {
  const order = normalizeFontStack(state.fontDialogOrder);
  state.fontDialogOrder = order;
  dialog.innerHTML = `<div class="modalbackdrop" aria-hidden="true" data-font-close></div>
  <section class="modalpanel fontpanel" role="dialog" aria-modal="true" aria-labelledby="fontTitle">
    <div class="fonthead">
      <h2 id="fontTitle">${escapeHTML(t("fontTitle"))}</h2>
      <button class="iconbtn" type="button" aria-label="${escapeAttr(t("close"))}" title="${escapeAttr(t("close"))}" data-font-close>×</button>
    </div>
    <p class="fonthelp">${escapeHTML(t("fontHelp"))}</p>
    <div class="fontpreview">
      <span>${escapeHTML(t("fontPreviewLabel"))}</span>
      <p data-font-preview>${escapeHTML(t("fontPreviewText"))}</p>
    </div>
    <ol class="fontorder" data-font-list>${order.map((id, index) => fontRowHTML(id, index, order.length)).join("")}</ol>
    <div class="sr-only" data-font-drag-status aria-live="polite"></div>
    <div class="fontactions">
      <button type="button" data-font-reset>${escapeHTML(t("fontReset"))}</button>
      <button type="button" data-font-close>${escapeHTML(t("cancel"))}</button>
      <button class="primary" type="button" data-font-apply>${escapeHTML(t("fontApply"))}</button>
    </div>
  </section>`;
  renderFontPreview(dialog);
}

function fontRowHTML(id, index, count) {
  const font = fontCatalogByID.get(id);
  const sourceKey = font.source === "system" ? "fontSystem" : font.source === "dot" ? "fontDot" : "fontBundled";
  return `<li class="fontrow" data-font-id="${escapeAttr(font.id)}">
    <button class="fontdrag" type="button" data-font-drag aria-label="${escapeAttr(t("fontMove", font.name))}" title="${escapeAttr(t("fontMove", font.name))}">≡</button>
    <span class="fontmeta"><strong>${escapeHTML(font.name)}</strong><span>${escapeHTML(t(sourceKey))}</span></span>
    <span class="fontmoves">
      <button type="button" data-font-move="up" aria-label="${escapeAttr(t("fontMoveUp", font.name))}" title="${escapeAttr(t("fontMoveUp", font.name))}"${index === 0 ? " disabled" : ""}>↑</button>
      <button type="button" data-font-move="down" aria-label="${escapeAttr(t("fontMoveDown", font.name))}" title="${escapeAttr(t("fontMoveDown", font.name))}"${index === count - 1 ? " disabled" : ""}>↓</button>
    </span>
  </li>`;
}

function moveFontInDialog(dialog, id, delta, focusControl, moveToEdge = false) {
  if (!id || !state.fontDialogOrder) return;
  const from = state.fontDialogOrder.indexOf(id);
  const to = moveToEdge ? (delta < 0 ? 0 : state.fontDialogOrder.length - 1) : from + delta;
  if (from < 0 || to < 0 || to >= state.fontDialogOrder.length) return;
  const next = [...state.fontDialogOrder];
  next.splice(from, 1);
  next.splice(to, 0, id);
  state.fontDialogOrder = next;
  renderFontDialog(dialog);
  requestAnimationFrame(() => {
    const row = dialog.querySelector(`[data-font-id="${id}"]`);
    const control = focusControl === "drag" ? row?.querySelector("[data-font-drag]") : row?.querySelector(`[data-font-move="${focusControl}"]`);
    control?.focus({ preventScroll: true });
    if (!moveToEdge) row?.scrollIntoView({ block: "nearest" });
  });
}

function startFontDrag(event, dialog, handle, row) {
  if (state.fontDrag || event.button !== 0) return;
  event.preventDefault();
  const list = dialog.querySelector("[data-font-list]");
  const id = row.dataset.fontId;
  const font = fontCatalogByID.get(id);
  const status = dialog.querySelector("[data-font-drag-status]");
  const rect = row.getBoundingClientRect();
  const originIndex = [...list.querySelectorAll("[data-font-id]")].indexOf(row);
  const placeholder = document.createElement("li");
  placeholder.className = "fontdropplaceholder";
  placeholder.style.height = `${Math.round(rect.height)}px`;
  placeholder.setAttribute("aria-hidden", "true");

  const preview = row.cloneNode(true);
  preview.classList.add("fontdragpreview");
  preview.removeAttribute("data-font-id");
  preview.setAttribute("aria-hidden", "true");
  preview.setAttribute("inert", "");
  preview.style.left = `${Math.round(rect.left)}px`;
  preview.style.top = `${Math.round(rect.top)}px`;
  preview.style.width = `${Math.round(rect.width)}px`;
  preview.style.height = `${Math.round(rect.height)}px`;
  preview.querySelectorAll("button").forEach(button => button.setAttribute("tabindex", "-1"));

  list.insertBefore(placeholder, row);
  row.remove();
  list.classList.add("drag-active");
  document.body.appendChild(preview);
  document.body.classList.add("font-dragging");
  handle.setAttribute("aria-grabbed", "true");
  try {
    handle.setPointerCapture(event.pointerId);
  } catch {
    // Window-level listeners keep the drag active if capture is unavailable.
  }

  let dragDirection = null;
  let dropIndex = originIndex;
  let scrollFrame = null;
  let lastClientX = event.clientX;
  let lastClientY = event.clientY;

  const announcePosition = () => {
    if (!status) return;
    const position = [...list.children].indexOf(placeholder) + 1;
    status.textContent = t("fontDragPosition", font.name, position, fontCatalog.length);
  };

  const movePreview = (clientX, clientY) => {
    const deltaX = clientX - event.clientX;
    const deltaY = clientY - event.clientY;
    if (clientY < lastClientY) dragDirection = "up";
    else if (clientY > lastClientY) dragDirection = "down";
    lastClientX = clientX;
    lastClientY = clientY;
    preview.style.transform = `translate3d(${Math.round(deltaX)}px, ${Math.round(deltaY)}px, 0)`;
    return {
      top: rect.top + deltaY,
      bottom: rect.bottom + deltaY,
      center: rect.top + deltaY + rect.height / 2
    };
  };

  const updateDropSlot = previewBounds => {
    const threshold = dragDirection === "up"
      ? previewBounds.top
      : dragDirection === "down"
        ? previewBounds.bottom
        : previewBounds.center;
    const rows = [...list.querySelectorAll("[data-font-id]")];
    let before = null;
    for (const candidate of rows) {
      const candidateRect = candidate.getBoundingClientRect();
      if (threshold < candidateRect.top + candidateRect.height / 2) {
        before = candidate;
        break;
      }
    }
    list.insertBefore(placeholder, before);
    const nextDropIndex = [...list.children].indexOf(placeholder);
    if (nextDropIndex !== dropIndex) {
      dropIndex = nextDropIndex;
      announcePosition();
    }
  };

  const scrollNearEdge = () => {
    if (state.fontDrag?.pointerId !== event.pointerId) {
      scrollFrame = null;
      return;
    }
    const bounds = list.getBoundingClientRect();
    const edge = Math.min(56, bounds.height / 4);
    let delta = 0;
    if (lastClientY < bounds.top + edge) {
      delta = -Math.max(4, Math.round((bounds.top + edge - lastClientY) / 4));
    } else if (lastClientY > bounds.bottom - edge) {
      delta = Math.max(4, Math.round((lastClientY - (bounds.bottom - edge)) / 4));
    }
    if (delta !== 0) {
      const previous = list.scrollTop;
      list.scrollTop += delta;
      if (list.scrollTop !== previous) {
        updateDropSlot(movePreview(lastClientX, lastClientY));
        scrollFrame = requestAnimationFrame(scrollNearEdge);
      } else {
        scrollFrame = null;
      }
    } else {
      scrollFrame = null;
    }
  };

  const onMove = moveEvent => {
    if (state.fontDrag?.pointerId !== moveEvent.pointerId) return;
    moveEvent.preventDefault();
    updateDropSlot(movePreview(moveEvent.clientX, moveEvent.clientY));
    if (scrollFrame === null) scrollFrame = requestAnimationFrame(scrollNearEdge);
  };

  const cleanup = commit => {
    if (state.fontDrag?.pointerId !== event.pointerId) return;
    window.removeEventListener("pointermove", onMove);
    window.removeEventListener("pointerup", onUp);
    window.removeEventListener("pointercancel", onCancel);
    window.removeEventListener("blur", onBlur);
    if (scrollFrame !== null) cancelAnimationFrame(scrollFrame);
    try {
      if (handle.hasPointerCapture(event.pointerId)) handle.releasePointerCapture(event.pointerId);
    } catch {}

    if (commit) {
      list.insertBefore(row, placeholder);
    } else {
      placeholder.remove();
      const rows = [...list.querySelectorAll("[data-font-id]")];
      list.insertBefore(row, rows[originIndex] || null);
    }
    placeholder.remove();
    preview.remove();
    list.classList.remove("drag-active");
    document.body.classList.remove("font-dragging");
    handle.setAttribute("aria-grabbed", "false");
    state.fontDrag = null;
    syncFontOrderFromDOM(dialog);
    updateFontMoveButtons(dialog);
    if (status) {
      const position = state.fontDialogOrder.indexOf(id) + 1;
      status.textContent = commit ? t("fontDragDropped", font.name, position) : "";
    }
    handle.focus({ preventScroll: true });
  };

  const onUp = upEvent => {
    if (state.fontDrag?.pointerId !== upEvent.pointerId) return;
    upEvent.preventDefault();
    updateDropSlot(movePreview(upEvent.clientX, upEvent.clientY));
    cleanup(true);
  };
  const onCancel = cancelEvent => {
    if (state.fontDrag?.pointerId !== cancelEvent.pointerId) return;
    cleanup(false);
  };
  const onBlur = () => cleanup(false);

  state.fontDrag = { id, pointerId: event.pointerId, cancel: () => cleanup(false) };
  if (status) status.textContent = t("fontDragStarted", font.name);
  window.addEventListener("pointermove", onMove, { passive: false });
  window.addEventListener("pointerup", onUp, { passive: false });
  window.addEventListener("pointercancel", onCancel);
  window.addEventListener("blur", onBlur);
}

function syncFontOrderFromDOM(dialog) {
  state.fontDialogOrder = [...dialog.querySelectorAll("[data-font-id]")].map(row => row.dataset.fontId);
  renderFontPreview(dialog);
}

function updateFontMoveButtons(dialog) {
  const rows = [...dialog.querySelectorAll("[data-font-id]")];
  rows.forEach((row, index) => {
    row.querySelector('[data-font-move="up"]').disabled = index === 0;
    row.querySelector('[data-font-move="down"]').disabled = index === rows.length - 1;
  });
}

function renderFontPreview(dialog) {
  const preview = dialog.querySelector("[data-font-preview]");
  if (preview) preview.style.fontFamily = fontFamilyValue(state.fontDialogOrder);
}

function closeFontDialog() {
  const dialog = document.getElementById("fontDialog");
  if (!dialog) return;
  state.fontDrag?.cancel?.();
  dialog.classList.add("hidden");
  document.body.classList.remove("modal-open");
  state.fontDialogOrder = null;
  state.fontDrag = null;
  els.font.focus({ preventScroll: true });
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
