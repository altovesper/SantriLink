// Dev-only: renders the PWA icons and the brand PNG from the app icon SVGs
// in docs/brand, so every icon comes from one drawing.
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';

const app = readFileSync('../docs/brand/santrilink-app-icon.svg', 'utf8');
const gate = readFileSync('../docs/brand/santrilink-gate-icon.svg', 'utf8');
const browser = await chromium.launch();
const page = await browser.newPage();
for (const [path, size, svg] of [
  ['../web/static/icon-192.png', 192, app],
  ['../web/static/icon-512.png', 512, app],
  ['../web/static/icon-gate-512.png', 512, gate],
  ['../docs/brand/santrilink-app-icon.png', 1024, app],
]) {
  await page.setViewportSize({ width: size, height: size });
  await page.setContent(`<body style="margin:0">${svg.replace('width="1024" height="1024"', `width="${size}" height="${size}"`)}</body>`);
  await page.screenshot({ path, clip: { x: 0, y: 0, width: size, height: size } });
}
await browser.close();
console.log('icons written');
