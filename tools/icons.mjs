// Dev-only: renders the app icons for the two PWAs from the brand mark.
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';

const mark = readFileSync('../web/static/brand-mark.svg', 'utf8');
const browser = await chromium.launch();
const page = await browser.newPage();
for (const [name, size, bg] of [['icon-192', 192, '#2F3A1C'], ['icon-512', 512, '#2F3A1C'], ['icon-gate-512', 512, '#0E110B']]) {
  await page.setViewportSize({ width: size, height: size });
  await page.setContent(`<body style="margin:0;background:${bg};display:grid;place-items:center;height:100vh">
    <div style="width:62%;height:62%">${mark.replace('<svg', '<svg width="100%" height="100%"')}</div></body>`);
  await page.screenshot({ path: `../web/static/${name}.png` });
}
await browser.close();
console.log('icons written');
