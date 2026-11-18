const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");
const path = require("node:path");

const js = fs.readFileSync(path.join(__dirname, "../internal/web/assets/app.js"), "utf8");
const html = fs.readFileSync(path.join(__dirname, "../internal/web/assets/index.html"), "utf8");
const css = fs.readFileSync(path.join(__dirname, "../internal/web/assets/style.css"), "utf8");
function slice(start, end) {
  const i = js.indexOf(start);
  const j = js.indexOf(end, i + start.length);
  assert.ok(i !== -1 && j > i, "Expected source boundary " + start);
  return js.slice(i, j);
}
function element() {
  return {
    innerHTML: "", attrs: {},
    setAttribute(key, value) { this.attrs[key] = value; },
    removeAttribute(key) { delete this.attrs[key]; },
    querySelector(selector) {
      if (selector === ".skeleton-list" && this.innerHTML.includes('class="skeleton-list"')) return {};
      return null;
    }
  };
}
function skeletonContext() {
  const state = { listLoadSeq: 0, listSkeletonTimer: null };
  const els = { list: element(), content: element() };
  const timers = new Map();
  let nextId = 0;
  const bodyClasses = [];
  const ctx = {
    state, els, mobileQuery: { matches: true },
    document: {
      body: { classList: { add(v) { bodyClasses.push(v); } } },
      getElementById(id) {
        if (id === "editorPane" && els.content.innerHTML.includes("skeleton-editor")) {
          return { classList: { contains: value => value === "skeleton-editor" } };
        }
        return null;
      }
    },
    setTimeout(fn) { const id = ++nextId; timers.set(id, fn); return id; },
    clearTimeout(id) { timers.delete(id); },
    renderEmptyEditorPane() { els.content.innerHTML = ""; els.content.removeAttribute("aria-busy"); }
  };
  vm.createContext(ctx);
  vm.runInContext(slice("const skeletonListMarkup", "async function boot()"), ctx);
  return { ctx, els, timers, state, bodyClasses };
}

test("first paint has skeletons even before JavaScript fetches status", () => {
  assert.match(html, /id="listPane"[^>]+aria-busy="true"[^>]*>[\s\S]*?skeleton-list/);
  assert.match(html, /id="content"[^>]+aria-busy="true"[^>]*>[\s\S]*?skeleton-editor/);
  assert.match(css, /prefers-reduced-motion:\s*reduce/);
});

test("list skeleton waits briefly, then disappears on success", () => {
  const { ctx, els, timers } = skeletonContext();
  const id = ctx.beginListLoad();
  assert.equal(els.list.innerHTML, "");
  assert.equal(timers.size, 1);
  [...timers.values()][0]();
  assert.match(els.list.innerHTML, /skeleton-list/);
  assert.equal(els.list.attrs["aria-busy"], "true");
  assert.equal(ctx.finishListLoad(id), true);
  assert.equal(els.list.innerHTML, "");
  assert.equal(els.list.attrs["aria-busy"], undefined);
});

test("superseded list request cannot show a stale skeleton", () => {
  const { ctx, els, timers } = skeletonContext();
  const previous = ctx.beginListLoad();
  const staleTimer = [...timers.values()][0];
  const newer = ctx.beginListLoad(false);
  staleTimer();
  assert.equal(els.list.innerHTML, "");
  assert.equal(ctx.finishListLoad(previous), false);
  assert.equal(ctx.finishListLoad(newer), true);
});

test("editor skeleton is visible during loading and removed on failure", () => {
  const { ctx, els, bodyClasses } = skeletonContext();
  ctx.showEditorSkeleton();
  assert.match(els.content.innerHTML, /skeleton-editor/);
  assert.equal(els.content.attrs["aria-busy"], "true");
  assert.ok(bodyClasses.includes("mobile-editor"));
  ctx.clearEditorSkeleton();
  assert.equal(els.content.innerHTML, "");
  assert.equal(els.content.attrs["aria-busy"], undefined);
});

test("file fetch uses skeleton, renders on success and cleans up on error", async () => {
  const statuses = [];
  let shown = 0, cleared = 0, displayed = 0;
  let reject = false;
  const ctx = {
    t: () => "loading",
    setStatus: x => statuses.push(x),
    showEditorSkeleton: () => { shown++; },
    clearEditorSkeleton: () => { cleared++; },
    showExplorerMode: () => {},
    els: { content: { removeAttribute() {} } },
    renderEditor: () => { displayed++; },
    api: async () => {
      if (reject) throw new Error("read failed");
      return { snapshot: { name: "entry.md" }, content: "# text" };
    }
  };
  vm.createContext(ctx);
  vm.runInContext(slice("async function loadFileIntoEditor(", "async function openDiaryFile("), ctx);
  await ctx.loadFileIntoEditor({ id: "sample", name: "entry.md" }, "folder");
  assert.equal(shown, 1);
  assert.equal(displayed, 1);
  reject = true;
  await assert.rejects(ctx.loadFileIntoEditor({ id: "sample", name: "entry.md" }, "folder"), /read failed/);
  assert.equal(cleared, 1);
  assert.equal(statuses.at(-1), "read failed");
});

test("diary first-load error clears placeholder rather than hanging", async () => {
  const state = { editor: null, returnView: null, diaryFetchSeq: 0, diaryMutationVersion: 0, diaryEntriesCache: null };
  let finished = 0, rendered = 0, message;
  const els = { list: { querySelector() { return { set textContent(value) { message = value; } }; } } };
  const ctx = {
    state, els, showExplorerMode() {}, t: key => key,
    setStatus: value => { message = value; },
    beginListLoad: flag => { assert.equal(flag, true); return 7; },
    finishListLoad: id => { assert.equal(id, 7); finished++; return true; },
    api: async () => { throw new Error("Drive offline"); },
    renderDiaryRows: () => { rendered++; }
  };
  vm.createContext(ctx);
  vm.runInContext(slice("async function renderDiaryView(", "function sameDiaryEntries("), ctx);
  await ctx.renderDiaryView();
  assert.equal(finished, 1);
  assert.equal(rendered, 1);
  assert.equal(message, "Drive offline");
});
