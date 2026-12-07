const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");
const path = require("node:path");

const app = fs.readFileSync(path.join(__dirname, "../internal/web/assets/app.js"), "utf8");
function segment(start, end) {
  const a = app.indexOf(start);
  const b = app.indexOf(end, a + start.length);
  assert(a >= 0 && b > a, "Cannot locate function segment: " + start);
  return app.slice(a, b);
}
function deferred() {
  let resolve, reject;
  const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
  return { promise, resolve, reject };
}

test("rapid save clicks share one pending operation, disabling the Save button", async () => {
  const work = deferred();
  let calls = 0;
  const save = { disabled: false, textContent: "", setAttribute() {} };
  const back = { disabled: false };
  const pane = { setAttribute() {} };
  const fileName = { value: "today.md", disabled: false };
  const editableStates = [];
  const nodes = { saveBtn: save, discardBtn: back, editorPane: pane, fileName };
  const state = { savePromise: null, editor: { name: "today.md" },
    codeEditor: { setEditable(value) { editableStates.push(value); } } };
  const context = {
    state, document: { getElementById: id => nodes[id] || null },
    t: key => key, displayMarkdownName: name => name, setStatus() {},
    performSaveEditor: () => { calls++; return work.promise; }
  };
  vm.createContext(context);
  vm.runInContext(segment("function setSaveBusy(", "async function performSaveEditor("), context);
  const first = context.saveEditor();
  const second = context.saveEditor();
  assert.equal(first, second);
  assert.equal(calls, 1);
  assert.equal(save.disabled, true);
  assert.equal(back.disabled, true);
  assert.equal(fileName.disabled, true);
  assert.equal(save.textContent, "saving");
  work.resolve({ message: "done" });
  await first;
  assert.equal(save.disabled, false);
  assert.equal(back.disabled, false);
  assert.equal(fileName.disabled, false);
  assert.deepEqual(editableStates, [false, true]);
  assert.equal(state.savePromise, null);
});

test("a failed save releases the lock and shows the error", async () => {
  const save = { disabled: false, setAttribute() {} };
  const state = { savePromise: null, editor: { name: "x.md" } };
  let errorMessage;
  const context = {
    state, document: { getElementById: id => id === "saveBtn" ? save : null },
    t: key => key, displayMarkdownName: name => name,
    setStatus: x => { errorMessage = x; },
    performSaveEditor: async () => { throw new Error("Drive unavailable"); }
  };
  vm.createContext(context);
  vm.runInContext(segment("function setSaveBusy(", "async function performSaveEditor("), context);
  await assert.rejects(context.saveEditor(), /Drive unavailable/);
  assert.equal(save.disabled, false);
  assert.equal(errorMessage, "Drive unavailable");
});

test("renderDiaryView never hides API errors behind stale cache", async () => {
  let shouldFail = false;
  const rendered = [];
  const statuses = [];
  const noticeEl = { textContent: "" };
  const state = { editor: null, diaryEntriesCache: null, diaryFetchSeq: 0, returnView: null };
  const context = {
    state,
    els: { list: { querySelector: sel => sel === ".diaryempty" ? noticeEl : null } },
    api: async () => {
      if (shouldFail) throw new Error("503 Drive API error");
      return [{ file: { id: "d1", name: "2026-12-07.md" }, parentId: "m1", date: "2026-12-07" }];
    },
    showExplorerMode() {},
    beginListLoad: () => 1,
    finishListLoad: () => true,
    setStatus: msg => statuses.push(msg),
    t: key => key,
    renderDiaryRows: entries => rendered.push(entries)
  };
  vm.createContext(context);
  vm.runInContext(segment("async function renderDiaryView(", "function sameDiaryEntries("), context);

  await context.renderDiaryView();
  assert.equal(rendered.length, 1);
  assert.equal(rendered[0].length, 1);

  shouldFail = true;
  await context.renderDiaryView();
  assert.equal(state.diaryEntriesCache, null);
  assert.equal(rendered.length, 2);
  assert.equal(rendered[1].length, 0);
  assert.equal(noticeEl.textContent, "503 Drive API error");
  assert.equal(statuses[statuses.length - 1], "503 Drive API error");
});

test("renderEditor reuses existing CodeMirror instance via setDoc across file switches", () => {
  let mountCount = 0;
  const setDocCalls = [];
  const pane = { className: "", innerHTML: "" };
  const fileName = { value: "", disabled: false, addEventListener() {} };
  const textHost = {};
  const saveBtn = { addEventListener() {} };
  const discardBtn = { addEventListener() {} };
  const nodes = { editorPane: pane, fileName, text: textHost, saveBtn, discardBtn };
  const state = { editor: null, codeEditor: null, savePromise: null, returnView: null };
  const context = {
    state,
    els: { content: { removeAttribute() {} } },
    diag: { record() {} },
    mobileQuery: { matches: false },
    document: {
      body: { classList: { add() {} } },
      getElementById: id => nodes[id] || null
    },
    normalizeEditorDoc: doc => ({ ...doc }),
    renderEmptyEditorPane() {},
    destroyCodeEditor() { state.codeEditor = null; },
    mountCodeEditor(content) {
      mountCount++;
      state.codeEditor = {
        setDoc(nextDoc, opts) { setDocCalls.push({ nextDoc, opts }); }
      };
    },
    updateEditorStatus() {},
    updateEditorMetrics() {},
    escapeAttr: s => s,
    escapeHTML: s => s,
    t: key => key,
    scheduleDraftSave() {},
    saveEditor: async () => {},
    confirmUnsavedExit: async () => {},
    renderExplorer: async () => {}
  };
  vm.createContext(context);
  vm.runInContext(segment("function renderEditor(", "function showExplorerMode("), context);

  context.renderEditor({ name: "a.md", content: "# A", snapshot: { id: "1" } });
  context.renderEditor({ name: "b.md", content: "# B", snapshot: { id: "2" } });
  context.renderEditor({ name: "c.md", content: "# C", snapshot: { id: "3" } });

  assert.equal(mountCount, 1);
  assert.equal(setDocCalls.length, 2);
  assert.equal(setDocCalls[1].nextDoc, "# C");
  assert.equal(fileName.value, "c.md");
});

test("performSaveEditor completes in 1 HTTP round-trip when server returns bundled refresh payload", async () => {
  const apiCalls = [];
  const renderedExplorer = [];
  const statuses = [];
  const fileName = { value: "note.md" };
  const state = {
    draftTimer: null,
    draftPromise: null,
    returnView: null,
    path: [{ id: "root", name: "Vault" }],
    drafts: [],
    diaryNotice: null,
    editor: {
      name: "note.md",
      parentId: "root",
      draftId: "file:f1",
      mutationId: "mut-1",
      snapshot: { id: "f1", parentId: "root", name: "note.md", modifiedTime: "t1" }
    }
  };
  const context = {
    state,
    diag: { id: () => "op-1", record() {}, revision: 1, activeDrafts: 0 },
    clearTimeout() {},
    document: { getElementById: id => id === "fileName" ? fileName : null },
    getEditorContent: () => "updated",
    setStatus: msg => statuses.push(msg),
    t: (k, a) => a ? `${k}:${a}` : k,
    displayMarkdownName: n => n,
    saveStatus: () => "saved",
    newDraftID: () => "mut-2",
    renderExplorer: async () => { throw new Error("should not call renderExplorer separately"); },
    renderDiaryView: async () => { throw new Error("should not call renderDiaryView separately"); },
    renderExplorerEntries: (entries) => renderedExplorer.push(entries),
    renderDiaryRows() {},
    oauthReauthRequiredCode: "oauth_reauth_required",
    api: async (url, opts) => {
      apiCalls.push({ url, opts });
      return {
        file: { id: "f1", name: "note.md", modifiedTime: "t2", md5Checksum: "abc" },
        name: "note.md",
        draftDeleted: true,
        explorerEntries: [{ kind: "md", name: "note.md", file: { id: "f1" } }],
        drafts: [],
        diaryNotice: {}
      };
    }
  };
  vm.createContext(context);
  vm.runInContext(segment("async function performSaveEditor(", "function updateEditorStatus("), context);

  await context.performSaveEditor();
  assert.equal(apiCalls.length, 1);
  assert.equal(apiCalls[0].url, "/api/save");
  assert.equal(renderedExplorer.length, 1);
  assert.equal(statuses[statuses.length - 1], "saved");
});
