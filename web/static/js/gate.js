// Gate scanner. A pass is decided on the phone: the Ed25519 signature is
// checked with WebCrypto against the pesantren's public key, then the scan
// is queued in IndexedDB and sent when there is signal. Sending twice is
// harmless; the server keys each scan by its UUID v7.
import { openDB } from '/static/vendor/idb.js';

const $ = (id) => document.getElementById(id);
const db = await openDB('santrilink-gate', 1, {
  upgrade(d) {
    d.createObjectStore('meta');
    d.createObjectStore('queue', { keyPath: 'id' });
  },
});

let sync = null; // last key sync: keys, revoked, passes, clock offset
let busy = false;

// ---------- clock: the demo runs on a locked server time ----------
const now = () => Date.now() + (sync ? sync.offset : 0);
const clock = (ms) => new Date(ms).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Jakarta' }).replace(':', '.');
// when is "16.00" today, otherwise "24 Des 16.00".
const when = (ms) => {
  const day = (t) => new Date(t).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', timeZone: 'Asia/Jakarta' });
  return day(ms) === day(now()) ? clock(ms) : `${day(ms)} ${clock(ms)}`;
};
const minutes = (m) => (m < 60 ? `${m} menit` : `${Math.floor(m / 60)} jam${m % 60 ? ` ${m % 60} menit` : ''}`);

// ---------- UUID v7: time ordered, made on the phone ----------
function uuidv7() {
  const b = crypto.getRandomValues(new Uint8Array(16));
  let t = BigInt(Date.now());
  for (let i = 5; i >= 0; i--) { b[i] = Number(t & 0xffn); t >>= 8n; }
  b[6] = (b[6] & 0x0f) | 0x70;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

// ---------- pass token: SL1.<payload>.<signature>, base64url ----------
const b64url = (s) => {
  if (!/^[A-Za-z0-9_-]*$/.test(s)) throw new Error('format');
  const bin = atob(s.replace(/-/g, '+').replace(/_/g, '/') + '==='.slice((s.length + 3) % 4));
  return Uint8Array.from(bin, (c) => c.charCodeAt(0));
};
const hex = (buf) => [...new Uint8Array(buf)].map((x) => x.toString(16).padStart(2, '0')).join('');

async function keyId(raw) {
  return hex(await crypto.subtle.digest('SHA-256', raw)).slice(0, 8);
}

// verify returns the claims of a valid pass or throws a sentence for the
// gate screen. Same rules as internal/pass on the server.
async function verify(token) {
  const parts = token.trim().split('.');
  if (parts.length !== 3 || parts[0] !== 'SL1') throw new Error('Kode ini bukan surat izin SantriLink.');
  let claims, sig;
  try {
    claims = JSON.parse(new TextDecoder().decode(b64url(parts[1])));
    sig = b64url(parts[2]);
  } catch {
    throw new Error('Kode ini bukan surat izin SantriLink.');
  }
  const raw = sync.keys.find((k) => k.id === claims.k);
  if (!raw) throw new Error('Surat izin ditandatangani kunci yang tidak dikenal. Sinkronkan ulang saat ada sinyal.');
  const key = await crypto.subtle.importKey('raw', raw.bytes, { name: 'Ed25519' }, false, ['verify']);
  const ok = await crypto.subtle.verify({ name: 'Ed25519' }, key, sig, new TextEncoder().encode(`SL1.${parts[1]}`));
  if (!ok) throw new Error('Tanda tangan surat izin tidak cocok. Kode ini mungkin diubah.');
  const t = Math.floor(now() / 1000);
  if (t < claims.f) throw new Error(`Surat izin belum berlaku. Berlaku mulai ${clock(claims.f * 1000)}.`);
  if (t > claims.u) throw new Error('Surat izin sudah kedaluwarsa.');
  if (sync.revoked.includes(claims.p)) throw new Error('Surat izin ini sudah dicabut pengurus.');
  return claims;
}

// ---------- key sync ----------
async function loadSync() {
  try {
    const res = await fetch('/gerbang/kunci', { cache: 'no-store' });
    if (!res.ok) throw new Error(res.status);
    const body = await res.json();
    const stored = { ...body, offset: body.now - Date.now(), syncedAt: body.now };
    await db.put('meta', stored, 'sync');
    return stored;
  } catch {
    return db.get('meta', 'sync');
  }
}

async function prepare(stored) {
  const keys = [];
  for (const k of stored.keys) {
    const bytes = Uint8Array.from(atob(k), (c) => c.charCodeAt(0));
    keys.push({ id: await keyId(bytes), bytes });
  }
  return { ...stored, keys };
}

// ---------- queue ----------
const forcedOffline = () => $('g-offline').checked;
const online = () => navigator.onLine && !forcedOffline();

async function flush() {
  if (!online()) return renderLine();
  for (const scan of await db.getAll('queue')) {
    try {
      const res = await fetch('/gerbang/pindai', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(scan),
      });
      const out = await res.json();
      await db.delete('queue', scan.id);
      if (res.status === 409 || res.status === 422) {
        // The server saw it differently: tell the guard, the pengurus sees it too.
        show('no', 'Bentrok saat dikirim', out.message);
      }
    } catch {
      break; // no signal after all; try again later
    }
  }
  renderLine();
}

async function renderLine() {
  const waiting = (await db.getAll('queue')).length;
  const line = $('g-line');
  line.classList.toggle('warn', !online() || waiting > 0);
  if (!sync) {
    line.textContent = 'Kunci tanda tangan belum pernah disinkronkan. Sambungkan ke internet sekali.';
  } else if (!online()) {
    line.textContent = `Tanpa sinyal · verifikasi tetap jalan · ${waiting} pindaian menunggu dikirim`;
  } else if (waiting > 0) {
    line.textContent = `Mengirim ${waiting} pindaian…`;
  } else {
    line.textContent = `Tersambung · kunci disinkronkan ${clock(sync.syncedAt)} · semua pindaian terkirim`;
  }
}

// ---------- result ----------
function show(tone, title, body, kind = '') {
  const box = $('g-result');
  box.hidden = false;
  box.className = `g-result g-${tone}`;
  $('g-result-kind').textContent = kind;
  $('g-result-title').textContent = title;
  $('g-result-body').textContent = body;
  if (navigator.vibrate) navigator.vibrate(tone === 'no' ? [80, 60, 80] : 40);
  box.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
}

function addRecent(name, room, label, tone, note) {
  const li = document.createElement('li');
  li.className = 'm-kabar';
  li.innerHTML = '<span><b></b><small></small></span><span class="g-recent-end"><b></b><time></time></span>';
  li.querySelector('span b').textContent = name;
  li.querySelector('small').textContent = note ? `${room} · ${note}` : room;
  const end = li.querySelector('.g-recent-end b');
  end.textContent = label;
  end.className = `t-${tone}`;
  li.querySelector('time').textContent = clock(now());
  const list = $('g-recent');
  list.prepend(li);
  while (list.children.length > 5) list.lastElementChild.remove();
}

// handle decides on one token: verify, pick the direction from what the
// phone knows, update local state and queue the scan.
async function handle(token) {
  if (busy || !sync) return;
  busy = true;
  try {
    const claims = await verify(token);
    const p = sync.passes[claims.p];
    if (!p) throw new Error('Surat izin sah, tetapi izinnya sudah selesai atau belum disinkronkan.');
    const direction = p.status === 'approved' ? 'out' : p.status === 'out' ? 'in' : null;
    if (!direction) throw new Error(`${p.name} sudah tercatat kembali. Surat izin ini tidak berlaku lagi.`);
    const at = now();
    const offline = !online();
    await db.put('queue', { id: uuidv7(), token, direction, at, offline });
    const note = offline ? 'dipindai tanpa sinyal' : '';
    if (direction === 'out') {
      p.status = 'out';
      show('ok', `${p.name} boleh keluar`, `${p.room} · kembali paling lambat ${when(p.due)}.`, 'Keluar');
      addRecent(p.name, p.room, 'Keluar', 'olive', note);
    } else {
      p.status = 'returned';
      const late = Math.floor((at - p.due) / 60000);
      if (late >= 1) {
        show('late', `${p.name} kembali, terlambat ${minutes(late)}`, 'Tercatat. Pengurus dan wali dikabari.', 'Kembali');
        addRecent(p.name, p.room, `Kembali, terlambat ${minutes(late)}`, 'late', note);
      } else {
        show('ok', `Selamat datang kembali, ${p.name.split(' ')[0]}`, `${p.room} · tepat waktu.`, 'Kembali');
        addRecent(p.name, p.room, 'Kembali', 'ok', note);
      }
    }
    await db.put('meta', { ...(await db.get('meta', 'sync')), passes: sync.passes }, 'sync');
    renderPasses();
    await flush();
  } catch (err) {
    show('no', 'Tolak', err.message, 'Tidak sah');
  } finally {
    setTimeout(() => { busy = false; }, 1200);
  }
}

// ---------- demo list: passes active today ----------
function renderPasses() {
  const list = $('g-passes');
  list.replaceChildren();
  const entries = Object.values(sync.passes).filter((p) => p.status === 'approved' || p.status === 'out').slice(0, 5);
  if (!entries.length) {
    list.innerHTML = '<li class="g-empty">Tidak ada surat izin aktif.</li>';
    return;
  }
  for (const p of entries) {
    const li = document.createElement('li');
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'g-pass';
    btn.innerHTML = '<span><b></b><small></small></span><span class="g-pass-go"></span>';
    btn.querySelector('b').textContent = p.name;
    btn.querySelector('small').textContent = `${p.room} · ${p.status === 'out' ? (p.due < now() ? `di luar, lewat batas ${when(p.due)}` : `di luar, kembali ${when(p.due)}`) : 'belum keluar'}`;
    btn.querySelector('.g-pass-go').textContent = p.status === 'out' ? 'Pindai kembali' : 'Pindai keluar';
    btn.addEventListener('click', () => handle(p.token));
    li.append(btn);
    list.append(li);
  }
}

// ---------- camera: BarcodeDetector, else zxing-wasm ----------
async function detector() {
  if ('BarcodeDetector' in window) {
    const formats = await BarcodeDetector.getSupportedFormats();
    if (formats.includes('qr_code')) {
      const d = new BarcodeDetector({ formats: ['qr_code'] });
      return async (video) => (await d.detect(video))[0]?.rawValue;
    }
  }
  await new Promise((ok, fail) => {
    const s = document.createElement('script');
    s.src = '/static/vendor/zxing/reader.js';
    s.onload = ok;
    s.onerror = fail;
    document.head.append(s);
  });
  ZXingWASM.setZXingModuleOverrides({ locateFile: (file) => `/static/vendor/zxing/${file}` });
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  return async (video) => {
    canvas.width = video.videoWidth;
    canvas.height = video.videoHeight;
    ctx.drawImage(video, 0, 0);
    const found = await ZXingWASM.readBarcodes(ctx.getImageData(0, 0, canvas.width, canvas.height), { formats: ['QRCode'] });
    return found.find((r) => r.isValid)?.text;
  };
}

async function startCamera() {
  const btn = $('g-camera');
  btn.disabled = true;
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
    const video = $('g-video');
    video.srcObject = stream;
    await video.play();
    $('g-idle').hidden = true;
    $('g-view').classList.add('live');
    btn.hidden = true;
    const read = await detector();
    const tick = async () => {
      if (!busy && video.readyState >= 2) {
        const text = await read(video).catch(() => null);
        if (text) await handle(text);
      }
      setTimeout(tick, 250);
    };
    tick();
  } catch {
    btn.disabled = false;
    show('no', 'Kamera tidak bisa dibuka', 'Izinkan akses kamera di pengaturan browser, atau pakai daftar surat izin di bawah.', 'Kamera');
  }
}

// ---------- start ----------
const stored = await loadSync();
if (stored) {
  sync = await prepare(stored);
  renderPasses();
}
renderLine();
$('g-camera').addEventListener('click', startCamera);
$('g-offline').addEventListener('change', flush);
addEventListener('online', flush);
addEventListener('offline', renderLine);
setInterval(flush, 15000);
flush();
