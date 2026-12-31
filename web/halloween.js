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
  //
  // Чтобы не подвисало, стая рисуется заранее и один раз — в несколько больших
  // слоёв (дальние мыши; ближние с крыльями вверх и вниз), а во время пролёта
  // браузер только двигает слои и переключает кадры крыльев (transform и
  // opacity — без перерисовки, на композиторе, даже пока страница занята).
  const SWARM_MS = 2400;
  const reducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
  // Сколько длится пролёт (0 — анимации отключены в системе).
  window.noirSwarmMs = () => (reducedMotion() ? 0 : SWARM_MS);

  const batImg = new Image();
  batImg.src = `${A}bats.webp`;
  const batReady = batImg.decode().catch(() => {});

  let swarm = null; // готовая стая под текущий размер окна
  function buildSwarm() {
    const W = innerWidth, H = innerHeight, M = Math.max(W, H);
    const rnd = (a, b) => a + Math.random() * (b - a);
    // Редкий «хвост» F по краям и плотное ядро C (шире экрана) посередине.
    const F = 0.45 * W, C = 1.5 * W, Wc = 2 * F + C;

    const bats = [];
    const sizeOf = () => rnd(0.09, 0.2) * M;
    const avg = 0.145 * M, per = avg * avg * 0.5 * 0.55; // площадь, которую закрывает одна мышь
    // Ядро: сетка с разбросом, чтобы не было дыр.
    const cols = Math.max(5, Math.round(C / (avg * 0.55))), rows = Math.max(4, Math.round(H / (avg * 0.32)));
    for (let r = 0; r < rows; r++) {
      for (let c = 0; c < cols; c++) bats.push([F + (c + rnd(.1, .9)) * C / cols, (r + rnd(.1, .9)) * H / rows, sizeOf()]);
    }
    // Хвосты: чем дальше от ядра, тем реже.
    const tail = Math.round(F * H / per * 0.45);
    for (let i = 0; i < tail; i++) {
      const d = Math.pow(Math.random(), 1.8) * F; // расстояние от ядра
      bats.push([Math.random() < 0.5 ? F - d : F + C + d, rnd(0, H), sizeOf() * (1 - d / F * 0.4)]);
    }
    bats.sort((p, q) => p[2] - q[2]); // мелкие (дальние) — первыми
    const split = 0.14 * M;

    // Слой — canvas на всю стаю; scale — его разрешение относительно CSS-пикселей
    // (дальний слой мельче и чуть размыт, как не в фокусе).
    const layer = (scale, cls) => {
      const c = document.createElement("canvas");
      c.className = cls;
      c.width = Math.round(Wc * scale); c.height = Math.round(H * 1.1 * scale);
      const g = c.getContext("2d");
      g.scale(scale, scale);
      g.translate(0, H * 0.05);
      return [c, g];
    };
    const near = Math.min(devicePixelRatio || 1, 1, 8000 / Wc);
    const [far, gf] = layer(near * 0.6, "far");
    const [up, gu] = layer(near, "near up");
    const [down, gd] = layer(near, "near down");
    const iw = batImg.naturalWidth, ih = batImg.naturalHeight;
    // k — сжатие крыльев по вертикали (взмах).
    const draw = (g, x, y, size, k, tilt) => {
      const h = size * ih / iw;
      g.save();
      g.translate(x, y);
      g.rotate(tilt);
      g.drawImage(batImg, -size / 2, -h / 2 + h * (1 - k) * 0.3, size, h * k);
      g.restore();
    };
    for (const g of [gf, gu, gd]) { g.shadowColor = "rgba(0,0,0,.55)"; g.shadowBlur = 8; g.shadowOffsetY = 5; }
    for (const [x, y, size] of bats) {
      const tilt = rnd(-.24, .24);
      if (size < split) { draw(gf, x, y, size, 1, tilt); continue; }
      // У половины ближних мышей в кадре «up» крылья подняты, у другой — опущены,
      // в кадре «down» наоборот: переключение кадров выглядит как взмахи вразнобой.
      const flip = Math.random() < 0.5;
      draw(gu, x, y, size, flip ? 1 : .72, tilt);
      draw(gd, x, y, size, flip ? .72 : 1, tilt);
    }

    const box = document.createElement("div");
    box.className = "bat-swarm";
    box.setAttribute("aria-hidden", "true");
    const fly = document.createElement("div");
    fly.className = "swarm-fly";
    fly.style.width = Wc + "px";
    const flock = document.createElement("div");
    flock.className = "swarm-flock";
    // Под ядром — мгла, чтобы между мышами экран не просвечивал.
    const pct = (x) => (x / Wc * 100).toFixed(2) + "%";
    flock.style.background = `linear-gradient(90deg, transparent ${pct(F - 0.2 * W)}, var(--night-900) ${pct(F)}, var(--night-900) ${pct(F + C)}, transparent ${pct(F + C + 0.2 * W)})`;
    const bobFar = document.createElement("div"), bobNear = document.createElement("div");
    bobFar.className = bobNear.className = "swarm-bob";
    bobFar.append(far); bobNear.append(up, down);
    flock.append(bobFar, bobNear);
    fly.append(flock);
    box.append(fly);
    swarm = { W, H, F, C, Wc, box, fly, flock, bobFar, bobNear, up, down };
  }

  // Заранее собрать стаю (табло и ведущий зовут при загрузке), чтобы первый
  // пролёт не тратил время на рисование.
  window.noirSwarmPrepare = function () {
    if (reducedMotion()) return;
    batReady.then(() => (window.requestIdleCallback || setTimeout)(() => {
      if (!swarm || swarm.W !== innerWidth || swarm.H !== innerHeight) buildSwarm();
    }));
  };

  window.noirBatSwarm = function (dir, onCovered) {
    if (reducedMotion() || !batImg.naturalWidth) { if (onCovered) onCovered(); return Promise.resolve(); }
    dir = dir < 0 ? -1 : 1;
    if (!swarm || swarm.W !== innerWidth || swarm.H !== innerHeight) buildSwarm();
    const { W, F, C, Wc, box, fly, flock, bobFar, bobNear, up, down } = swarm;
    flock.style.transform = dir < 0 ? "scaleX(-1)" : "";
    document.body.append(box);
    // Шелест стаи — там, где подключены звуки (табло), в такт пролёту.
    if (window.noirSound) noirSound.play("swarm", { arg: { dir, ms: SWARM_MS } });

    // Экран закрыт целиком, пока сдвиг стаи между W-C-F и -F. Стая влетает
    // быстро, в этом промежутке притормаживает (держит экран закрытым
    // четверть пролёта) и улетает; содержимое подменяется ровно посередине.
    const xs = [-Wc, W - C - F + 2, -F - 2, W];
    if (dir < 0) xs.reverse();
    const anims = [
      fly.animate(xs.map((x, i) => ({ transform: `translate3d(${x}px,0,0)`, offset: [0, .37, .63, 1][i] })),
        { duration: SWARM_MS, easing: "linear", fill: "both" }),
      // Покачивание слоёв и взмахи крыльев (переключение кадров).
      bobFar.animate([{ transform: "translate3d(0,-1.5%,0)" }, { transform: "translate3d(0,1.5%,0)" }],
        { duration: 520, direction: "alternate", iterations: Infinity, easing: "ease-in-out" }),
      bobNear.animate([{ transform: "translate3d(0,1.2%,0)" }, { transform: "translate3d(0,-1.2%,0)" }],
        { duration: 410, direction: "alternate", iterations: Infinity, easing: "ease-in-out" }),
      up.animate([{ opacity: 1 }, { opacity: 0 }], { duration: 110, direction: "alternate", iterations: Infinity, easing: "steps(1, end)" }),
      down.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 110, direction: "alternate", iterations: Infinity, easing: "steps(1, end)" }),
    ];

    // Подмена и завершение — по таймерам, а не по кадрам: во вкладке в фоне
    // кадры не идут, а игра должна продолжаться.
    if (onCovered) setTimeout(onCovered, SWARM_MS / 2);
    return new Promise((resolve) => setTimeout(() => {
      anims.forEach((a) => a.cancel());
      box.remove();
      resolve();
    }, SWARM_MS + 30));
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
