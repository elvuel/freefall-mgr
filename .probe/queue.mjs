// Click the real 连续运行 button with three lines and watch the queue.
// Run: node queue.mjs   (expects freefall-mgr on 7878)
import { chromium } from 'playwright-core';
import { existsSync } from 'node:fs';

const BASE = 'http://127.0.0.1:7878';
const FILE = process.env.USERPROFILE + '\\Desktop\\hello_freefall.txt';
const b = await chromium.launch({
  executablePath: 'C:/Program Files/Google/Chrome/Application/chrome.exe',
});
const p = await b.newPage({ viewport: { width: 1280, height: 900 } });
await p.goto(BASE);
await p.waitForTimeout(800);
await p.check('#live');
await p.fill('#priv', 'notepad');
await p.fill('#queue', '打开记事本\n写入hello Freefall\n保存到桌面 hello_freefall.txt');
console.log('· 队列填好三行 + background + notepad');
await p.click('#queuebtn');
console.log('· 点连续运行');
for (let i = 0; i < 240; i++) {
  const st = await p.evaluate(() => document.querySelectorAll('#runs .run, #runs > div').length);
  if (existsSync(FILE)) { console.log('✓ 文件落盘（第 ' + i + 's）'); break; }
  await p.waitForTimeout(1000);
}
console.log(existsSync(FILE) ? '✓ 成功' : '✗ 超时');
await b.close();