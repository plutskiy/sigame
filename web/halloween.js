// Декор темы «Хэллоуин-нуар»: паутина, призраки, летучие мыши, зомби и вампир по
// краям экрана (картинки из наборов ассетов в web/assets/halloween), плюс
// эмблемы, портреты монстров и плакат для лобби. Не перехватывает клики.
(function () {
  const NS = 'xmlns="http://www.w3.org/2000/svg"';
  const INK = "#0a0c11", CREAM = "#f3e6cf", RED = "#c8302a", RED_DEEP = "#7e1a16", PUMPKIN = "#ff7518", NAVY = "#1f3550";

  // Паутина в углу: лучи из точки (0,0) и провисающие кольца между ними.
  function web(cls) {
    const R = 220, spokes = 7, rings = [28, 58, 92, 130, 172];
    const pt = (r, i) => {
      const a = (Math.PI / 2) * (i / (spokes - 1));
      return [r * Math.cos(a), r * Math.sin(a)];
    };
    let d = "";
    for (let i = 0; i < spokes; i++) {
      const [x, y] = pt(R * 1.45, i);
      d += `M0 0L${x.toFixed(1)} ${y.toFixed(1)}`;
    }
    for (const r of rings) {
      for (let i = 0; i < spokes - 1; i++) {
        const [x1, y1] = pt(r, i), [x2, y2] = pt(r, i + 1);
        const cx = (x1 + x2) / 2 * 0.86, cy = (y1 + y2) / 2 * 0.86;
        d += `M${x1.toFixed(1)} ${y1.toFixed(1)}Q${cx.toFixed(1)} ${cy.toFixed(1)} ${x2.toFixed(1)} ${y2.toFixed(1)}`;
      }
    }
    return `<svg ${NS} class="hw-web ${cls}" viewBox="0 0 ${R} ${R}">
      <path d="${d}" fill="none" stroke="${CREAM}" stroke-width="1.2" stroke-linecap="round"/></svg>`;
  }

  // Картинки из наборов ассетов: апскейл x4 и перекраска в палитру темы
  // делаются заранее (см. web/assets/halloween/README.md).
  const A = "assets/halloween/";
  const img = (cls, file, style) =>
    `<img class="${cls}" src="${A}${file}.webp" alt=""${style ? ` style="${style}"` : ""} draggable="false">`;
  const acc = (n) => ((n % 6) + 6) % 6;

  // Портрет монстра для игрока без фото — свой для каждого подписного цвета
  // (вампир, тыква, жнец, ведьма, зомби, ворон), перекрашен в этот цвет.
  window.noirMonster = function (color) {
    return `${A}avatar-${acc(color)}.webp`;
  };

  // ---------- Эмблемы: тёмный круг с портретом монстра и ободком цвета ----------
  const EMBLEM_ICONS = { pumpkin: "pumpkin", bat: "bat", skull: "reaper", moon: "witch" };
  // accs — номера подписных цветов по эмблемам (по кругу); по умолчанию красный.
  window.noirEmblems = function (names, accs) {
    accs = accs && accs.length ? accs : [0];
    return `<div class="emblems">${(names || ["pumpkin", "bat", "skull", "moon"]).map((n, i) => {
      const c = acc(accs[i % accs.length]);
      return `<span class="emblem acc-${c}">${img("", `e-${EMBLEM_ICONS[n] || "pumpkin"}-${c}`)}</span>`;
    }).join("")}</div>`;
  };

  // Летучие мыши и брызги для плакатных панелей.
  window.noirBats = function () {
    return `<div class="noir-bats" aria-hidden="true">
      ${img("nb nb1", "bats")}${img("nb nb2", "bats")}
      <svg ${NS} class="nb-drops" viewBox="0 0 100 60"><g fill="${RED}"><circle cx="20" cy="40" r="5"/><circle cx="30" cy="50" r="2.4"/><circle cx="12" cy="52" r="1.8"/><circle cx="82" cy="18" r="3.4"/></g></svg>
    </div>`;
  };

  // Плакат для лобби: «Хозяин игры» в цилиндре с фонарём на красной луне.
  window.noirHostIllustration = function () {
    return `<div class="noir-poster">${img("noir-host", "host")}</div>`;
  };

  // Стая летучих мышей пролетает через весь экран: dir = 1 — слева направо
  // (вопрос появился), -1 — справа налево (вопрос ушёл). Клики не перехватывает.
  window.noirBatSwarm = function (dir) {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    dir = dir < 0 ? -1 : 1;
    const W = innerWidth, H = innerHeight, small = W < 600;
    const box = document.createElement("div");
    box.className = "bat-swarm";
    box.setAttribute("aria-hidden", "true");
    document.body.append(box);

    const rnd = (a, b) => a + Math.random() * (b - a);
    const n = small ? 9 : 16;
    // Стая летит «облаком» вокруг общей волнистой траектории.
    const midY = H * rnd(.3, .55), amp = H * rnd(.08, .16);
    let left = n;
    for (let i = 0; i < n; i++) {
      const size = small ? rnd(46, 96) : rnd(70, 190);
      const dy = rnd(-.28, .28) * H, phase = rnd(0, Math.PI * 2);
      const el = document.createElement("i");
      el.style.width = size + "px";
      el.innerHTML = img("", "bats");
      box.append(el);

      const frames = [];
      for (let k = 0; k <= 6; k++) {
        const t = k / 6;
        let x = -size - 60 + t * (W + 2 * size + 120);
        if (dir < 0) x = W - x - size;
        const y = midY + dy + Math.sin(phase + t * Math.PI * 2.2) * amp - size / 2;
        const tilt = Math.cos(phase + t * Math.PI * 2.2) * 14 * dir;
        frames.push({ transform: `translate(${x.toFixed(0)}px, ${y.toFixed(0)}px) rotate(${tilt.toFixed(1)}deg) scaleX(${dir})` });
      }
      el.animate(frames, {
        duration: rnd(1500, 2300), delay: rnd(0, 650) + (dir < 0 ? 0 : i * 18),
        easing: "cubic-bezier(.35,.1,.55,.95)", fill: "both",
      }).finished.then(() => { if (--left === 0) box.remove(); });
    }
  };

  const root = document.createElement("div");
  root.className = "hw-decor";
  root.setAttribute("aria-hidden", "true");
  root.innerHTML =
    web("tl") + web("tr") + web("bl") +
    img("hw-ghost g1", "ghost-cream", "left:21%") + img("hw-ghost g2", "ghost-red", "right:17%") +
    img("hw-bat b1", "bats") + img("hw-bat b2", "bats") + img("hw-bat b3", "bats") +
    img("hw-zombie", "zombie") + img("hw-vampire", "vampire");
  document.body.prepend(root);
})();
