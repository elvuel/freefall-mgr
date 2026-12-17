// Screenshot every demo step into .probe/shots/ for the GIF.
// Run: node shots.mjs   (expects freefall-mgr on 7878)
import { chromium } from 'playwright-core';
import { mkdirSync, rmSync } from 'node:fs';

const BASE = 'http://127.0.0.1:7878';
const DIR = new URL('./shots/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
rmSync(DIR, { recursive: true, force: true });
mkdirSync(DIR, { recursive: true });

const b = await chromium.launch({
  executablePath: 'C:/Program Files/Google/Chrome/Application/chrome.exe',
});
const p = await b.newPage({ viewport: { width: 1280, height: 900 } });
let n = 0;
const shot = async (msg) => {
  n++;
  await p.screenshot({ path: `${DIR}/step${String(n).padStart(2, '0')}.png` });
  console.log(`· ${String(n).padStart(2, '0')} ${msg}`);
};
const hold = (ms = 400) => p.waitForTimeout(ms);

await p.goto(BASE);            await hold(800);  await shot('打开管理页');
await p.click('button:has-text("新建")'); await hold(); await shot('新建档案');
await p.fill('#pname', 'ui-demo');      await hold(); await shot('档案名 = ui-demo');
await p.fill('#provider', 'openai-compatible:unbound'); await hold(); await shot('Provider = openai-compatible:unbound');
await p.fill('#decider', '');           await hold(); await shot('Decider 留空');
await p.fill('#port', '8767');          await hold(); await shot('端口 = 8767');
await p.fill('#maxturns', '');          await hold(); await shot('最大轮数 留空');
await p.fill('#baseurls', 'http://192.168.71.155:8090/v1'); await hold(); await shot('Base URL');
await p.fill('#pkey', 'abntee');        await hold(); await shot('key');
await p.click('button:has-text("保存档案")'); await hold(900); await shot('保存档案');
await p.click('text=ui-demo');          await hold(900); await shot('点选激活');
await p.click('#startbtn');             await hold(3000); await shot('启动 brain');
await p.fill('#tasktext', '打开记事本，写入hello Freefall，保存到桌面 hello_freefall.txt');
await hold(); await shot('任务文本');
await p.check('#live');                 await hold(); await shot('勾 background');
await p.fill('#priv', 'notepad');       await hold(); await shot('绑定 notepad');
await p.click('#runbtn');               await hold(1500); await shot('点运行');
await b.close();
console.log('shots:', n);