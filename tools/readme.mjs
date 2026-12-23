// Dev-only: builds the README images in docs/readme from the screenshots in
// docs/showcase. Run tools/shots.mjs first.
import { chromium } from 'playwright';
import { mkdirSync, readFileSync } from 'node:fs';

const show = (name) => `data:image/png;base64,${readFileSync(`../docs/showcase/${name}.png`).toString('base64')}`;
const orn = (name) => `data:image/svg+xml;base64,${readFileSync(`../web/static/ornament/${name}.svg`).toString('base64')}`;
const out = '../docs/readme';
mkdirSync(out, { recursive: true });

const browser = await chromium.launch();
const page = await browser.newPage({ deviceScaleFactor: 1 });

async function render(html, width, height, file, type = 'jpeg') {
  await page.setViewportSize({ width, height });
  await page.setContent(`<!DOCTYPE html><html><body style="margin:0">${html}</body></html>`, { waitUntil: 'load' });
  const opts = { path: `${out}/${file}`, clip: { x: 0, y: 0, width, height } };
  if (type === 'jpeg') Object.assign(opts, { type: 'jpeg', quality: 84 });
  await page.screenshot(opts);
}

const browserFrame = (src, w) => `
  <div style="width:${w}px;border-radius:8px;overflow:hidden;border:1px solid rgba(217,169,62,.5);background:#FFFCF5">
    <div style="height:30px;background:#1A2011;display:flex;align-items:center;padding:0 12px;gap:6px">
      <i style="width:10px;height:10px;border-radius:50%;background:#4A5233"></i>
      <i style="width:10px;height:10px;border-radius:50%;background:#4A5233"></i>
      <i style="width:10px;height:10px;border-radius:50%;background:#4A5233"></i>
    </div>
    <img src="${src}" style="display:block;width:100%">
  </div>`;
const phoneFrame = (src, w) => `
  <div style="width:${w}px;padding:${w * 0.035}px;border-radius:${w * 0.13}px;background:#11150C;border:1px solid rgba(217,169,62,.45)">
    <img src="${src}" style="display:block;width:100%;border-radius:${w * 0.1}px">
  </div>`;
const canopy = (h) => `position:relative;height:${h}px;overflow:hidden;
  background:radial-gradient(700px 420px at 40% 40%, rgba(226,181,80,.13), transparent 70%),
  linear-gradient(to bottom, rgba(43,53,27,.3), #2B351B 90%), url(${orn('lattice-gold')}) center top / 56px 56px, #2B351B;`;
const arcade = `<div style="position:absolute;left:0;right:0;bottom:0;height:30px;background:url(${orn('arcade-line')}) center top / 64px 30px repeat-x, #2B351B;
  -webkit-mask:url(${orn('arcade')}) center top / 64px 30px repeat-x;mask:url(${orn('arcade')}) center top / 64px 30px repeat-x"></div>
  <div style="position:absolute;left:0;right:0;bottom:0;height:30px;background:#F4EFE3;z-index:-1"></div>`;

// Hero: the desk app in a browser with the wali phone in front, under the canopy.
await render(`
  <div style="${canopy(780)};isolation:isolate">
    <div style="position:absolute;left:110px;top:56px">${browserFrame(show('dasbor'), 980)}</div>
    <div style="position:absolute;right:110px;top:126px">${phoneFrame(show('wali'), 262)}</div>
    ${arcade}
  </div>`, 1400, 780, 'hero.jpg');

// Web views, one image each for a 2 by 2 grid.
for (const name of ['dasbor', 'piket', 'izin', 'laporan', 'panduan', 'landing']) {
  await render(`<img src="${show(name)}" style="display:block;width:1440px;height:900px;object-fit:cover;object-position:top">`, 1440, 900, `web-${name}.jpg`);
}

// Phone views on paper, framed.
for (const name of ['wali', 'wali-ajukan', 'gerbang', 'dasbor-ponsel']) {
  await render(`<div style="background:#F4EFE3;padding:24px;display:grid;place-items:center">${phoneFrame(show(name), 390)}</div>`, 438, 892, `mobile-${name}.png`, 'png');
}

await browser.close();
console.log('readme images written');
