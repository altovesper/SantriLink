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
