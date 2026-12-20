const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");
const path = require("node:path");

const app = fs.readFileSync(path.join(__dirname, "../internal/web/assets/app.js"), "utf8");

function segment(start, end) {
  const a = app.indexOf(start);
  const b = app.indexOf(end, a + start.length);
  assert.ok(a >= 0 && b > a, "Cannot locate segment: " + start);
  return app.slice(a, b);
}

function createHarness() {
  const historyStack = [];
  let historyIndex = -1;
  const popstateListeners = [];
  const bodyClasses = new Set();
  const rafQueue = [];

  const listEl = {
    scrollTop: 0,
    attrs: {},
    innerHTML: "",
    getAttribute(key) { return this.attrs[key] ?? null; },
    setAttribute(key, value) { this.attrs[key] = value; },
    removeAttribute(key) { delete this.attrs[key]; }
  };

  const history = {
    get length() { return historyStack.length; },
    get state() { return historyIndex >= 0 ? historyStack[historyIndex] : null; },
    replaceState(st) {
      if (historyIndex < 0) {
        historyStack.push(st);
        historyIndex = 0;
      } else {
        historyStack[historyIndex] = st;
      }
    },
    pushState(st) {
      historyStack.splice(historyIndex + 1);
      historyStack.push(st);
      historyIndex = historyStack.length - 1;
    },
    back() {
      if (historyIndex <= 0) return;
      historyIndex--;
      const st = historyStack[historyIndex];
      queueMicrotask(() => {
        for (const fn of popstateListeners) fn({ state: st });
      });
    }
  };

  const state = {
    path: [{ id: "root", name: "Vault" }],
    editor: null,
    returnView: null,
    savePromise: null,
    unsavedExit: null,
    navSeq: 0,
    navStack: [],
    currentNav: null,
    fileLoadSeq: 0,
    listScrollPositions: new Map(),
    restoringScrollKey: null
  };

  let unsavedChanges = false;
  let dialogCalls = [];
  let dialogDecision = "discard"; // "cancel" | "discard" | "save"
  let explorerRenders = 0;
  let diaryRenders = 0;
  let discardCalls = 0;
  let saveCalls = 0;

  const document = {
    body: {
      classList: {
        add(...names) {
          for (const n of names) bodyClasses.add(n);
          // Simulate mobile browser resetting scrollTop to 0 when .explorercol becomes display:none
          if (names.includes("mobile-editor")) {
            listEl.scrollTop = 0;
          }
        },
        remove(...names) {
          for (const n of names) bodyClasses.delete(n);
        },
        contains(name) { return bodyClasses.has(name); }
      }
    }
  };

  const context = {
    state,
    els: { list: listEl, content: { removeAttribute() {} } },
    document,
    window: {
      history,
      addEventListener(type, fn) {
        if (type === "popstate") popstateListeners.push(fn);
      }
    },
    requestAnimationFrame(fn) {
      rafQueue.push(fn);
    },
    hasUnsavedEditorChanges: () => unsavedChanges,
    discardCurrentEditor: async (opts) => {
      discardCalls++;
      state.editor = null;
      return opts;
    },
    saveEditor: async () => {
      saveCalls++;
      unsavedChanges = false;
      return { ok: true };
    },
    clearEditorState: () => {
      state.editor = null;
    },
    showUnsavedExitDialog: async (action, options) => {
      dialogCalls.push({ options });
      if (dialogDecision === "cancel") return false;
      if (dialogDecision === "save") {
        await context.saveEditor({ refresh: false });
        context.clearEditorState();
      } else {
        await context.discardCurrentEditor(options);
      }
      await action();
      return true;
    },
    renderExplorer: async () => {
      explorerRenders++;
      state.returnView = null;
      context.showExplorerMode();
      listEl.innerHTML = "<button class='row'>file</button>";
      const current = state.path[state.path.length - 1];
      context.restoreListScrollPosition(`explorer:${current.id}`);
    },
    renderDiaryView: async () => {
      diaryRenders++;
      state.returnView = context.renderDiaryView;
      context.showExplorerMode();
      listEl.innerHTML = "<button class='row diary-row'>2026-12-21.md</button>";
      context.restoreListScrollPosition("diary");
    },
    loadFileIntoEditor: async (file, parentId, options = {}) => {
      context.saveListScrollPosition();
      if (!options.skipHistory) context.ensureEditorNavState({ snapshot: file, parentId });
      state.editor = { name: file.name, snapshot: file, parentId };
      document.body.classList.add("mobile-editor");
    },
    setStatus() {}
  };

  vm.createContext(context);
  vm.runInContext(segment("function cloneNavPath(", "function renderLogin()"), context);
  vm.runInContext(segment("function showExplorerMode()", "function updateDiaryButtonVisibility()"), context);
  vm.runInContext(segment("async function confirmUnsavedExit(", "function showUnsavedExitDialog("), context);

  popstateListeners.push(event => context.handlePopState(event));

  return {
    ctx: context,
    state,
    listEl,
    history,
    historyStack,
    getHistoryIndex: () => historyIndex,
    bodyClasses,
    flushRAF: () => { while (rafQueue.length) rafQueue.shift()(); },
    setUnsaved: v => { unsavedChanges = v; },
    setDialogDecision: v => { dialogDecision = v; },
    getCounts: () => ({ dialogCalls: dialogCalls.length, explorerRenders, diaryRenders, discardCalls, saveCalls }),
    triggerBrowserBack: async () => {
      assert.ok(historyIndex > 0, "cannot go back past start of history");
      historyIndex--;
      const st = historyStack[historyIndex];
      await context.handlePopState({ state: st });
      await new Promise(r => setTimeout(r, 0));
    }
  };
}

test("Browser Back from Diary editor without unsaved changes returns to Diary and restores mobile scroll", async () => {
  const h = createHarness();
  h.ctx.replaceNavState("explorer");
  await h.ctx.renderExplorer();
  h.listEl.scrollTop = 320;
  h.ctx.saveListScrollPosition();

  // Open Diary
  h.ctx.pushNavState("diary");
  await h.ctx.renderDiaryView();
  h.listEl.scrollTop = 1480;

  // Open a diary entry on mobile (hides list and resets scrollTop to 0)
  await h.ctx.loadFileIntoEditor({ id: "d1", name: "2026-12-01.md" }, "m1");
  assert.equal(h.bodyClasses.has("mobile-editor"), true);
  assert.equal(h.listEl.scrollTop, 0);
  assert.equal(h.state.listScrollPositions.get("diary"), 1480);

  // Press Browser Back (no unsaved changes)
  await h.triggerBrowserBack();
  h.flushRAF();

  assert.equal(h.state.editor, null);
  assert.equal(h.bodyClasses.has("mobile-editor"), false);
  assert.equal(h.state.returnView, h.ctx.renderDiaryView);
  assert.equal(h.listEl.scrollTop, 1480);
  assert.equal(h.getCounts().dialogCalls, 0);

  // Press Browser Back again -> returns to Explorer and restores Explorer's scroll
  await h.triggerBrowserBack();
  h.flushRAF();
  assert.equal(h.state.returnView, null);
  assert.equal(h.listEl.scrollTop, 320);
});

test("Browser Back with unsaved changes shows warning dialog, handles Cancel and Discard/Save cleanly", async () => {
  const h = createHarness();
  h.ctx.replaceNavState("explorer");
  h.ctx.pushNavState("diary");
  await h.ctx.renderDiaryView();
  h.listEl.scrollTop = 980;

  await h.ctx.loadFileIntoEditor({ id: "d2", name: "2026-12-02.md" }, "m1");
  h.setUnsaved(true);

  // 1st Browser Back -> Cancel
  h.setDialogDecision("cancel");
  await h.triggerBrowserBack();
  assert.equal(h.getCounts().dialogCalls, 1);
  assert.ok(h.state.editor, "editor must remain open after Cancel");
  assert.equal(h.state.currentNav.kind, "editor");
  assert.equal(h.history.state.kind, "editor", "history must be re-pushed so next Back still works");

  // 2nd Browser Back -> Save & Exit
  h.setDialogDecision("save");
  await h.triggerBrowserBack();
  h.flushRAF();
  assert.equal(h.getCounts().dialogCalls, 2);
  assert.equal(h.getCounts().saveCalls, 1);
  assert.equal(h.state.editor, null);
  assert.equal(h.state.currentNav.kind, "diary");
  assert.equal(h.history.state.kind, "diary");
  assert.equal(h.listEl.scrollTop, 980);
});

test("GUI Back restores mobile scroll and keeps browser history synchronized", async () => {
  const h = createHarness();
  h.ctx.replaceNavState("explorer");
  await h.ctx.renderExplorer();
  h.listEl.scrollTop = 250;
  h.ctx.saveListScrollPosition();

  h.ctx.pushNavState("diary");
  await h.ctx.renderDiaryView();
  h.listEl.scrollTop = 1600;

  await h.ctx.loadFileIntoEditor({ id: "d3", name: "2026-12-03.md" }, "m1");
  assert.equal(h.listEl.scrollTop, 0);

  // Simulate GUI Back button
  await h.ctx.exitEditorBack();
  await new Promise(r => setTimeout(r, 0));
  h.flushRAF();

  assert.equal(h.state.editor, null);
  assert.equal(h.state.currentNav.kind, "diary");
  assert.equal(h.history.state.kind, "diary", "history should be popped to diary");
  assert.equal(h.listEl.scrollTop, 1600);

  // Subsequent Browser Back goes straight to Explorer (not a ghost editor)
  await h.triggerBrowserBack();
  h.flushRAF();
  assert.equal(h.state.currentNav.kind, "explorer");
  assert.equal(h.listEl.scrollTop, 250);
});

test("Browser Back from subfolder returns to parent folder and restores scroll", async () => {
  const h = createHarness();
  h.ctx.replaceNavState("explorer");
  await h.ctx.renderExplorer();
  h.listEl.scrollTop = 410;

  // Navigate into subfolder
  h.ctx.saveListScrollPosition();
  h.state.path.push({ id: "sub1", name: "Notes" });
  h.state.listScrollPositions.set("explorer:sub1", 0);
  h.ctx.pushNavState("explorer");
  await h.ctx.renderExplorer();
  assert.equal(h.listEl.scrollTop, 0);

  // Browser Back -> returns to root and restores 410
  await h.triggerBrowserBack();
  h.flushRAF();
  assert.equal(h.state.path.length, 1);
  assert.equal(h.state.path[0].id, "root");
  assert.equal(h.listEl.scrollTop, 410);
});

test("Background save while mobile-editor is active does not overwrite saved scroll position", async () => {
  const h = createHarness();
  h.ctx.replaceNavState("explorer");
  h.ctx.pushNavState("diary");
  await h.ctx.renderDiaryView();
  h.listEl.scrollTop = 2100;

  await h.ctx.loadFileIntoEditor({ id: "d4", name: "2026-12-04.md" }, "m1");
  assert.equal(h.listEl.scrollTop, 0);

  // Attempting to save scroll while mobile-editor is active must be ignored
  h.ctx.saveListScrollPosition("diary");
  assert.equal(h.state.listScrollPositions.get("diary"), 2100);

  // Returning via GUI Back restores 2100
  await h.ctx.exitEditorBack();
  await new Promise(r => setTimeout(r, 0));
  h.flushRAF();
  assert.equal(h.listEl.scrollTop, 2100);
});
