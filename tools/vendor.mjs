// Copies the few browser files SantriLink serves into web/static/vendor.
// Run after changing a version in package.json: npm run vendor
import { cpSync, mkdirSync, rmSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const nm = 'node_modules';
const out = '../web/static/vendor';
rmSync(out, { recursive: true, force: true });

const files = {
  'htmx.min.js': 'htmx.org/dist/htmx.min.js',
  'htmx-sse.min.js': 'htmx-ext-sse/dist/sse.min.js',
  'zxing/reader.js': 'zxing-wasm/dist/iife/reader/index.js',
  'zxing/zxing_reader.wasm': 'zxing-wasm/dist/reader/zxing_reader.wasm',
  'idb.js': 'idb/build/index.js',
  'fonts/fraunces.woff2': '@fontsource-variable/fraunces/files/fraunces-latin-wght-normal.woff2',
  'fonts/hanken-400.woff2': '@fontsource/hanken-grotesk/files/hanken-grotesk-latin-400-normal.woff2',
  'fonts/hanken-500.woff2': '@fontsource/hanken-grotesk/files/hanken-grotesk-latin-500-normal.woff2',
  'fonts/hanken-600.woff2': '@fontsource/hanken-grotesk/files/hanken-grotesk-latin-600-normal.woff2',
  'fonts/hanken-700.woff2': '@fontsource/hanken-grotesk/files/hanken-grotesk-latin-700-normal.woff2',
  'fonts/plex-mono-400.woff2': '@fontsource/ibm-plex-mono/files/ibm-plex-mono-latin-400-normal.woff2',
  'fonts/plex-mono-500.woff2': '@fontsource/ibm-plex-mono/files/ibm-plex-mono-latin-500-normal.woff2',
};
for (const [to, from] of Object.entries(files)) {
  mkdirSync(dirname(join(out, to)), { recursive: true });
  cpSync(join(nm, from), join(out, to));
}

// One icon set (Lucide), only the icons the templates use.
const icons = [
  'search-x', 'camera', 'wifi', 'cloud-upload', 'message-circle', 'user-round-check', 'flashlight',
  'layout-dashboard', 'moon-star', 'door-open', 'users', 'book-open', 'file-text', 'settings',
  'search', 'log-out', 'chevron-left', 'chevron-right', 'chevron-down', 'check', 'x', 'clock',
  'triangle-alert', 'arrow-left-right', 'qr-code', 'scan-line', 'bell', 'house', 'user',
  'wifi-off', 'refresh-cw', 'printer', 'shield-check', 'calendar-days', 'info', 'plus',
  'circle-check', 'circle-x', 'send', 'clipboard-check', 'database', 'lock', 'smartphone',
  'monitor', 'arrow-right', 'history', 'list-checks', 'key-round', 'zap', 'mail',
];
mkdirSync(join(out, 'icons'), { recursive: true });
for (const name of icons) {
  let svg = readFileSync(join(nm, 'lucide-static/icons', name + '.svg'), 'utf8');
  svg = svg.replace(/<!--[\s\S]*?-->/g, '').replace(/\s*class="[^"]*"/, '').trim();
  writeFileSync(join(out, 'icons', name + '.svg'), svg + '\n');
}
console.log(`vendored ${Object.keys(files).length} files and ${icons.length} icons`);
