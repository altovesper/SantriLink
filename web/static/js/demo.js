// Fit the three devices to the window: one shared scale so their real
// pixel sizes stay in proportion, like holding them side by side.
(() => {
  const stage = document.querySelector('[data-stage]');
  if (!stage) return;
  const devs = [...stage.querySelectorAll('[data-dev]')];
  const fit = () => {
    const shown = devs.filter((d) => getComputedStyle(d).display !== 'none');
    const cs = getComputedStyle(stage);
    const availW = stage.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    const top = stage.getBoundingClientRect().top + window.scrollY;
    const availH = Math.max(420, window.innerHeight - top - 150);
    const sumW = shown.reduce((n, d) => n + Number(getComputedStyle(d).getPropertyValue('--w')) + (d.classList.contains('dev-phone') ? 20 : 24), 0);
    const maxH = Math.max(...shown.map((d) => Number(getComputedStyle(d).getPropertyValue('--h')) + 60));
    const gaps = (shown.length - 1) * 56;
    const s = Math.min(1, (availW - 8) / (sumW + gaps), availH / maxH);
    stage.style.setProperty('--s', s.toFixed(4));
  };
  window.addEventListener('resize', fit);
  fit();

  // Small screens show one device at a time.
  document.querySelectorAll('[data-pick]').forEach((b) => b.addEventListener('click', () => show(b.dataset.pick)));
  const show = (id) => {
    document.querySelectorAll('[data-pick]').forEach((b) => b.setAttribute('aria-selected', String(b.dataset.pick === id)));
    devs.forEach((d) => d.classList.toggle('on', d.dataset.dev === id));
    fit();
  };

  // A scenario step points at the device it happens on.
  document.querySelectorAll('[data-focus]').forEach((li) => li.addEventListener('click', () => {
    const id = li.dataset.focus;
    document.querySelectorAll('[data-focus]').forEach((x) => x.classList.toggle('on', x === li));
    devs.forEach((d) => d.classList.toggle('focus', d.dataset.dev === id));
    if (window.matchMedia('(max-width: 1099px)').matches) show(id);
  }));

  document.querySelectorAll('[data-reload]').forEach((b) => b.addEventListener('click', () => {
    const f = stage.querySelector(`[data-dev="${b.dataset.reload}"] iframe`);
    try { f.contentWindow.location.reload(); } catch { f.src = f.src; }
  }));
})();
