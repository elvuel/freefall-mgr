// Runs web/index.html's inline script verbatim in a VM against a live server.
// No browser, no test runner. Usage: node .probe/ui-harness.mjs [base]
// Every assertion states the ACCEPTANCE criterion, so a FAIL is a defect.
import fs from 'node:fs';
import vm from 'node:vm';
import path from 'node:path';

const BASE = process.argv[2] || 'http://127.0.0.1:17878';
import { fileURLToPath } from 'node:url';
const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const html = fs.readFileSync(path.join(ROOT, 'web', 'index.html'), 'utf8');
const src = html.slice(html.indexOf('<script>') + 8, html.lastIndexOf('</script>'));

// ---- minimal DOM -------------------------------------------------------
const els = new Map();
const listeners = {};
const writes = { log: 0, keyrows: 0 };
function el(id) {
  if (els.has(id)) return els.get(id);
  const s = { value: '', textContent: '', innerHTML: '', className: '', disabled: false, checked: false, scrollTop: 0, scrollHeight: 0, clientHeight: 0, style: {} };
  const o = {
    get value() { return s.value; }, set value(v) { s.value = v; },
    get textContent() { return s.textContent; }, set textContent(v) { s.textContent = v; if (id === 'log') writes.log++; },
    get innerHTML() { return s.innerHTML; }, set innerHTML(v) { s.innerHTML = v; if (id === 'keyrows') writes.keyrows++; },
    get className() { return s.className; }, set className(v) { s.className = v; },
    get disabled() { return s.disabled; }, set disabled(v) { s.disabled = v; },
    get checked() { return s.checked; }, set checked(v) { s.checked = v; },
    get scrollTop() { return s.scrollTop; }, set scrollTop(v) { s.scrollTop = v; },
    get scrollHeight() { return s.scrollHeight; }, set scrollHeight(v) { s.scrollHeight = v; },
    get clientHeight() { return s.clientHeight; }, set clientHeight(v) { s.clientHeight = v; },
    scrollIntoView: () => {},
    addEventListener: (t, fn) => { listeners[id] = fn; },
    // index.html sets aria-invalid / aria-label through setAttribute; without
    // this the script throws before any assertion runs.
    setAttribute: (k, v) => { s['attr:' + k] = String(v); },
    getAttribute: (k) => (s['attr:' + k] === undefined ? null : s['attr:' + k]),
    insertAdjacentHTML: (_, html) => { s.innerHTML += html; },
    focus: () => {},
    classList: { add: () => {}, remove: () => {}, toggle: () => {}, contains: () => false },
    get style() { return s.style; },
  };
  els.set(id, o); return o;
}
const calls = [];
const intervals = [];
const ctx = {
  document: {
    getElementById: el,
    documentElement: { dataset: {} },
    addEventListener: () => {},
    querySelectorAll: () => [],
  }, console,
  navigator: { clipboard: { writeText: async () => {} } },
  fetch: async (u, init) => { const res = await fetch(BASE + u, init); calls.push({ url: u, method: init?.method || 'GET', body: init?.body, status: res.status }); return res; },
  // index.html registers more than one interval (refresh + checkStale); keeping
  // only the last one made tick() run checkStale, so S never loaded.
  setInterval: (fn) => { intervals.push(fn); return intervals.length; },
  confirm: () => true,
  // index.html reads ff-lang / theme from localStorage at top level, so the
  // context needs one or the script throws before any assertion runs.
  localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  // api() builds an AbortController per call; without it every api() throws
  // ReferenceError, refresh()'s catch swallows it, and S stays null.
  setTimeout, clearTimeout, AbortController, Set, Date, JSON, Math, String, Object, Array, Error, Promise, encodeURIComponent,
};
ctx.globalThis = ctx;
vm.createContext(ctx);
vm.runInContext(src + `
;globalThis.__t = { get S(){return S}, set S(v){S=v}, get cur(){return cur}, set cur(v){cur=v},
                    get draft(){return draft}, set draft(v){draft=v},
                    get busy(){return busy}, get VENDORS(){return VENDORS},
                    get keyRows(){return keyRows}, set keyRows(v){keyRows=v} };`,
  ctx, { filename: 'index.html<script>' });
const T = ctx.__t;
const tick = async () => { for (const fn of intervals) await fn(); };
const get = (id) => el(id).value;
const wait = (ms) => new Promise(r => setTimeout(r, ms));
const post = (name, port, extra = {}) => fetch(BASE + '/api/profiles', {
  method: 'POST', headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ Name: name, Port: port, ...extra }) });

let P = 0, F = 0;
const ok = (n, o) => { P++; console.log(`PASS  ${n}\n      ${o}`); };
const no = (n, o) => { F++; console.log(`FAIL  ${n}\n      ${o}`); };
const check = (n, c, o) => { try { (c ? ok : no)(n, o); } catch (e) { no(n, 'harness error: ' + e.message); } };

await wait(200);
await post('Alpha', 9401, { Provider: 'openai:a' });
await post('Bravo', 9402, { Provider: 'openai:b' });
await tick();

// D0  the API's lowercase keys must be read by the frontend
const listHTML = el('profiles').innerHTML;
check('D0  profile names render (not "undefined")',
  listHTML.includes('Alpha') && listHTML.includes('Bravo') && !listHTML.includes('undefined'),
  `#profiles innerHTML=${JSON.stringify(listHTML.slice(0, 200))}`);
await ctx.pick('Alpha');
check('D0b pick() loads the profile fields into the inputs',
  get('provider') === 'openai:a' && String(get('sport')) === '9401',
  `provider=${JSON.stringify(get('provider'))} sport=${JSON.stringify(get('sport'))} (expected "openai:a" / "9401")`);

// D1  poll must not re-pick while a draft is being composed. The draft model is
// cur===null plus a draft flag, not cur==='' as the first audit assumed.
ctx.newProfile();
await tick();
check('D1 新建 survives one 2s poll', T.cur === null && T.draft === true,
  `cur=${JSON.stringify(T.cur)} draft=${T.draft} (expected null / true)`);
check('D1b poll does not overwrite the form', get('provider') === '',
  `provider after poll=${JSON.stringify(get('provider'))} (expected "")`);

// D1c 新建 → type → wait 2s → 保存 must create, not overwrite
ctx.newProfile(); el('pname').value = 'Gamma'; el('provider').value = 'openai:typed'; el('port').value = '9403';
await tick();
calls.length = 0;
await ctx.saveProfile();
console.log('  [debug] toast=', JSON.stringify(el('toast').textContent), 'busy=', T.busy);
const saved = JSON.parse(calls.find(c => c.url === '/api/profiles').body);
check('D1c 保存 after a poll creates a NEW profile', saved.name !== 'Alpha',
  `sent name=${JSON.stringify(saved.name)} (expected not "Alpha")`);

// D3  no inline handlers any more: rows carry data-n and one delegated listener
// reads it, so a name can never become JS source. Fire that listener directly.
const handler = (name) => {
  T.S = { ...T.S, profiles: [{ name, Port: 1 }] }; ctx.render();
  const html = el('profiles').innerHTML;
  if (!html.includes(`data-n="${name}"`) && !html.includes(`data-n="${esc(name)}"`))
    return { err: 'data-n missing' };
  const seen = [];
  const orig = ctx.pick;
  ctx.pick = (...a) => seen.push(a);
  try { listeners.profiles({ target: { closest: () => ({ dataset: { n: name } }) } }); }
  catch (e) { return { err: e.constructor.name }; }
  finally { ctx.pick = orig; }
  return { seen };
};
const esc = s => String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
for (const [tag, name] of [['D3a', "x', alert(1), '"], ['D3b', "O'Brien"], ['D3c', 'back\\slash']]) {
  const r = handler(name);
  const one = r.seen && r.seen.length === 1 && r.seen[0].length === 1;
  check(`${tag} delegated listener passes the name through verbatim`,
    !r.err && one && r.seen[0][0] === name,
    `name=${JSON.stringify(name)} err=${r.err} pick() received=${JSON.stringify(r.seen)}`);
}

// D7  stale toast
for (const [label, fn] of [['停止', () => ctx.stopServe()], ['启动 brain', () => ctx.startServe()],
                           // delProfile() only opens the dialog; the delete runs in confirmYes().
                           ['删除档案', async () => { ctx.delProfile(); await ctx.confirmYes(); }]]) {
  el('toast').textContent = 'STALE';
  await fn();
  // The stale message must be gone; a fresh one for THIS action is correct.
  check(`D7 ${label} clears the stale #toast`, el('toast').textContent !== 'STALE',
    `toast=${JSON.stringify(el('toast').textContent)}`);
}

// D8  the scroll position must survive the poll's rewrite. Un-pin through the
// page's own scroll handler, not a flag the test sets: while pinned, render()
// deliberately sticks to the bottom (web/index.html:675).
const logEl = el('log');
logEl.scrollHeight = 5000; logEl.clientHeight = 100; logEl.scrollTop = 999;
listeners['log']();
writes.log = 0;
await tick();
check('D8 poll preserves #log scroll position', el('log').scrollTop === 999,
  `scrollTop after poll=${el('log').scrollTop} (expected 999)`);

// D10 port
// saveProfile reads #sport and sends the lowercase wire key `port`
// (web/index.html:763); reading .Port or setting #port made all three
// checks below vacuously true.
const portOf = async (v) => { el('sport').value = v; calls.length = 0; await ctx.saveProfile();
  const c = calls.find(c => c.url === '/api/profiles');
  return c ? JSON.parse(c.body).port : 'REJECTED'; };
check('D10 empty port is not silently 8765', await portOf('') !== 8765, `Port for ""=${await portOf('')}`);
check('D10b port 0 is not silently 8765', await portOf('0') !== 8765, `Port for "0"=${await portOf('0')}`);
// An out-of-range port must not reach the store: 99999 is not a port, and a
// stored one is prefilled by the 控制 panel as if it were the profile's port.
check('D10c out-of-range sport does not block save', await portOf('99999') !== 'REJECTED',
  `port for "99999"=${await portOf('99999')}`);
// Leave the field valid: every check below saves through #sport too, and a
// leftover 99999 makes D11e's round trip fail for a reason it never states.
el('sport').value = '8765';

// D11e round trip through the server: base url is a single value now.
el('pname').value = 'Gamma'; el('baseurls').value = 'https://rt'; el('port').value = '9403';
calls.length = 0; await ctx.saveProfile(); await tick(); await ctx.pick('Gamma');
check('D11e base URLs survive a save/reload round trip', get('baseurls').includes('https://rt'),
  `textarea after re-pick=${JSON.stringify(get('baseurls'))}`);

// D12 the key lives on the profile now: it must survive a save/reload round
// trip like any other field.
el('pname').value = 'Kdelta'; el('pkey').value = 'sk-k'; el('port').value = '9404';
await ctx.saveProfile(); await tick(); await ctx.pick('Kdelta');
check('D12 the profile key survives a save/reload round trip', get('pkey') === 'sk-k',
  `pkey after re-pick=${JSON.stringify(get('pkey'))}`);

// D13 overlapping polls
calls.length = 0;
await Promise.all([ctx.refresh(), ctx.refresh(), ctx.refresh()]);
const n = calls.filter(c => c.url === '/api/state').length;
check('D13 poll is not re-entrant', n === 1, `/api/state requests for 3 concurrent refresh()=${n} (expected 1)`);

// D15 render() with S null
const sv = T.S; T.S = null;
let rErr = null; try { ctx.newProfile(); } catch (e) { rErr = e.constructor.name; }
T.S = sv;
check('D15 新建 before first refresh does not throw', rErr === null, `threw=${rErr}`);

// D2 启动 brain acts on Active, not selection
await ctx.pick('Bravo');
calls.length = 0;
await ctx.startServe();
check('D2 启动 brain activates the selected profile first',
  calls.some(c => c.url.startsWith('/api/activate')), `calls=${calls.map(c => c.url).join(', ')}`);
check('D2b S.active tracks the selected profile', T.S.active === 'Bravo', `active=${JSON.stringify(T.S.active)}`);

// D17 pending-state buttons
el('startbtn').disabled = false;
const pr = ctx.startServe(); const d1 = el('startbtn').disabled; await pr;
check('D17 启动 brain disables its button while pending', d1 === true, `disabled during await=${d1}`);
el('tasktext').value = 'do a thing';
// runTask() returns before act() unless the mode is dry-run or a bind is set;
// without this it never reaches the busy state the check is about.
el('mode').value = 'dry-run';
const rr = ctx.runTask(); const d2 = el('tasktext').disabled; await rr;
check('D17b 运行 disables the task input while pending', d2 === true, `disabled during await=${d2}`);

// D18  the run gate. background/drive/guide with a blank bind denies every
// action, so 运行 must read as disabled and the bind field as invalid
// (web/index.html:1015). D17b routes around this gate, so nothing covered it.
el('mode').value = 'background'; el('priv').value = '';
listeners['priv']();
check('D18 blank bind disables 运行 and the queue',
  el('runbtn').disabled === true && el('queuebtn').disabled === true,
  `runbtn=${el('runbtn').disabled} queuebtn=${el('queuebtn').disabled} (expected true/true)`);
check('D18b blank bind marks the bind field invalid',
  el('priv').getAttribute('aria-invalid') === 'true',
  `aria-invalid=${el('priv').getAttribute('aria-invalid')} (expected "true")`);
el('priv').value = 'notepad';
listeners['priv']();
check('D18c a bind re-enables 运行 and clears invalid',
  el('runbtn').disabled === false && el('priv').getAttribute('aria-invalid') === 'false',
  `runbtn=${el('runbtn').disabled} aria-invalid=${el('priv').getAttribute('aria-invalid')} (expected false/"false")`);


// D4  poll has no try/catch: a dead server must not leave 运行中 on screen
el('dot').className = 'dot on'; el('status').textContent = '运行中 pid 4242';
const realFetch = ctx.fetch;
ctx.fetch = async () => { throw new Error('ECONNREFUSED'); };
let pollErr = null;
try { await tick(); } catch (e) { pollErr = e.message; }
ctx.fetch = realFetch;
check('D4 dead server is handled, not thrown every 2s', pollErr === null,
  `poll threw=${pollErr}`);
check('D4b status dot does not keep showing 运行中 after a failed poll',
  el('status').textContent !== '运行中 pid 4242', `status=${JSON.stringify(el('status').textContent)}`);

// D16 api() must reject a non-2xx even when the body has no error field
ctx.fetch = async () => ({ ok: false, status: 500, json: async () => ({}) });
let apiErr = null;
try { await ctx.api('/api/state', 'GET'); } catch (e) { apiErr = e.message; }
ctx.fetch = realFetch;
check('D16 api() rejects a non-2xx response', apiErr !== null, `api() resolved with no error on HTTP 500`);

console.log(`\n=== TOTAL: ${P} passed, ${F} failed ===`);
process.exit(F ? 1 : 0);