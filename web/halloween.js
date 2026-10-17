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

  // Стая летучих мышей проносится через экран сплошной стеной: dir = 1 — слева
  // направо (вопрос появился), -1 — справа налево (вопрос ушёл). В середине
  // пролёта экран закрыт целиком — тогда вызывается onCovered, чтобы подменить
  // содержимое незаметно. Промис выполняется, когда стая улетела.
  const SWARM_MS = 2400;
  const reducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
  // Сколько длится пролёт (0 — анимации отключены в системе).
  window.noirSwarmMs = () => (reducedMotion() ? 0 : SWARM_MS);

  window.noirBatSwarm = function (dir, onCovered) {
    if (reducedMotion()) { if (onCovered) onCovered(); return Promise.resolve(); }
    dir = dir < 0 ? -1 : 1;
    const W = innerWidth, H = innerHeight, M = Math.max(W, H);
    const rnd = (a, b) => a + Math.random() * (b - a);
    // Стая: редкий «хвост» F по краям и плотное ядро C (шире экрана) посередине.
    const F = 0.45 * W, C = 1.5 * W, Wc = 2 * F + C;

    const box = document.createElement("div");
    box.className = "bat-swarm";
    box.setAttribute("aria-hidden", "true");
    const fly = document.createElement("div");
    fly.className = "swarm-fly";
    fly.style.width = Wc + "px";
    const flock = document.createElement("div");
    flock.className = "swarm-flock";
    if (dir < 0) flock.style.transform = "scaleX(-1)";
    // Под ядром — тёмная мгла, чтобы между мышами экран не просвечивал.
    const pct = (x) => (x / Wc * 100).toFixed(2) + "%";
    flock.style.background = `linear-gradient(90deg, transparent ${pct(F - 0.2 * W)}, var(--night-900) ${pct(F)}, var(--night-900) ${pct(F + C)}, transparent ${pct(F + C + 0.2 * W)})`;

    const bat = (x, y, size) => {
      const el = document.createElement("i");
      el.style.cssText = `left:${(x - size / 2).toFixed(0)}px;top:${(y - size / 4).toFixed(0)}px;width:${size.toFixed(0)}px;` +
        `animation-duration:${rnd(.5, .9).toFixed(2)}s;animation-delay:-${rnd(0, .9).toFixed(2)}s;--tilt:${rnd(-14, 14).toFixed(0)}deg`;
      el.innerHTML = img("", "bats");
      flock.append(el);
    };
    const sizeOf = () => rnd(0.09, 0.2) * M;
    const avg = 0.145 * M, per = avg * avg * 0.5 * 0.55; // площадь, которую закрывает одна мышь
    // Ядро: сетка с разбросом, чтобы не было дыр.
    const cols = Math.max(5, Math.round(C / (avg * 0.55))), rows = Math.max(4, Math.round(H / (avg * 0.32)));
    for (let r = 0; r < rows; r++) {
      for (let c = 0; c < cols; c++) {
        bat(F + (c + rnd(.1, .9)) * C / cols, (r + rnd(.1, .9)) * H / rows, sizeOf());
      }
    }
    // Хвосты: чем дальше от ядра, тем реже.
    const tail = Math.round(F * H / per * 0.45);
    for (let i = 0; i < tail; i++) {
      const d = Math.pow(Math.random(), 1.8) * F; // расстояние от ядра
      const x = Math.random() < 0.5 ? F - d : F + C + d;
      bat(x, rnd(0, H), sizeOf() * (1 - d / F * 0.4));
    }
    fly.append(flock);
    box.append(fly);
    document.body.append(box);

    // Экран закрыт целиком, пока сдвиг стаи между W-C-F и -F. Стая влетает
    // быстро, в этом промежутке притормаживает (держит экран закрытым
    // четверть пролёта) и улетает; содержимое подменяется ровно посередине.
    const xs = [-Wc, W - C - F + 2, -F - 2, W];
    if (dir < 0) xs.reverse();
    const anim = fly.animate(
      xs.map((x, i) => ({ transform: `translateX(${x}px)`, offset: [0, .37, .63, 1][i] })),
      { duration: SWARM_MS, easing: "linear", fill: "both" });
    if (onCovered) setTimeout(onCovered, SWARM_MS / 2);
    return anim.finished.then(() => box.remove());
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
