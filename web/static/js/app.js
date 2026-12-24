// Keyboard shortcuts for the desk app: "/" focuses search.
document.addEventListener('keydown', (e) => {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey) return;
  const t = e.target;
  if (t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement || t instanceof HTMLSelectElement) return;
  const q = document.getElementById('q');
  if (q) { e.preventDefault(); q.focus(); }
});

// Confirmation toasts leave on their own after a few seconds.
function hideToasts(root) {
  root.querySelectorAll('[data-autohide]').forEach((el) => setTimeout(() => el.remove(), 4200));
}
document.addEventListener('DOMContentLoaded', () => hideToasts(document));
document.addEventListener('htmx:load', (e) => hideToasts(e.detail.elt));

// Mark the clicked cell as the selected one while its note loads.
document.addEventListener('click', (e) => {
  const cell = e.target.closest('[data-cell]');
  if (!cell) return;
  document.querySelectorAll('[data-cell][aria-pressed="true"]').forEach((c) => c.setAttribute('aria-pressed', 'false'));
  cell.setAttribute('aria-pressed', 'true');
});

// On narrow screens the note sits below the grid, so bring it into view
// once a tapped cell's reason has loaded.
document.addEventListener('htmx:afterSwap', (e) => {
  const note = document.getElementById('note');
  if (!note || !e.detail.elt.closest('#note, .note') || !matchMedia('(max-width: 1023px)').matches) return;
  const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
  note.scrollIntoView({ block: 'start', behavior: calm ? 'auto' : 'smooth' });
});

// The demo clock starts at the locked demo time and then runs, so the
// header feels alive while the figures stay the same. It stops an hour on,
// before the evening the data describes is over.
(() => {
  const el = document.querySelector('[data-demo-clock]');
  if (!el) return;
  const start = Number(el.dataset.demoClock);
  const opened = Date.now();
  const days = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
  const two = (n) => String(n).padStart(2, '0');
  const tick = () => {
    // Shift to WIB (UTC+7) and read the parts in UTC.
    const t = new Date(start + Math.min(Date.now() - opened, 3600e3) + 7 * 3600e3);
    el.textContent = `${days[t.getUTCDay()]}, ${t.getUTCDate()} ${months[t.getUTCMonth()]} ${t.getUTCFullYear()}, ` +
      `${two(t.getUTCHours())}.${two(t.getUTCMinutes())}.${two(t.getUTCSeconds())} WIB`;
  };
  tick();
  setInterval(tick, 1000);
})();

// Piket grid paging: one week of nights and five rooms per page; the full
// calendar is one click away. Works on the server-rendered table, so htmx
// swaps of the note panel leave the page where it was.
(() => {
  const ROWS = 5, DAYS = 7;
  const init = (root) => {
    if (root.dataset.pgReady) return;
    root.dataset.pgReady = '1';
    const table = root.querySelector('table.duty');
    if (!table) return;
    const heads = [...table.querySelectorAll('thead th[data-day]')];
    const rows = [...table.querySelectorAll('tbody tr')];
    const weeks = Math.ceil(heads.length / DAYS);
    const pages = Math.ceil(rows.length / ROWS);
    const todayAt = Math.max(0, heads.findIndex((h) => h.classList.contains('today')));
    const selRow = rows.findIndex((r) => r.querySelector('[aria-pressed="true"]'));
    const st = { week: Math.floor(todayAt / DAYS), rows: selRow > 0 ? Math.floor(selRow / ROWS) : 0, full: false };
    const bar = root.querySelector('[data-pgrid-bar]');
    const rowsBox = root.querySelector('[data-pgrid-rows]');
    bar.hidden = false;
    rowsBox.hidden = false;
    const q = (s) => root.querySelector(s);
    const render = () => {
      root.classList.toggle('pgrid-paged', !st.full);
      const d0 = st.week * DAYS, d1 = Math.min(heads.length, d0 + DAYS);
      const r0 = st.rows * ROWS, r1 = Math.min(rows.length, r0 + ROWS);
      heads.forEach((h, i) => h.classList.toggle('pg-off', !st.full && (i < d0 || i >= d1)));
      rows.forEach((r, ri) => {
        r.classList.toggle('pg-off', !st.full && (ri < r0 || ri >= r1));
        [...r.querySelectorAll('td')].forEach((td, i) => td.classList.toggle('pg-off', !st.full && (i < d0 || i >= d1)));
      });
      q('[data-pg-week]').textContent = st.full
        ? `${heads[0].dataset.day} sampai ${heads[heads.length - 1].dataset.day}`
        : `${heads[d0].dataset.day} sampai ${heads[d1 - 1].dataset.day}`;
      q('[data-pg-rows]').textContent = `Kamar ${r0 + 1} sampai ${r1} dari ${rows.length}`;
      q('[data-pg="week:-1"]').disabled = st.full || st.week === 0;
      q('[data-pg="week:1"]').disabled = st.full || st.week >= weeks - 1;
      q('[data-pg="rows:-1"]').disabled = st.rows === 0;
      q('[data-pg="rows:1"]').disabled = st.rows >= pages - 1;
      rowsBox.hidden = st.full;
      const full = q('[data-pg="full"]');
      full.setAttribute('aria-pressed', String(st.full));
      q('[data-pg-full-label]').textContent = st.full ? 'Tampilkan per pekan' : 'Lihat kalender penuh';
    };
    root.addEventListener('click', (e) => {
      const b = e.target.closest('[data-pg]');
      if (!b) return;
      const [k, v] = b.dataset.pg.split(':');
      if (k === 'full') st.full = !st.full;
      else st[k] += Number(v);
      render();
    });
    render();
  };
  const scan = () => document.querySelectorAll('[data-pgrid]').forEach(init);
  document.addEventListener('DOMContentLoaded', scan);
  document.addEventListener('htmx:afterSettle', scan);
  if (document.readyState !== 'loading') scan();
})();
