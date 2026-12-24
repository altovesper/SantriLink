// Fit the devices to the window. Every frame gets the same height; the
// phones show 390 x 844 at one shared scale and the laptop gets whatever
// width is left, rendered at that same scale so text sizes match.
(() => {
  const stage = document.querySelector('[data-stage]');
  if (!stage) return;
  const devs = [...stage.querySelectorAll('[data-dev]')];
  const narrow = () => window.matchMedia('(max-width: 1099px)').matches;
  const BEZEL = 20;

  const fit = () => {
    const top = stage.getBoundingClientRect().top + window.scrollY;
    let H = Math.min(940, Math.max(560, window.innerHeight - top - 28 - 58));
    let s = (H - BEZEL) / 844;
    if (narrow()) {
      const w = stage.clientWidth - 40;
      s = Math.min(s, (w - BEZEL) / 390);
      H = Math.round(844 * s + BEZEL);
    }
    stage.style.setProperty('--s', s.toFixed(4));
    stage.style.setProperty('--H', `${H}px`);
    // The laptop lid is shorter than the phones and sits on the middle line.
    const HD = narrow() ? H : Math.round(H * 0.84);
    stage.style.setProperty('--HD', `${HD}px`);
    devs.forEach((d) => {
      const f = d.querySelector('iframe');
      // The laptop always lays out as a desktop (at least 1280 wide), so it
      // may be drawn a little smaller than the phones.
      let sc = s, iw = 390;
      if (d.classList.contains('dev-desk')) {
        const inner = d.querySelector('.dev-frame').clientWidth; // clientWidth already excludes the bezel
        iw = Math.max(1280, Math.round(inner / s));
        sc = inner / iw;
      }
      f.style.setProperty('--iw', iw);
      f.style.setProperty('--sc', sc.toFixed(4));
      const fh = d.classList.contains('dev-desk') ? HD - 24 : H - BEZEL;
      f.style.setProperty('--ih', Math.round(fh / sc));
    });
  };
  window.addEventListener('resize', fit);
  fit();

  // The frames are the same origin: hide their scrollbars so each screen
  // reads like a device, while wheel and touch scrolling still work.
  const QUIET = 'html,body,*{scrollbar-width:none!important}::-webkit-scrollbar{display:none!important}';
  stage.querySelectorAll('iframe').forEach((f) => {
    const quiet = () => {
      try {
        const doc = f.contentDocument;
        if (!doc || doc.getElementById('demo-quiet')) return;
        const st = doc.createElement('style');
        st.id = 'demo-quiet';
        st.textContent = QUIET;
        doc.head.appendChild(st);
      } catch { /* not ready yet */ }
    };
    f.addEventListener('load', quiet);
    quiet();
  });

  const show = (id) => {
    document.querySelectorAll('[data-pick]').forEach((b) => b.setAttribute('aria-selected', String(b.dataset.pick === id)));
    devs.forEach((d) => d.classList.toggle('on', d.dataset.dev === id));
    fit();
  };
  document.querySelectorAll('[data-pick]').forEach((b) => b.addEventListener('click', () => show(b.dataset.pick)));

  // A scenario step marks the device it happens on.
  const steps = [...document.querySelectorAll('[data-focus]')];
  steps.forEach((b) => b.addEventListener('click', () => {
    steps.forEach((x) => x.setAttribute('aria-pressed', String(x === b)));
    devs.forEach((d) => d.classList.toggle('focus', d.dataset.dev === b.dataset.focus));
    if (narrow()) show(b.dataset.focus);
  }));

  document.querySelectorAll('[data-reload]').forEach((b) => b.addEventListener('click', () => {
    const f = stage.querySelector(`[data-dev="${b.dataset.reload}"] iframe`);
    try { f.contentWindow.location.reload(); } catch { f.src = f.src; }
  }));
})();
