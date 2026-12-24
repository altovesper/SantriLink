// The landing's day: three scenes of the pondok, switched by the pondok
// clock. The tour moves on by itself, holds while the pointer is over the
// scene, stops for good once someone picks an hour or presses the button,
// and never starts under reduced motion.
(() => {
  const day = document.querySelector('.day');
  if (!day) return;

  const SCENES = { siang: [13, 0], isya: [20, 15], malam: [21, 0] };
  const ORDER = ['malam', 'siang', 'isya'];
  const STEP = 7000;
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;

  const clock = day.querySelector('[data-clock]');
  const buttons = [...day.querySelectorAll('[data-go]')];
  const lines = [...day.querySelectorAll('[data-line]')];
  const titles = [...day.querySelectorAll('[data-title]')];
  const date = clock.textContent.trim();
  const progress = day.querySelector('.day-progress');
  const pause = day.querySelector('[data-pause]');

  let scene = day.dataset.scene || 'malam';
  let started = performance.now();
  let touring = !reduced;
  let held = false;
  let heldAt = 0;
  let visible = true;

  const two = (n) => String(n).padStart(2, '0');

  function show(name) {
    scene = name;
    started = performance.now();
    day.dataset.scene = name;
    buttons.forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.go === name)));
    lines.forEach((l) => { l.hidden = l.dataset.line !== name; });
    titles.forEach((t) => { t.hidden = t.dataset.title !== name; });
    tick();
  }

  // The scene's clock runs from its hour, one real second per second.
  function tick() {
    const [h, m] = SCENES[scene];
    const s = Math.floor((performance.now() - started) / 1000);
    const mm = m + Math.floor(s / 60);
    clock.innerHTML = `<span class="win-date">${date}, </span>${two(h + Math.floor(mm / 60))}.${two(mm % 60)}.${two(s % 60)} WIB`;
    const btn = buttons.find((b) => b.dataset.go === scene);
    if (btn && progress) {
      const box = btn.parentElement.getBoundingClientRect();
      const r = btn.getBoundingClientRect();
      const share = touring ? Math.min(1, (performance.now() - started) / STEP) : 1;
      progress.style.left = `${r.left - box.left}px`;
      progress.style.width = `${r.width * share}px`;
    }
  }

  function loop() {
    if (touring && visible && !document.hidden) {
      if (held) started += performance.now() - heldAt, heldAt = performance.now();
      else if (performance.now() - started >= STEP) show(ORDER[(ORDER.indexOf(scene) + 1) % ORDER.length]);
    }
    tick();
  }

  function stop() {
    touring = false;
    pause.textContent = 'Putar otomatis';
    pause.setAttribute('aria-pressed', 'false');
    tick();
  }

  buttons.forEach((b) => b.addEventListener('click', () => { stop(); show(b.dataset.go); }));
  pause.hidden = false;
  pause.setAttribute('aria-pressed', String(touring));
  pause.textContent = touring ? 'Hentikan putaran' : 'Putar otomatis';
  pause.addEventListener('click', () => {
    if (touring) return stop();
    touring = true;
    started = performance.now();
    pause.textContent = 'Hentikan putaran';
    pause.setAttribute('aria-pressed', 'true');
  });

  const top = day;
  top.addEventListener('pointerenter', (e) => { if (e.pointerType === 'mouse') { held = true; heldAt = performance.now(); } });
  top.addEventListener('pointerleave', () => { held = false; });
  new IntersectionObserver((es) => { visible = es.some((e) => e.isIntersecting); }).observe(top);

  show(scene);
  setInterval(loop, 250);
})();
