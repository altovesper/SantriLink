// Dev-only: takes the screenshots used by the landing page and docs, each in
// a fresh browser profile, and fails if any page logs a console error.
// Run with the server up on :8790 and a freshly seeded database.
import { chromium } from 'playwright';
import { mkdirSync } from 'node:fs';

const base = process.env.SANTRILINK_URL ?? 'http://localhost:8790';
const web = { width: 1440, height: 900 };
const phone = { width: 390, height: 844 };

const shots = [
  // [file, login, path, viewport, scale, folder]
  ['dasbor', 'fauzan', '/app', web, 1],
  ['piket', 'fauzan', '/app/piket', web, 1],
  ['izin', 'fauzan', '/app/izin?tab=disetujui', web, 1],
  ['laporan', 'fauzan', '/app/laporan', web, 1],
  ['santri', 'fauzan', '/app/santri', web, 1],
  ['panduan', 'fauzan', '/app/panduan', web, 1],
  ['dasbor-ponsel', 'fauzan', '/app', phone, 2],
  ['piket-ponsel', 'fauzan', '/app/piket', phone, 2],
  ['wali', 'aminah', '/wali', phone, 2],
  ['wali-ajukan', 'aminah', '/wali/izin/baru', phone, 2],
  ['gerbang', 'ujang', '/gerbang', phone, 2],
  ['landing', null, '/', web, 1],
  ['landing-ponsel', null, '/', phone, 2],
  ['demo', null, '/demo', { width: 1920, height: 1080 }, 1],
];

const outApp = '../web/static/shots';
const outDocs = '../docs/showcase';
mkdirSync(outApp, { recursive: true });
mkdirSync(outDocs, { recursive: true });

const browser = await chromium.launch();
let failed = 0;
for (const [name, login, path, viewport, scale] of shots) {
  const ctx = await browser.newContext({ viewport, deviceScaleFactor: scale, locale: 'id-ID', timezoneId: 'Asia/Jakarta' });
  const page = await ctx.newPage();
  const errors = [];
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', (e) => errors.push(e.message));
  if (login) {
    const res = await ctx.request.post(`${base}/masuk`, { form: { login }, maxRedirects: 0 });
    if (res.status() !== 303) throw new Error(`login ${login}: ${res.status()}`);
  }
  await page.goto(base + path, { waitUntil: 'networkidle' });
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(name === 'demo' ? 2500 : 300);
  // Landing images on the site; full pages for the docs. Phone views of
  // the desk app are for the docs only.
  if (!name.startsWith('landing') && !name.endsWith('-ponsel') && name !== 'demo') {
    await page.screenshot({ path: `${outApp}/${name}.jpg`, type: 'jpeg', quality: 82 });
  }
  await page.screenshot({ path: `${outDocs}/${name}.png`, fullPage: name.startsWith('landing') || name === 'laporan' });
  if (errors.length) {
    failed++;
    console.log(`${name}: ${errors.join(' | ')}`);
  } else {
    console.log(`${name}: ok`);
  }
  await ctx.close();
}
await browser.close();
if (failed) process.exit(1);
