// Drive the live web UI step by step so a human can watch each value land.
// Run: node demo.mjs   (expects freefall-mgr already listening on 7878)
import { chromium } from 'playwright-core';
import { existsSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';

const BASE = 'http://127.0.0.1:7878';
const FILE = join(homedir(), 'Desktop', 'hello_freefall.txt');
// The app the demo binds to: notepad on Windows, TextEdit on macOS, gedit else.
const APP = process.platform === 'win32' ? 'notepad'
  : process.platform === 'darwin' ? 'TextEdit' : 'gedit';
// Chrome sits somewhere different per OS; undefined falls back to the
// playwright-installed browser when no system Chrome is found.
const CHROME = process.platform === 'win32'
  ? 'C:/Program Files/Google/Chrome/Application/chrome.exe'
  : process.platform === 'darwin'
    ? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
    : '/usr/bin/google-chrome';
const step = async (p, msg, ms = 700) => { console.log('· ' + msg); await p.waitForTimeout(ms); };

const b = await chromium.launch({
  executablePath: existsSync(CHROME) ? CHROME : undefined,
});
const p = await b.newPage();
await p.goto(BASE);
await step(p, '打开管理页');

await p.click('button:has-text("新建")');
await step(p, '新建档案');
await p.fill('#pname', 'ui-demo');            await step(p, '档案名 = ui-demo');
await p.fill('#provider', 'openai-compatible:unbound'); await step(p, 'Provider = openai-compatible:unbound');
await p.fill('#decider', '');                 await step(p, 'Decider 留空（fallback structured）');
await p.fill('#port', '8767');                await step(p, 'serve 端口 = 8767');
await p.fill('#maxturns', '');                await step(p, '最大轮数 留空（默认 100）');
await p.fill('#baseurls', 'http://192.168.71.155:8090/v1'); await step(p, 'Base URL = http://192.168.71.155:8090/v1');
await p.fill('#pkey', 'abntee');              await step(p, 'key = abntee');
await p.click('button:has-text("保存档案")');  await step(p, '保存档案', 1200);
await p.click('text=ui-demo');                 await step(p, '左列点选 ui-demo（激活）', 1200);

await p.click('#startbtn');                   await step(p, '启动 brain', 4000);

await p.fill('#tasktext', '打开记事本，写入hello Freefall，保存到桌面 hello_freefall.txt');
await step(p, '任务文本填好');
await p.check('#live');                       await step(p, '勾 background');
await p.fill('#priv', APP);                await step(p, `绑定 app = ${APP}`);
for (let att = 1; att <= 3; att++) {
  await p.click('#runbtn');                   await step(p, `点运行（第 ${att} 次）`);
  for (let i = 0; i < 90; i++) {
    if (existsSync(FILE)) break;
    await p.waitForTimeout(1000);
  }
  if (existsSync(FILE)) break;
}
console.log(existsSync(FILE) ? '✓ 桌面文件落盘：' + FILE : '✗ 超时未见文件');
await b.close();