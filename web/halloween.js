// Хэллоуин-декорации по краям экрана: паутина, пауки, летучие мыши, зомби и вампир.
// Подключается на всех трёх страницах; не перехватывает клики (pointer-events: none).
(function () {
  const NS = 'xmlns="http://www.w3.org/2000/svg"';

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
      <path d="${d}" fill="none" stroke="#e8dcc4" stroke-width="1.2" stroke-linecap="round"/></svg>`;
  }

  // Паук на нитке длиной len.
  function spider(cls, style, len) {
    const y = len;
    return `<svg ${NS} class="hw-spider ${cls}" style="${style}" viewBox="0 0 40 ${len + 36}">
      <line x1="20" y1="0" x2="20" y2="${y}" stroke="#e8dcc4" stroke-width="0.8" opacity="0.7"/>
      <g stroke="#000" stroke-width="2.2" fill="none" stroke-linecap="round">
        <path d="M17 ${y + 12}Q8 ${y + 4} 3 ${y + 10}M17 ${y + 15}Q7 ${y + 12} 2 ${y + 19}M17 ${y + 18}Q8 ${y + 20} 4 ${y + 28}M18 ${y + 20}Q12 ${y + 26} 10 ${y + 34}"/>
        <path d="M23 ${y + 12}Q32 ${y + 4} 37 ${y + 10}M23 ${y + 15}Q33 ${y + 12} 38 ${y + 19}M23 ${y + 18}Q32 ${y + 20} 36 ${y + 28}M22 ${y + 20}Q28 ${y + 26} 30 ${y + 34}"/>
      </g>
      <ellipse cx="20" cy="${y + 20}" rx="7" ry="9" fill="#111"/>
      <circle cx="20" cy="${y + 9}" r="5" fill="#111"/>
      <circle cx="18" cy="${y + 8}" r="1.3" fill="#ff3b1f"/><circle cx="22" cy="${y + 8}" r="1.3" fill="#ff3b1f"/>
      <path d="M17 ${y + 18}h6M18 ${y + 22}h4" stroke="#ff7518" stroke-width="1.2"/>
    </svg>`;
  }

  function bat(cls) {
    return `<svg ${NS} class="hw-bat ${cls}" viewBox="0 0 64 24">
      <path fill="#050302" d="M32 6c-2 0-3 2-3 2l-1-3-1 4C22 3 12 1 2 6c5 1 8 4 9 8 3-3 7-3 9 0 2-3 6-3 8 1 1-1 2-2 4-2s3 1 4 2c2-4 6-4 8-1 2-3 6-3 9 0 1-4 4-7 9-8C52 1 42 3 37 9l-1-4-1 3s-1-2-3-2z"/>
      <circle cx="30.5" cy="9" r="0.9" fill="#ff7518"/><circle cx="33.5" cy="9" r="0.9" fill="#ff7518"/>
    </svg>`;
  }

  // Зомби выглядывает из левого нижнего угла и тянет руку.
  function zombie() {
    return `<svg ${NS} class="hw-zombie" viewBox="0 0 200 220">
      <path d="M150 220V120l-6-18 4-14-8-6 2-16-6-4 1-14 7 10 2-12 6 12 4-12 5 12 5-8-1 14 5 6-6 16 4 20-4 34v100z" fill="#7a9a3a" stroke="#2d3a12" stroke-width="2"/>
      <path d="M142 170h32l2 50h-36z" fill="#5b3a1e"/>
      <path d="M142 170l6 10 6-8 6 10 6-9 8 7" fill="none" stroke="#2b1a0b" stroke-width="2"/>
      <path d="M20 220c-4-50 8-104 52-112 50-8 78 24 78 70v42z" fill="#8bb04a" stroke="#2d3a12" stroke-width="3"/>
      <path d="M32 132c4-18 18-26 26-22-2-10 10-14 16-8 4-8 18-8 22 2 8-4 18 2 18 10" fill="none" stroke="#2a2a1a" stroke-width="8" stroke-linecap="round"/>
      <path d="M48 144l40-8M56 136l2 10M66 134l2 10M76 132l2 10" stroke="#2d3a12" stroke-width="2.5" stroke-linecap="round"/>
      <circle cx="62" cy="168" r="16" fill="#f3f0d8" stroke="#2d3a12" stroke-width="2"/>
      <circle cx="66" cy="170" r="5" fill="#120904"/>
      <ellipse cx="110" cy="166" rx="9" ry="7" fill="#f3f0d8" stroke="#2d3a12" stroke-width="2"/>
      <circle cx="109" cy="168" r="3" fill="#120904"/>
      <path d="M100 156l20 4" stroke="#2d3a12" stroke-width="3" stroke-linecap="round"/>
      <path d="M52 198q34 10 66-2l-4 14q-30 8-58-2z" fill="#3a1a12"/>
      <path d="M60 200l4 8 5-7 5 8 6-7 5 7 6-8 6 6 6-8" fill="#f3f0d8"/>
    </svg>`;
  }

  // Вампир в правом нижнем углу: плащ с высоким воротником, клыки, мигающие красные глаза.
  function vampire() {
    return `<svg ${NS} class="hw-vampire" viewBox="0 0 200 220">
      <path d="M10 220L30 120l40 50h60l40-50 20 100z" fill="#0d0507"/>
      <path d="M40 140l30 30h60l30-30-8 80H48z" fill="#8a0f14"/>
      <path d="M78 170h44l-4 50H82z" fill="#f6e7d2"/>
      <path d="M100 176l-8 14 8 16 8-16z" fill="#8a0f14"/>
      <ellipse cx="100" cy="122" rx="44" ry="54" fill="#e8e1ea" stroke="#1a0d12" stroke-width="2"/>
      <path d="M54 118c-4-40 20-62 46-62s50 22 46 62c-6-14-14-24-22-28l-24 18-24-18c-8 4-16 14-22 28z" fill="#0d0507"/>
      <path d="M72 108l16 6M128 108l-16 6" stroke="#0d0507" stroke-width="4" stroke-linecap="round"/>
      <ellipse class="eye" cx="82" cy="122" rx="7" ry="6" fill="#ff1f1f"/>
      <ellipse class="eye" cx="118" cy="122" rx="7" ry="6" fill="#ff1f1f"/>
      <circle cx="82" cy="122" r="2" fill="#2a0000"/><circle cx="118" cy="122" r="2" fill="#2a0000"/>
      <path d="M96 128l4 12 4-12" fill="none" stroke="#b8aec0" stroke-width="2"/>
      <path d="M80 150q20 14 40 0" fill="#3a0a10" stroke="#1a0d12" stroke-width="2"/>
      <path d="M86 152l3 10 3-8zM108 154l3 8 3-10z" fill="#fff"/>
      <path d="M90 162q1 6 -1 9q-3-3 1-9" fill="#c0101a"/>
    </svg>`;
  }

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
