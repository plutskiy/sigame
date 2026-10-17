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

    update(g) {
      this.g = g;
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
      if (offer) {
        actions.innerHTML = `<button class="pull-go">Листать карточки</button>
          <button class="ghost pull-no">Ответить на вопрос</button>`;
        actions.querySelector(".pull-go").onclick = () => this.onDecide(true);
        actions.querySelector(".pull-no").onclick = () => this.onDecide(false);
      } else if (!p.taken) {
        actions.innerHTML = `<button class="pull-btn nope" aria-label="Следующая карточка"${last ? " disabled" : ""}>✕</button>
          <button class="pull-btn like" aria-label="Забрать номинал">♥</button>`;
        actions.querySelector(".nope").onclick = () => this.swipe(false);
        actions.querySelector(".like").onclick = () => this.swipe(true);
      } else {
        actions.innerHTML = `<div class="pull-wait">Ведущий закрывает крутку…</div>`;
      }
    }

    // Решение игрока уходит на сервер; анимацию запускает пришедшее состояние.
    swipe(take) {
      const p = this.g.pull;
      if (this.pending || p.taken || (!take && p.index >= p.total - 1)) return;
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
        if (this.g.pull.taken || this.pending) return;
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

    // Мэтч: карточка светится, штамп «Беру», сердечки фонтаном.
    match(card) {
      const el = this.slot.querySelector(".pull-card:not(.pull-cover):last-child");
      if (el) el.classList.add("matched");
      this.sound("match");
      if (reduced() || !el) return;
      const r = el.getBoundingClientRect();
      const fx = document.createElement("div");
      fx.className = "pull-hearts";
      fx.setAttribute("aria-hidden", "true");
      const n = this.role === "display" ? 36 : 18;
      const rnd = (a, b) => a + Math.random() * (b - a);
      for (let i = 0; i < n; i++) {
        const h = document.createElement("i");
        h.textContent = "♥";
        const size = rnd(18, this.role === "display" ? 56 : 34);
        h.style.fontSize = size + "px";
        h.style.color = ["#ff4f7b", "#c8302a", "#ff7518", "#f3e6cf"][i % 4];
        fx.append(h);
        const x0 = r.left + r.width / 2, y0 = r.top + r.height * 0.55;
        const vx = rnd(-0.7, 0.7) * r.width * 1.6, vy = -rnd(0.6, 1.2) * innerHeight * 0.7;
        h.animate([
          { transform: `translate(${x0}px, ${y0}px) scale(.2)`, opacity: 1 },
          { transform: `translate(${x0 + vx * 0.6}px, ${y0 + vy * 0.8}px) scale(1) rotate(${rnd(-30, 30)}deg)`, opacity: 1, offset: 0.55 },
          { transform: `translate(${x0 + vx}px, ${y0 + vy}px) scale(.8) rotate(${rnd(-60, 60)}deg)`, opacity: 0 },
        ], { duration: rnd(1300, 2200), delay: rnd(0, 300), easing: "cubic-bezier(.2,.7,.3,1)", fill: "both" });
      }
      document.body.append(fx);
      setTimeout(() => fx.remove(), 2700);
    }

    // Звук — на табло и, тише, у самого игрока (как в казино).
    sound(name) {
      const g = this.g, mine = this.role === "player" && g && g.pull && g.yourPlayerId === g.pull.playerId;
      if (!window.noirSound || (this.role !== "display" && !mine)) return;
      noirSound.play(name, { volume: this.role === "display" ? 1 : 0.55 });
      if (mine && navigator.vibrate) navigator.vibrate(name === "match" ? [60, 40, 120] : 20);
    }
  }

  window.PullDeck = PullDeck;
  window.PULL_CHARACTERS = CHARACTERS;
})();
