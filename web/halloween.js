// Декор темы «Хэллоуин-нуар»: паутина, пауки, летучие мыши, зомби и вампир по
// краям экрана (плакатная палитра: ночь, крем, красный, тыквенный), плюс
// эмблемы и иллюстрация для лобби. Не перехватывает клики (pointer-events: none).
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

  // Паук на нитке длиной len.
  function spider(cls, style, len) {
    const y = len;
    return `<svg ${NS} class="hw-spider ${cls}" style="${style}" viewBox="0 0 40 ${len + 36}">
      <line x1="20" y1="0" x2="20" y2="${y}" stroke="${CREAM}" stroke-width="0.8" opacity="0.5"/>
      <g stroke="#b9ab90" stroke-width="2" fill="none" stroke-linecap="square">
        <path d="M17 ${y + 12}L8 ${y + 5}L3 ${y + 10}M17 ${y + 15}L7 ${y + 12}L2 ${y + 19}M17 ${y + 18}L8 ${y + 21}L4 ${y + 28}M18 ${y + 20}L12 ${y + 26}L10 ${y + 34}"/>
        <path d="M23 ${y + 12}L32 ${y + 5}L37 ${y + 10}M23 ${y + 15}L33 ${y + 12}L38 ${y + 19}M23 ${y + 18}L32 ${y + 21}L36 ${y + 28}M22 ${y + 20}L28 ${y + 26}L30 ${y + 34}"/>
      </g>
      <ellipse cx="20" cy="${y + 20}" rx="7" ry="9" fill="${NAVY}" stroke="${INK}" stroke-width="2"/>
      <circle cx="20" cy="${y + 9}" r="5" fill="${NAVY}" stroke="${INK}" stroke-width="2"/>
      <circle cx="18" cy="${y + 8}" r="1.3" fill="${RED}"/><circle cx="22" cy="${y + 8}" r="1.3" fill="${RED}"/>
      <path d="M16 ${y + 17}h8M17 ${y + 22}h6" stroke="${RED}" stroke-width="1.6"/>
    </svg>`;
  }

  const BAT_PATH = "M32 6c-2 0-3 2-3 2l-1-3-1 4C22 3 12 1 2 6c5 1 8 4 9 8 3-3 7-3 9 0 2-3 6-3 8 1 1-1 2-2 4-2s3 1 4 2c2-4 6-4 8-1 2-3 6-3 9 0 1-4 4-7 9-8C52 1 42 3 37 9l-1-4-1 3s-1-2-3-2z";

  function bat(cls) {
    return `<svg ${NS} class="hw-bat ${cls}" viewBox="0 0 64 24">
      <path fill="${RED}" stroke="${INK}" stroke-width="1.2" d="${BAT_PATH}"/>
      <circle cx="30.5" cy="9" r="0.9" fill="${CREAM}"/><circle cx="33.5" cy="9" r="0.9" fill="${CREAM}"/>
    </svg>`;
  }

  // Зомби выглядывает из левого нижнего угла и тянет руку. Плакат: жёсткий контур, 4 цвета.
  function zombie() {
    return `<svg ${NS} class="hw-zombie" viewBox="0 0 200 220">
      <g stroke="${INK}" stroke-width="4" stroke-linejoin="round">
        <path d="M150 220V120l-6-18 4-14-8-6 2-16-6-4 1-14 7 10 2-12 6 12 4-12 5 12 5-8-1 14 5 6-6 16 4 20-4 34v100z" fill="#4f7a6e"/>
        <path d="M142 170h32l2 50h-36z" fill="#6b5a3c"/>
        <path d="M20 220c-4-50 8-104 52-112 50-8 78 24 78 70v42z" fill="#5d8a7c"/>
      </g>
      <path d="M32 132c4-18 18-26 26-22-2-10 10-14 16-8 4-8 18-8 22 2 8-4 18 2 18 10" fill="none" stroke="${INK}" stroke-width="9" stroke-linecap="round"/>
      <path d="M48 144l40-8M56 136l2 10M66 134l2 10M76 132l2 10" stroke="${INK}" stroke-width="3" stroke-linecap="round"/>
      <circle cx="62" cy="168" r="16" fill="${CREAM}" stroke="${INK}" stroke-width="3"/>
      <circle cx="66" cy="170" r="5" fill="${INK}"/>
      <ellipse cx="110" cy="166" rx="9" ry="7" fill="${CREAM}" stroke="${INK}" stroke-width="3"/>
      <circle cx="109" cy="168" r="3" fill="${INK}"/>
      <path d="M100 156l20 4" stroke="${INK}" stroke-width="4" stroke-linecap="round"/>
      <path d="M52 198q34 10 66-2l-4 14q-30 8-58-2z" fill="${RED_DEEP}" stroke="${INK}" stroke-width="3"/>
      <path d="M60 200l4 8 5-7 5 8 6-7 5 7 6-8 6 6 6-8" fill="${CREAM}"/>
    </svg>`;
  }

  // Вампир в правом нижнем углу: плащ с высоким воротником, клыки, мигающие глаза.
  function vampire() {
    return `<svg ${NS} class="hw-vampire" viewBox="0 0 200 220">
      <g stroke="${INK}" stroke-width="3" stroke-linejoin="round">
        <path d="M10 220L30 120l40 50h60l40-50 20 100z" fill="#05070a"/>
        <path d="M40 140l30 30h60l30-30-8 80H48z" fill="${RED}"/>
        <path d="M78 170h44l-4 50H82z" fill="${CREAM}"/>
        <ellipse cx="100" cy="122" rx="44" ry="54" fill="${CREAM}"/>
      </g>
      <path d="M100 176l-8 14 8 16 8-16z" fill="${RED_DEEP}"/>
      <path d="M54 118c-4-40 20-62 46-62s50 22 46 62c-6-14-14-24-22-28l-24 18-24-18c-8 4-16 14-22 28z" fill="#05070a"/>
      <path d="M72 108l16 6M128 108l-16 6" stroke="${INK}" stroke-width="5" stroke-linecap="round"/>
      <ellipse class="eye" cx="82" cy="122" rx="7" ry="6" fill="${RED}"/>
      <ellipse class="eye" cx="118" cy="122" rx="7" ry="6" fill="${RED}"/>
      <circle cx="82" cy="122" r="2" fill="${INK}"/><circle cx="118" cy="122" r="2" fill="${INK}"/>
      <path d="M96 128l4 12 4-12" fill="none" stroke="#9c8b68" stroke-width="2"/>
      <path d="M80 150q20 14 40 0" fill="${RED_DEEP}" stroke="${INK}" stroke-width="2.5"/>
      <path d="M86 152l3 10 3-8zM108 154l3 8 3-10z" fill="#fff"/>
      <path d="M90 162q1 6 -1 9q-3-3 1-9" fill="${RED}"/>
    </svg>`;
  }

  // ---------- Эмблемы для лобби и плашки «Отвечает…» ----------
  const GLYPHS = {
    pumpkin: `<path d="M11 6.2c-.2-1.6.3-3 1.6-4l1 .9c-1 .8-1.3 1.9-1.2 3.1z"/><path d="M12 6c-5 0-8.5 2.8-8.5 7s3.5 7.5 8.5 7.5 8.5-3.3 8.5-7.5S17 6 12 6zm-4.2 4.6 2.4 2.4H6.6zm8.4 0 1.2 2.4h-3.6zM7 15.5l1.6.9 1.2-.9 1.2.9 1-.9 1 .9 1.2-.9 1.2.9 1.6-.9c-.6 2.2-2.6 3.3-5 3.3s-4.4-1.1-5-3.3z"/>`,
    bat: `<path transform="translate(12 10) scale(1.45) translate(-12 -10)" d="${"M12 9c-.8 0-1.3.6-1.3.6L10 8l-.4 1.8C7.5 7.4 4 6.8 1 8.6c2 .5 3.2 1.8 3.6 3.4 1.2-1.1 2.8-1.1 3.6 0 .8-1.2 2.4-1.2 3.2.4.4-.4.9-.8 1.6-.8s1.2.4 1.6.8c.8-1.6 2.4-1.6 3.2-.4.8-1.1 2.4-1.1 3.6 0 .4-1.6 1.6-2.9 3.6-3.4-3-1.8-6.5-1.2-8.6 1.2L14 8l-.7 1.6S12.8 9 12 9z"}"/>`,
    skull: `<path d="M12 2.5a8 8 0 0 0-8 8c0 2.6 1.3 4.4 3 5.4v3.6h2.2v-2h1.7v2h2.2v-2h1.7v2H17v-3.6c1.7-1 3-2.8 3-5.4a8 8 0 0 0-8-8zM8.6 9a2 2 0 1 1 0 4 2 2 0 0 1 0-4zm6.8 0a2 2 0 1 1 0 4 2 2 0 0 1 0-4zM12 13.2l1.2 2.2h-2.4z"/>`,
    moon: `<path d="M15.5 2.5a9.5 9.5 0 1 0 6 16.6A8.2 8.2 0 0 1 15.5 2.5z"/>`,
  };
  // accs — необязательные номера подписных цветов для каждой эмблемы (иначе цвет родителя).
  window.noirEmblems = function (names, accs) {
    return `<div class="emblems">${(names || ["pumpkin", "bat", "skull", "moon"]).map((n, i) =>
      `<span class="emblem${accs ? " acc-" + accs[i % accs.length] : ""}"><svg ${NS} viewBox="0 0 24 24" fill-rule="evenodd" aria-hidden="true">${GLYPHS[n]}</svg></span>`).join("")}</div>`;
  };

  // Брызги и летучие мыши для плакатных панелей.
  window.noirBats = function () {
    return `<svg ${NS} class="noir-bats" viewBox="0 0 300 200" aria-hidden="true">
      <g fill="${RED}" stroke="${INK}" stroke-width="1">
        <path transform="translate(20 30) scale(1.6) rotate(-12)" d="${BAT_PATH}"/>
        <path transform="translate(190 10) scale(1.1) rotate(10)" d="${BAT_PATH}"/>
        <path transform="translate(150 140) scale(.8) rotate(-20)" d="${BAT_PATH}"/>
      </g>
      <g fill="${RED}"><circle cx="70" cy="150" r="9"/><circle cx="88" cy="166" r="4"/><circle cx="54" cy="172" r="3"/><circle cx="250" cy="96" r="6"/><circle cx="262" cy="110" r="2.5"/></g>
    </svg>`;
  };

  // Оригинальная иллюстрация для лобби: «Хозяин игры» в цилиндре с тыквенным
  // фонарём на фоне красной луны; полутон, ограниченная палитра.
  window.noirHostIllustration = function () {
    return `<svg ${NS} class="noir-illustration" viewBox="0 0 600 800" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <defs>
        <pattern id="noirDots" width="9" height="9" patternUnits="userSpaceOnUse"><circle cx="4.5" cy="4.5" r="2" fill="#000" opacity=".32"/></pattern>
        <radialGradient id="noirGlow"><stop offset="0" stop-color="#ffc58a"/><stop offset=".35" stop-color="${PUMPKIN}" stop-opacity=".9"/><stop offset="1" stop-color="${PUMPKIN}" stop-opacity="0"/></radialGradient>
      </defs>
      <rect width="600" height="800" fill="${NAVY}"/>
      <rect width="600" height="800" fill="url(#noirDots)"/>
      <g fill="#2b4566" opacity=".9">
        <circle cx="95" cy="610" r="78"/><circle cx="520" cy="660" r="70"/>
      </g>
      <g font-family="Yeseva One, Georgia, serif" font-size="96" fill="${RED_DEEP}" text-anchor="middle">
        <text x="95" y="642">С</text><text x="520" y="692">И</text>
      </g>
      <circle cx="370" cy="270" r="205" fill="${RED}"/>
      <circle cx="370" cy="270" r="205" fill="url(#noirDots)"/>
      <circle cx="185" cy="470" r="120" fill="url(#noirGlow)"/>
      <g fill="${INK}">
        <rect x="302" y="88" width="88" height="100"/>
        <ellipse cx="346" cy="190" rx="78" ry="13"/>
        <ellipse cx="346" cy="236" rx="42" ry="52"/>
        <path d="M262 300l20-34 26 22 38-10 38 10 26-22 20 34 22 500H222z"/>
        <path d="M288 312c-30 40-62 80-92 120l18 16c34-34 66-72 92-112z"/>
      </g>
      <rect x="302" y="168" width="88" height="10" fill="${RED}"/>
      <ellipse cx="331" cy="233" rx="7" ry="4" fill="${PUMPKIN}"/><ellipse cx="361" cy="233" rx="7" ry="4" fill="${PUMPKIN}"/>
      <path d="M402 290 L418 800" stroke="${CREAM}" stroke-width="3" opacity=".55"/>
      <g stroke="${INK}" stroke-width="4">
        <path d="M181 432c-2-10 2-18 9-22l4 5c-5 4-6 9-5 15z" fill="#3a5a2a"/>
        <ellipse cx="185" cy="472" rx="42" ry="36" fill="${PUMPKIN}"/>
      </g>
      <path d="M163 448c-4 14-4 34 0 48M207 448c4 14 4 34 0 48M185 437v70" stroke="#c2410c" stroke-width="3" fill="none"/>
      <g fill="${INK}"><path d="M165 462l10-10 6 12zM205 462l-10-10-6 12z"/><path d="M160 480q25 18 50 0l-6 12q-19 10-38 0z"/></g>
      <g fill="${RED}" stroke="${INK}" stroke-width="1.5">
        <path transform="translate(70 120) scale(2.2) rotate(-14)" d="${BAT_PATH}"/>
        <path transform="translate(470 470) scale(1.4) rotate(16)" d="${BAT_PATH}"/>
        <path transform="translate(120 280) scale(1) rotate(-6)" d="${BAT_PATH}"/>
      </g>
    </svg>`;
  };

  const root = document.createElement("div");
  root.className = "hw-decor";
  root.setAttribute("aria-hidden", "true");
  root.innerHTML =
    web("tl") + web("tr") + web("bl") +
    spider("s1", "left:22%", 90) + spider("s2", "right:18%", 150) +
    bat("b1") + bat("b2") + bat("b3") +
    zombie() + vampire();
  document.body.prepend(root);
})();
