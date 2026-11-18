const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const source = fs.readFileSync(path.join(__dirname, "../internal/web/assets/app.js"), "utf8");
const start = source.indexOf("function renderLogin() {");
const end = source.indexOf("\nfunction renderMissingClient()", start);
assert.ok(start >= 0 && end > start);
const loginSource = source.slice(start, end);

function deferred() {
  let resolve, reject;
  const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
  return { promise, resolve, reject };
}

function loginHarness(api) {
  const listeners = {};
  const inputListeners = {};
  const errorClasses = new Set(["hidden"]);
  const attrs = {};
  const formAttrs = {};
  let focusCalls = 0;
  let selectCalls = 0;
  let bootCalls = 0;
  const submitButton = { disabled: false, textContent: "" };
  const form = {
    addEventListener(kind, fn) { listeners[kind] = fn; },
    querySelector(selector) { assert.equal(selector, 'button[type="submit"]'); return submitButton; },
    setAttribute(key, val) { formAttrs[key] = val; },
    removeAttribute(key) { delete formAttrs[key]; }
  };
  const passwordInput = {
    value: "incorrect",
    addEventListener(kind, fn) { inputListeners[kind] = fn; },
    setAttribute(key, val) { attrs[key] = val; },
    removeAttribute(key) { delete attrs[key]; },
    focus() { focusCalls++; },
    select() { selectCalls++; }
  };
  const errorLabel = {
    textContent: "",
    classList: { toggle(name, enabled) {
      if (enabled) errorClasses.add(name);
      else errorClasses.delete(name);
    } }
  };
  const content = { innerHTML: "" };
  const ctx = {
    state: { status: { lanUrls: [], webPasswordFile: "/fake/password" } },
    els: { content },
    showSetupMode() {}, setStatus() {},
    t: key => ({
      loginRequired: "Login required", loginDescription: "Enter password",
      loginLAN: "LAN", noLAN: "No LAN",
      loginSubmit: "Login", loginSubmitting: "Signing in...",
      loginInvalidPassword: "Incorrect password. Please try again."
    }[key] || key),
    escapeHTML: x => x,
    api,
    boot: async () => { bootCalls++; }
  };
  ctx.document = { getElementById(id) {
    return { loginForm: form, passwordInput, loginError: errorLabel }[id];
  } };
  vm.createContext(ctx);
  vm.runInContext(loginSource, ctx);
  ctx.renderLogin();
  return {
    submit: () => listeners.submit({ preventDefault() {} }),
    updateInput: value => { passwordInput.value = value; inputListeners.input(); },
    content, submitButton, formAttrs, passwordInput, errorLabel, errorClasses, attrs,
    get bootCalls() { return bootCalls; },
    get focusCalls() { return focusCalls; },
    get selectCalls() { return selectCalls; }
  };
}

test("401 incorrect password shows inline accessible error and permits retry", async () => {
  const h = loginHarness(async () => {
    const err = new Error("パスワードが違います");
    err.httpStatus = 401;
    throw err;
  });
  assert.match(h.content.innerHTML, /id="loginError"[^>]*role="alert"/);
  assert.match(h.content.innerHTML, /aria-describedby="loginError"/);
  assert.ok(h.errorClasses.has("hidden"));
  await h.submit();
  assert.equal(h.errorLabel.textContent, "Incorrect password. Please try again.");
  assert.ok(!h.errorClasses.has("hidden"));
  assert.equal(h.attrs["aria-invalid"], "true");
  assert.equal(h.focusCalls, 1);
  assert.equal(h.selectCalls, 1);
  assert.equal(h.submitButton.disabled, false);
  assert.equal(h.submitButton.textContent, "Login");
  assert.equal(h.bootCalls, 0);
  h.updateInput("corrected");
  assert.equal(h.errorLabel.textContent, "");
  assert.ok(h.errorClasses.has("hidden"));
  assert.equal(h.attrs["aria-invalid"], undefined);
});

test("submitting twice during login performs one request", async () => {
  const gate = deferred();
  let requests = 0;
  const h = loginHarness(() => { requests++; return gate.promise; });
  const first = h.submit();
  const second = h.submit();
  assert.equal(requests, 1);
  assert.equal(h.submitButton.disabled, true);
  assert.equal(h.submitButton.textContent, "Signing in...");
  assert.equal(h.formAttrs["aria-busy"], "true");
  gate.resolve({ ok: true });
  await Promise.all([first, second]);
  assert.equal(h.bootCalls, 1);
  assert.equal(h.submitButton.disabled, false);
  assert.equal(h.formAttrs["aria-busy"], undefined);
  assert.ok(h.errorClasses.has("hidden"));
});

test("network error displays API failure message rather than wrong-password hint", async () => {
  const h = loginHarness(async () => { throw new Error("Network unavailable"); });
  await h.submit();
  assert.equal(h.errorLabel.textContent, "Network unavailable");
  assert.equal(h.attrs["aria-invalid"], "true");
});
