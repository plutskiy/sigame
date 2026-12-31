// «Крутка»: карточки как в приложении знакомств. Сервер раскладывает до трёх
// карточек (персонаж + номинал) и присылает только уже открытые. Игрок
// свайпает: вправо (♥) — забирает номинал карточки, влево (✕) — следующая,
// назад нельзя, последнюю забирает обязательно. Тот же компонент рисует
// карточку на табло (крупно, анимации по состоянию) и на телефоне (с кнопками
// и свайпом пальцем).
(function () {
  // Персонажи (номера совпадают с теми, что присылает сервер).
  const CHARACTERS = [
    { img: "queen", name: "Лилит", age: 666, km: 13, status: "в сети: в полночь",
      bio: "Королева вампиров. Ищу того, кто не боится укусов и любит долгие ночи.",
      tags: ["гробы", "веера", "закаты наоборот"] },
    { img: "sorcerer", name: "Дамиан", age: 33, km: 7, status: "в сети: у котла",
      bio: "Чернокнижник. Зелёный огонь, тёмные глаза, честные намерения. Почти.",
      tags: ["магия", "посохи", "кофе с полынью"] },
    { img: "witch", name: "Пэтти", age: 27, km: 3, status: "в сети: на тыкве",
      bio: "Ведьма-лоскутница. Сошью тебе сердце, если своё потеряешь.",
      tags: ["тыквы", "шитьё", "зелья"] },
  ];
  const reduced = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
  // Отпечаток поцелуя: верхняя и нижняя губа с бликом.
  const KISS_SVG = `<svg viewBox="0 0 100 64"><path d="M4 30 C18 6 38 6 50 20 C62 6 82 6 96 30 C78 36 22 36 4 30z" fill="#e0245e"/>
    <path d="M4 30 C22 64 78 64 96 30 C76 40 24 40 4 30z" fill="#c8102e"/>
    <path d="M20 46 C34 54 60 54 78 46" fill="none" stroke="#ff8fb1" stroke-width="3" stroke-linecap="round" opacity=".7"/>
    <path d="M24 22 C32 16 42 16 46 22" fill="none" stroke="#ff8fb1" stroke-width="3" stroke-linecap="round" opacity=".6"/></svg>`;
  const FLY_MS = 450;

  function cardHtml(card, i) {
    const ch = CHARACTERS[card.character] || CHARACTERS[0];
    return `<div class="pull-card" data-i="${i}">
      <img class="pull-photo" src="assets/pull/${ch.img}.webp" alt="${ch.name}" draggable="false">
      <span class="pull-points plate">+${card.points}</span>
      <span class="pull-stamp like">Беру</span><span class="pull-stamp nope">Нет</span>
      <div class="pull-info">
        <div class="pull-name">${ch.name}, <span>${ch.age}</span></div>
        <div class="pull-meta">● ${ch.status} · в ${ch.km} км от тебя</div>
        <div class="pull-bio">${ch.bio}</div>
        <div class="pull-tags">${ch.tags.map((t) => `<span>${t}</span>`).join("")}</div>
      </div>
    </div>`;
  }

  class PullDeck {
    // role: "display" — табло, "player" — телефон (кнопки — только у игрока крутки).
    constructor(el, role, opts = {}) {
      this.role = role;
      this.onSwipe = opts.onSwipe || (() => {});
      this.onDecide = opts.onDecide || (() => {});
      this.shownIndex = -1; // какая карточка сейчас нарисована
      this.taken = false;
      this.pending = false; // ждём ответа сервера на свайп
      this.readyAt = 0;     // до этого момента кнопки заблокированы (ждём стаю мышей на табло)
      this.readyTimer = null;
      el.innerHTML = `<div class="pull pull-${role}">
        <div class="pull-head">
          <div class="banner"><div class="banner-title">Крутка</div><div class="banner-sub">кто тебе по душе?</div></div>
        </div>
        <div class="pull-who"></div>
        <div class="pull-stack"><div class="pull-back b2"></div><div class="pull-back b1"></div><div class="pull-slot"></div></div>
        <div class="pull-dots"></div>
        <div class="pull-result" role="status" aria-live="polite"></div>
        <div class="pull-actions"></div>
      </div>`;
      this.root = el.firstElementChild;
      this.slot = this.root.querySelector(".pull-slot");
    }

    update(g, readyAt) {
      this.g = g;
      if (readyAt) this.readyAt = readyAt;
      const p = g.pull;
      if (!p) return;
      const player = (g.players || []).find((x) => x.id === p.playerId);
      const name = player ? escapeHtml(player.name) : "Игрок";
      const mine = this.role === "player" && g.yourPlayerId === p.playerId;
      const offer = g.state === "pull_offer";
      this.root.classList.toggle("offer", offer);
      if (player) {
        this.root.className = this.root.className.replace(/\bacc-\d\b/g, "").trim();
        this.root.classList.add(`acc-${playerColor(player)}`);
      }
      this.root.querySelector(".pull-who").innerHTML = offer
        ? `<div class="kicker">${mine ? "Тебе выпала крутка" : "Крутку предлагают"}</div><div class="pull-person">${mine ? "Полистаешь?" : name}</div>`
        : `<div class="kicker">Листает карточки</div><div class="pull-person">${name}</div>`;

      // Стопка: сколько карточек ещё впереди.
      const left = offer ? p.total : p.total - p.index - 1;
      this.root.querySelector(".b1").hidden = left < 1;
      this.root.querySelector(".b2").hidden = left < 2;
      this.root.querySelector(".pull-dots").innerHTML = Array.from({ length: p.total }, (_, i) =>
        `<span class="${!offer && i < p.index ? "past" : !offer && i === p.index ? "now" : ""}"></span>`).join("");

      if (offer) {
        this.slot.innerHTML = `<div class="pull-card pull-cover"><div class="pull-cover-mark">?</div></div>`;
      } else if (p.index !== this.shownIndex) {
        // Предыдущая карточка улетает влево, следующая встаёт из стопки.
        const old = this.slot.querySelector(".pull-card:not(.pull-cover)");
        const first = this.shownIndex < 0;
        this.shownIndex = p.index;
        if (old && !reduced()) {
          old.classList.add("fly-left");
          this.sound("swipe");
          setTimeout(() => old.remove(), FLY_MS);
        } else if (old) old.remove();
        this.slot.querySelectorAll(".pull-cover").forEach((c) => c.remove());
        this.slot.insertAdjacentHTML("beforeend", cardHtml(p.cards[p.index], p.index));
        const card = this.slot.lastElementChild;
        if (!first || this.root.dataset.seen) card.classList.add("enter");
        if (mine) this.bindDrag(card);
      }
      this.root.dataset.seen = "1";

      if (p.taken && !this.taken) {
        this.taken = true;
        this.match(p.cards[p.index]);
      }
      this.pending = false;
      this.renderControls(offer, mine, p);
    }

    renderControls(offer, mine, p) {
      const result = this.root.querySelector(".pull-result");
      const actions = this.root.querySelector(".pull-actions");
      const last = p.index >= p.total - 1;
      const card = !offer && p.cards[p.index];
      const html = offer
        ? `<span class="pull-rule">До ${p.total} карточек: ♥ — забрать номинал, ✕ — следующая. Номиналы от <b>${p.min}</b> до <b>${p.max}</b>.</span>`
        : p.taken ? `<span class="stamp pull-match-stamp">Это мэтч! +${card.points}</span>`
        : last ? `<span class="pull-rule">Последняя карточка — её придётся забрать</span>`
        : `<span class="pull-rule">Забрать <b>+${card.points}</b> или рискнуть дальше?</span>`;
      if (result.dataset.html !== html) { result.dataset.html = html; result.innerHTML = html; }

      if (!mine) {
        actions.innerHTML = this.role === "player" && offer ? `<div class="pull-wait">Ждём, решится ли…</div>` : "";
        return;
      }
      // Пока на табло ещё летит стая мышей, кнопки блокируем — иначе игрок
      // решает или свайпает раньше, чем вопрос появился на экране.
      clearTimeout(this.readyTimer);
      const notReady = Date.now() < this.readyAt;
      if (notReady) this.readyTimer = setTimeout(() => this.renderControls(offer, mine, this.g.pull), this.readyAt - Date.now());
      if (offer) {
        actions.innerHTML = `<button class="pull-go"${notReady ? " disabled" : ""}>Листать карточки</button>
          <button class="ghost pull-no"${notReady ? " disabled" : ""}>Ответить на вопрос</button>`;
        actions.querySelector(".pull-go").onclick = () => this.onDecide(true);
        actions.querySelector(".pull-no").onclick = () => this.onDecide(false);
      } else if (!p.taken) {
        actions.innerHTML = `<button class="pull-btn nope" aria-label="Следующая карточка"${last || notReady ? " disabled" : ""}>✕</button>
          <button class="pull-btn like" aria-label="Забрать номинал"${notReady ? " disabled" : ""}>♥</button>`;
        actions.querySelector(".nope").onclick = () => this.swipe(false);
        actions.querySelector(".like").onclick = () => this.swipe(true);
      } else {
        actions.innerHTML = `<div class="pull-wait">Ведущий закрывает крутку…</div>`;
      }
    }

    // Решение игрока уходит на сервер; анимацию запускает пришедшее состояние.
    swipe(take) {
      const p = this.g.pull;
      if (this.pending || p.taken || Date.now() < this.readyAt || (!take && p.index >= p.total - 1)) return;
      this.pending = true;
      this.root.querySelectorAll(".pull-btn").forEach((b) => (b.disabled = true));
      this.onSwipe(take);
      // Сервер мог отбросить свайп (слишком быстро) — через секунду кнопки снова живые.
      setTimeout(() => { if (this.pending) { this.pending = false; this.renderControls(false, true, this.g.pull); } }, 1000);
    }

    // Свайп пальцем: карточка едет за пальцем и наклоняется, штамп
    // «Беру»/«Нет» проявляется; отпустил дальше порога — решение.
    bindDrag(card) {
      let x0 = null, dx = 0;
      const set = (x) => {
        card.style.transform = `translateX(${x}px) rotate(${x / 18}deg)`;
        card.style.setProperty("--like", Math.max(0, Math.min(1, x / 90)));
        card.style.setProperty("--nope", Math.max(0, Math.min(1, -x / 90)));
      };
      card.addEventListener("pointerdown", (e) => {
        if (this.g.pull.taken || this.pending || Date.now() < this.readyAt) return;
        x0 = e.clientX; dx = 0;
        card.setPointerCapture(e.pointerId);
        card.classList.add("dragging");
      });
      card.addEventListener("pointermove", (e) => { if (x0 !== null) { dx = e.clientX - x0; set(dx); } });
      const end = () => {
        if (x0 === null) return;
        x0 = null;
        card.classList.remove("dragging");
        const last = this.g.pull.index >= this.g.pull.total - 1;
        if (dx > 90) this.swipe(true);
        else if (dx < -90 && !last) this.swipe(false);
        set(0);
      };
      card.addEventListener("pointerup", end);
      card.addEventListener("pointercancel", end);
    }

    // Мэтч — 5 секунд романтики: экран розовеет и бьётся, как сердце, на весь
    // экран «Это мэтч!», из карточки вылетает залп сердечек, потом сердечки
    // всплывают снизу и сыплются сверху, по экрану ставятся поцелуи (с «чмок»).
    // Анимируются только transform/opacity.
    match(card) {
      const el = this.slot.querySelector(".pull-card:not(.pull-cover):last-child");
      if (el) el.classList.add("matched");
      this.sound("match");
      if (reduced() || !el) return;
      const big = this.role === "display";
      const W = innerWidth, H = innerHeight, M = Math.min(W, H);
      const r = el.getBoundingClientRect();
      const rnd = (a, b) => a + Math.random() * (b - a);
      const COLORS = ["#ff4f7b", "#ff8fb1", "#c8302a", "#ffd0dc", "#e0245e"];

      const fx = document.createElement("div");
      fx.className = "pull-hearts";
      fx.setAttribute("aria-hidden", "true");
      fx.innerHTML = `<div class="match-pink"></div><div class="match-bigheart">♥</div>
        <div class="match-title">Это мэтч!</div>`;
      const heart = (size, color) => {
        const h = document.createElement("i");
        h.textContent = "♥";
        h.style.fontSize = size + "px";
        h.style.color = color;
        fx.append(h);
        return h;
      };

      // 1. Залп из карточки.
      const x0 = r.left + r.width / 2, y0 = r.top + r.height * 0.55;
      for (let i = 0; i < (big ? 50 : 24); i++) {
        const h = heart(rnd(18, big ? 64 : 38), COLORS[i % COLORS.length]);
        const vx = rnd(-0.8, 0.8) * W * 0.6, vy = -rnd(0.3, 0.9) * H;
        h.animate([
          { transform: `translate(${x0}px, ${y0}px) scale(.2)`, opacity: 1 },
          { transform: `translate(${x0 + vx * 0.6}px, ${y0 + vy * 0.8}px) scale(1) rotate(${rnd(-30, 30)}deg)`, opacity: 1, offset: 0.55 },
          { transform: `translate(${x0 + vx}px, ${y0 + vy}px) scale(.8) rotate(${rnd(-60, 60)}deg)`, opacity: 0 },
        ], { duration: rnd(1500, 2400), delay: rnd(0, 300), easing: "cubic-bezier(.2,.7,.3,1)", fill: "both" });
      }
      // 2. Четыре секунды сердечки всплывают снизу (покачиваясь) и падают сверху.
      for (let i = 0; i < (big ? 70 : 32); i++) {
        const up = i % 3 !== 0;
        const size = rnd(16, big ? 54 : 32), x = rnd(0, W), sway = rnd(20, 70) * (Math.random() < 0.5 ? -1 : 1);
        const h = heart(size, COLORS[(i * 7) % COLORS.length]);
        const from = up ? H + size : -size, to = up ? rnd(-0.1, 0.4) * H : H + size;
        const frames = [];
        for (let k = 0; k <= 6; k++) {
          const t = k / 6;
          frames.push({
            transform: `translate(${(x + Math.sin(t * Math.PI * 2) * sway).toFixed(0)}px, ${(from + (to - from) * t).toFixed(0)}px) rotate(${(Math.sin(t * 6) * 18).toFixed(0)}deg) scale(${up ? 0.6 + t * 0.6 : 1})`,
            opacity: up ? (t < 0.75 ? 1 : 1 - (t - 0.75) * 4) : 1,
          });
        }
        h.animate(frames, { duration: rnd(2000, 3200), delay: rnd(250, 2300), easing: "linear", fill: "both" });
      }
      // 3. Поцелуи: отпечатки губ ставятся по экрану в разное время.
      const kisses = big ? 14 : 7;
      for (let i = 0; i < kisses; i++) {
        const k = document.createElement("i");
        k.className = "match-kiss";
        const size = rnd(0.1, 0.18) * M * (big ? 1 : 1.5);
        k.style.width = size + "px";
        k.innerHTML = KISS_SVG;
        fx.append(k);
        const x = rnd(0.04, 0.96) * W - size / 2, y = rnd(0.06, 0.9) * H - size / 3, rot = rnd(-35, 35);
        const delay = 400 + (i / kisses) * 3200 + rnd(-150, 150);
        k.animate([
          { transform: `translate(${x}px, ${y}px) rotate(${rot}deg) scale(2.2)`, opacity: 0 },
          { transform: `translate(${x}px, ${y}px) rotate(${rot}deg) scale(.9)`, opacity: 1, offset: 0.12 },
          { transform: `translate(${x}px, ${y}px) rotate(${rot}deg) scale(1)`, opacity: 1, offset: 0.7 },
          { transform: `translate(${x}px, ${y}px) rotate(${rot}deg) scale(1.05)`, opacity: 0 },
        ], { duration: 1600, delay, easing: "ease-out", fill: "both" });
        if (i % 2 === 0) this.sound("kiss", delay + 120);
      }
      document.body.append(fx);
      setTimeout(() => fx.remove(), 5400);
    }

    // Звук — на табло и, тише, у самого игрока (как в казино).
    sound(name, delayMs = 0) {
      const g = this.g, mine = this.role === "player" && g && g.pull && g.yourPlayerId === g.pull.playerId;
      if (!window.noirSound || (this.role !== "display" && !mine)) return;
      noirSound.play(name, { volume: this.role === "display" ? 1 : 0.55, delayMs });
      if (mine && navigator.vibrate) navigator.vibrate(name === "match" ? [60, 40, 120] : 20);
    }
  }

  window.PullDeck = PullDeck;
  window.PULL_CHARACTERS = CHARACTERS;
})();
