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

  // Картинки из наборов ассетов (web/assets/halloween, фон вырезан).
  const A = "assets/halloween/";
  const img = (cls, file, style) =>
    `<img class="${cls}" src="${A}${file}.png" alt=""${style ? ` style="${style}"` : ""} draggable="false">`;

  // Портреты монстров для эмблем и аватаров без фото.
  const MONSTERS = ["m-vampire", "m-pumpkin", "m-reaper", "m-witch", "m-zombie", "m-raven", "m-ghoul", "m-bat"];
  const EMBLEM_ICONS = { pumpkin: "m-pumpkin", bat: "m-bat", skull: "m-reaper", moon: "m-witch", vampire: "m-vampire", zombie: "m-zombie", raven: "m-raven", ghoul: "m-ghoul" };

  // Портрет монстра для игрока без фото — по его подписному цвету (0..5).
  window.noirMonster = function (color) {
    return `${A}${MONSTERS[((color % 6) + 6) % 6]}.png`;
  };

  // ---------- Эмблемы: тёмный круг с портретом монстра и ободком цвета ----------
  // accs — необязательные номера подписных цветов для каждой эмблемы (иначе цвет родителя).
  window.noirEmblems = function (names, accs) {
    return `<div class="emblems">${(names || ["pumpkin", "bat", "skull", "moon"]).map((n, i) =>
      `<span class="emblem${accs ? " acc-" + accs[i % accs.length] : ""}">${img("", EMBLEM_ICONS[n] || "m-pumpkin")}</span>`).join("")}</div>`;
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
