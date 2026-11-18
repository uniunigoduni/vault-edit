const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const source = fs.readFileSync(
  path.join(__dirname, '../internal/web/assets/diagnostics.js'), 'utf8'
);

function fakeStorage() {
  const values = new Map();
  return {
    getItem(key) { return values.has(key) ? values.get(key) : null; },
    setItem(key, value) { values.set(key, String(value)); },
  };
}

function browser({ storage = fakeStorage(), online = true, fetchImpl } = {}) {
  const timers = [];
  let tick = 0;
  const documentListeners = new Map();
  const listeners = new Map();
  const context = {
    window: {},
    document: {
      visibilityState: 'visible',
      addEventListener(name, fn) { documentListeners.set(name, fn); }
    },
    navigator: {
      onLine: online,
      serviceWorker: { addEventListener() {} }
    },
    localStorage: storage,
    sessionStorage: fakeStorage(),
    crypto: { randomUUID: () => '12345678-abcd-4abc-9def-000000000001' },
    performance: { now: () => tick },
    Date, Blob, AbortController, URL,
    setInterval(fn, duration) { timers.push({ fn, duration, interval: true }); return timers.length; },
    setTimeout(fn, duration) { timers.push({ fn, duration, interval: false }); return timers.length; },
    clearInterval() {},
    clearTimeout() {},
    addEventListener(name, fn) { listeners.set(name, fn); },
    fetch: fetchImpl || (async () => ({ ok: true, status: 200 })),
  };
  vm.runInNewContext(source, context, { filename: 'diagnostics.js' });
  function fireTimer(duration) {
    const timer = [...timers].reverse().find(timer => timer.duration === duration);
    assert.ok(timer, 'timer must exist: ' + duration);
    timer.fn();
  }
  return {
    diag: context.window.VaultEditDiagnostics,
    storage, context, fireTimer,
    setTick(value) { tick = value; },
    events() { return JSON.parse(storage.getItem('vault-edit-diag-history-v1') || '[]'); },
    listeners, documentListeners
  };
}

test('diagnostics is metadata-only and persisted across reloads', () => {
  const b = browser();
  b.diag.record('test.safe', {
    name: 'PRIVATE_FILENAME.md',
    content: 'PRIVATE_DOCUMENT_CONTENT',
    requestId: 'req-1',
    revision: 10,
    category: '/api/draft', // path and query are not eligible metadata tokens
  });
  b.fireTimer(150);
  const text = JSON.stringify(b.events());
  assert.match(text, /test.safe/);
  assert.match(text, /req-1/);
  assert.doesNotMatch(text, /PRIVATE_/);
  assert.doesNotMatch(text, /\/api\/draft/);
  const b2 = browser({ storage: b.storage });
  assert.equal(b2.events().some(e => e.event === 'test.safe'), true);
});

test('heartbeats and recovery lag record browser liveness', () => {
  const b = browser();
  b.setTick(4500);
  b.fireTimer(1000);
  b.fireTimer(15000);
  b.fireTimer(150);
  const lag = b.events().find(e => e.event === 'browser.loop.lag');
  assert.equal(lag.lagMs, 3500);
  assert.ok(b.events().some(e => e.event === 'browser.heartbeat'));
  b.context.document.visibilityState = 'hidden';
  b.fireTimer(15000);
  b.fireTimer(150);
  assert.equal(b.events().filter(e => e.event === 'browser.heartbeat').length, 1);
});

test('failed log transmission retains events for recovery', async () => {
  const b = browser({ fetchImpl: async () => { throw new TypeError('Network unreachable'); } });
  const previous = b.diag.bufferedEvents;
  b.diag.setAuthenticated(true);
  b.fireTimer(250);
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(b.diag.bufferedEvents, previous);
  b.fireTimer(150);
  assert.ok(b.events().some(e => e.event === 'browser.diagnostics.started'));
});

test('diagnostic events flush after authentication without losing history', async () => {
  let posted;
  const b = browser({ fetchImpl: async (_path, options) => {
    posted = JSON.parse(options.body);
    return { ok: true, status: 200 };
  } });
  b.diag.record('draft.request.start', { operationId: 'draft-1', revision: 1 });
  const previous = b.diag.bufferedEvents;
  b.diag.setAuthenticated(true);
  b.fireTimer(250);
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(posted.sessionId, b.diag.sessionId);
  assert.equal(posted.events.length, previous);
  assert.equal(b.diag.bufferedEvents, 0);
  b.fireTimer(150);
  assert.ok(b.events().some(e => e.event === 'draft.request.start'));
});
