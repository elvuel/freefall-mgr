// Real-browser acceptance for the three findings the DOM stub could not reach:
// accessibility, narrow-viewport layout, and focus/IME loss in the key rows.
//
// Run: node browser.mjs   (starts its own server on 17890, drives Chrome)
import { chromium } from 'playwright-core';
import { spawn } from 'node:child_process';
import { rmSync, existsSync } from 'node:fs';
import { join } from 'node:path';

const PORT = 17890;
const BASE = `http://127.0.0.1:${PORT}`;
const STORE = process.env.APPDATA + '\\freefall-mgr\\profiles.json';

let pass = 0, fail = 0;
const check = (name, ok, detail = '') => {
  (ok ? pass++ : fail++);
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${detail ? '\n      ' + detail : ''}`);
};

if (existsSync(STORE)) rmSync(STORE);
const srv = spawn('./freefall-mgr.exe', ['-addr', `127.0.0.1:${PORT}`, '-open=false'],
  { cwd: join(import.meta.dirname, '..'), stdio: 'ignore' });
await new Promise(r => setTimeout(r, 1200));

const browser = await chromium.launch({
  executablePath: 'C:/Program Files/Google/Chrome/Application/chrome.exe',
});
const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
const errors = [];
page.on('pageerror', e => errors.push(String(e)));

try {
  await page.goto(BASE);
  await page.waitForFunction(() => document.querySelectorAll('.prof').length > 0, { timeout: 8000 });

  // ---- T1 accessibility -------------------------------------------------
  const labels = await page.$$eval('label[for]', ls =>
    ls.map(l => ({ for: l.getAttribute('for'), exists: !!document.getElementById(l.getAttribute('for')) })));
  const unlabeled = await page.$$eval('label', ls =>
    ls.filter(l => !l.getAttribute('for') && !l.querySelector('input')).map(l => l.textContent.trim().slice(0, 20)));
  check('T1a every <label for> points at a real control',
    labels.length > 0 && labels.every(l => l.exists),
    `${labels.length} labels, dangling=${JSON.stringify(labels.filter(l => !l.exists))}`);
  check('T1b no bare <label> without for or a wrapped input',
    unlabeled.length === 0, `bare labels=${JSON.stringify(unlabeled)}`);

  const rowsFocusable = await page.$$eval('.prof', rs =>
    rs.every(r => r.tabIndex >= 0 && (r.tagName === 'BUTTON' || r.hasAttribute('tabindex'))));
  check('T1c profile rows are keyboard focusable', rowsFocusable);

  const live = await page.evaluate(() => ({
    status: document.getElementById('status').getAttribute('aria-live'),
    toast: document.getElementById('toast').getAttribute('role'),
    log: document.getElementById('log').getAttribute('aria-live'),
  }));
  check('T1d status/toast/log announce to screen readers',
    live.status === 'polite' && live.toast === 'alert' && live.log === 'polite',
    JSON.stringify(live));

  // Enter in the task box must run the task.
  await page.fill('#tasktext', 'hello');
  let ran = false;
  page.on('request', r => { if (r.url().endsWith('/api/run')) ran = true; });
  await page.press('#tasktext', 'Enter');
  await page.waitForTimeout(400);
  check('T1e Enter in the task box submits', ran, 'no POST /api/run on Enter');

  // ---- T2 narrow viewport ----------------------------------------------
  await page.setViewportSize({ width: 400, height: 800 });
  await page.waitForTimeout(150);
  const cols = await page.$eval('.wrap', e => getComputedStyle(e).gridTemplateColumns);
  const single = cols.trim().split(/\s+/).length === 1;
  check('T2a layout collapses to one column at 400px', single, `grid-template-columns=${cols}`);
  const overflow = await page.evaluate(() =>
    document.documentElement.scrollWidth > window.innerWidth + 1);
  check('T2b no horizontal overflow at 400px', !overflow,
    `scrollWidth=${await page.evaluate(() => document.documentElement.scrollWidth)}`);

  // ---- T3 key rows: one per vendor, and typing must not re-render -------
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.click('.prof');                       // select the seeded profile
  await page.waitForTimeout(200);
  const pkeyType = await page.$eval('#pkey', e => e.type);
  check('T3a the provider form carries a password key field', pkeyType === 'password',
    `type=${pkeyType}`);
  await page.focus('#pkey');
  await page.type('#pkey', 'sk-');
  const stillFocused = await page.evaluate(() => document.activeElement.id);
  check('T3b typing in the key field keeps focus', stillFocused === 'pkey',
    `activeElement=${stillFocused}`);

  check('T4 no uncaught page errors', errors.length === 0, errors.join(' | '));
} finally {
  await browser.close();
  srv.kill();
}

console.log(`\n=== TOTAL: ${pass} passed, ${fail} failed ===`);
process.exit(fail ? 1 : 0);