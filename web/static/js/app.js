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
