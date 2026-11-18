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

test("created diary appears in cached list immediately and is sorted", () => {
  const rows = [];
  const state = {
    diaryEntriesCache: [{ file: { id: "old", name: "2026-11-17.md" }, parentId: "month", date: "2026-11-17", dayBoundary: true }],
    diaryMutationVersion: 0, diaryOptimisticEntries: new Map()
  };
  const context = { state, renderDiaryView() {}, renderDiaryRows: entries => rows.push(entries) };
  state.returnView = context.renderDiaryView;
  vm.createContext(context);
  vm.runInContext(segment("function sameDiaryEntries(", "// Other tabs"), context);
  context.applySavedDiaryFile({ id: "new", name: "2026-11-18.md" }, "month");
  assert.equal(rows.length, 1);
  assert.equal(state.diaryEntriesCache[0].file.id, "new");
  assert.equal(state.diaryEntriesCache.length, 2);
  assert.equal(state.diaryMutationVersion, 1);
  // The Drive listing may remain stale for several seconds. Keep the new entry.
  const afterStaleScan = context.mergeDiaryServerEntries([
    { file: { id: "old", name: "2026-11-17.md" }, parentId: "month", date: "2026-11-17" }
  ]);
  assert.equal(afterStaleScan[0].file.id, "new");
  context.applySavedDiaryFile({ id: "new", name: "2026-11-18 (1).md" }, "month");
  assert.equal(state.diaryEntriesCache.length, 2);
  assert.equal(state.diaryEntriesCache[0].file.name, "2026-11-18 (1).md");
});

test("an older diary network response cannot overwrite an optimistic create", async () => {
  const pending = deferred();
  const oldList = [{ file: { id: "old", name: "2026-11-17.md" }, parentId: "month", date: "2026-11-17" }];
  const state = { editor: null, diaryEntriesCache: oldList, diaryFetchSeq: 0, diaryMutationVersion: 0 };
  const context = {
    state, api: () => pending.promise, showExplorerMode() {},
    beginListLoad: () => 1, finishListLoad: () => true,
    setStatus() {}, t: x => x, renderDiaryRows() {}
  };
  vm.createContext(context);
  vm.runInContext(segment("async function renderDiaryView(", "function sameDiaryEntries("), context);
  const request = context.renderDiaryView();
  const newer = [{ file: { id: "new", name: "2026-11-18.md" }, parentId: "month", date: "2026-11-18" }];
  state.diaryEntriesCache = newer;
  state.diaryMutationVersion++;
  pending.resolve(oldList);
  await request;
  assert.equal(state.diaryEntriesCache, newer);
});
