// Игровой автомат для вопроса-казино: три барабана с эмблемами из набора
// ассетов темы. Один и тот же компонент рисует автомат на табло (крупно) и
// на телефоне игрока (с кнопкой «Крутить»). Результат каждой прокрутки
// присылает сервер — экран только проигрывает анимацию барабанов до него.
(function () {
  // Картинки на барабанах (номера совпадают с теми, что присылает сервер):
  // тыква, летучая мышь, жнец, ведьма — каждая в своём цвете, чтобы
  // три одинаковые читались издалека.
  const SYMBOLS = [
    { file: "e-pumpkin-1", name: "тыква" },
    { file: "e-bat-4", name: "летучая мышь" },
    { file: "e-reaper-0", name: "жнец" },
    { file: "e-witch-3", name: "ведьма" },
  ];
  // Когда останавливается каждый барабан (мс от начала прокрутки). Сервер
  // не даёт крутить чаще, чем раз в 2,5 с, — анимация успевает закончиться.
  const STOP_MS = [1250, 1700, 2150];
  const REELS = STOP_MS.length;

  const cell = (s) =>
    `<div class="reel-cell"><img src="assets/halloween/${SYMBOLS[s].file}.webp" alt="" draggable="false"></div>`;
  const rnd = () => Math.floor(Math.random() * SYMBOLS.length);
  const reduced = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

  // Барабан в покое: символ s по центру окна и случайные соседи сверху и снизу.
  function restStrip(strip, s) {
    strip.dataset.symbol = s;
    strip.innerHTML = cell(rnd()) + cell(s) + cell(rnd());
    strip.style.transform = "translateY(-33.333%)";
  }

  class CasinoMachine {
    // role: "display" — табло, "player" — телефон (кнопки только у игрока казино).
    constructor(el, role, opts = {}) {
      this.role = role;
      this.onSpin = opts.onSpin || (() => {});
      this.onDecide = opts.onDecide || (() => {});
      this.shown = -1;        // сколько прокруток уже показано
      this.spinningUntil = 0; // до какого момента крутятся барабаны
      this.timer = null;
      this.offerSounded = false;

      el.innerHTML = `<div class="casino casino-${role}">
        <div class="casino-head">
          <div class="banner"><div class="banner-title">Казино</div><div class="banner-sub">склеп удачи</div></div>
        </div>
        <div class="casino-who"></div>
        <div class="casino-cabinet">
          <div class="casino-reels">${Array.from({ length: REELS }, () =>
            `<div class="reel"><div class="reel-strip"></div></div>`).join("")}</div>
          <div class="casino-lamps" aria-hidden="true"></div>
        </div>
        <div class="casino-result" role="status" aria-live="polite"></div>
        <div class="casino-actions"></div>
      </div>`;
      this.root = el.firstElementChild;
      this.strips = [...this.root.querySelectorAll(".reel-strip")];
      this.strips.forEach((s, i) => restStrip(s, (i + 1) % SYMBOLS.length));
    }

    update(g) {
      this.g = g;
      const c = g.casino;
      if (!c) return;
      const player = (g.players || []).find((p) => p.id === c.playerId);
      const name = player ? escapeHtml(player.name) : "Игрок";
      const mine = this.role === "player" && g.yourPlayerId === c.playerId;
      this.root.classList.toggle("offer", g.state === "casino_offer");
      if (player) {
        this.root.className = this.root.className.replace(/\bacc-\d\b/g, "").trim();
        this.root.classList.add(`acc-${playerColor(player)}`);
      }

      this.root.querySelector(".casino-who").innerHTML = g.state === "casino_offer"
        ? `<div class="kicker">${mine ? "Тебе выпало казино" : "Казино предлагают"}</div>
           <div class="casino-name">${mine ? "Сыграешь?" : name}</div>`
        : `<div class="kicker">Крутит барабаны</div><div class="casino-name">${name}</div>`;

      // Новые прокрутки: при первом показе (перезагрузка страницы) — сразу
      // итог, дальше — анимация до последней присланной.
      const n = c.spins.length;
      if (this.shown < 0) {
        if (n) c.spins[n - 1].forEach((s, i) => restStrip(this.strips[i], s));
        this.shown = n;
      } else if (n > this.shown) {
        this.shown = n;
        this.spin(c.spins[n - 1], c.won, c.done);
      }
      if (g.state === "casino_offer" && !this.offerSounded) {
        this.offerSounded = true;
        this.sound("offer");
      }

      const left = c.maxSpins - n;
      this.root.querySelector(".casino-lamps").innerHTML = Array.from({ length: c.maxSpins }, (_, i) =>
        `<span class="lamp${i < left ? " lit" : ""}"></span>`).join("");
      this.render();
    }

    // Результат и кнопки зависят ещё и от того, докрутились ли барабаны.
    render() {
      const g = this.g, c = g.casino;
      const spinning = Date.now() < this.spinningUntil;
      const mine = this.role === "player" && g.yourPlayerId === c.playerId;
      const left = c.maxSpins - c.spins.length;
      const result = this.root.querySelector(".casino-result");
      const actions = this.root.querySelector(".casino-actions");

      this.root.classList.toggle("jackpot", c.won && !spinning);
      this.root.classList.toggle("lost", c.done && !c.won && !spinning);

      if (g.state === "casino_offer") {
        result.innerHTML = `<span class="casino-rule">Три одинаковых — <b>+${c.prize}</b>, иначе <b>−${c.loss}</b>. Три попытки.</span>`;
      } else if (spinning) {
        result.innerHTML = `<span class="casino-rule">Крутим…</span>`;
      } else if (c.won) {
        result.innerHTML = `<span class="stamp casino-stamp win">Джекпот! +${c.prize}</span>`;
      } else if (c.done) {
        result.innerHTML = `<span class="stamp casino-stamp lose">Не повезло −${c.loss}</span>`;
      } else if (c.spins.length) {
        result.innerHTML = `<span class="casino-rule">Мимо! Осталось попыток: <b>${left}</b></span>`;
      } else {
        result.innerHTML = `<span class="casino-rule">Три одинаковых — <b>+${c.prize}</b>. Попыток: <b>${left}</b></span>`;
      }

      if (!mine) {
        actions.innerHTML = this.role === "player" && g.state === "casino_offer"
          ? `<div class="casino-wait">Ждём, решится ли…</div>` : "";
        return;
      }
      if (g.state === "casino_offer") {
        actions.innerHTML = `<button class="casino-go">Крутить казино</button>
          <button class="ghost casino-no">Ответить на вопрос</button>`;
        actions.querySelector(".casino-go").onclick = () => this.onDecide(true);
        actions.querySelector(".casino-no").onclick = () => this.onDecide(false);
      } else if (!c.done || spinning) {
        actions.innerHTML = `<button class="casino-spin"${spinning ? " disabled" : ""}>Крутить!</button>`;
        actions.querySelector(".casino-spin").onclick = (ev) => {
          ev.currentTarget.disabled = true; // до ответа сервера
          this.onSpin();
        };
      } else {
        actions.innerHTML = `<div class="casino-wait">Ведущий закрывает казино…</div>`;
      }
    }

    // Звук: на табло — в полную силу, на телефоне — только у самого игрока
    // казино и тише (в комнате и так играет табло), плюс вибрация.
    sound(name, opts = {}, buzz) {
      const g = this.g;
      const mine = this.role === "player" && g && g.casino && g.yourPlayerId === g.casino.playerId;
      if (!window.noirSound || (this.role !== "display" && !mine)) return;
      noirSound.play(name, { ...opts, volume: this.role === "display" ? 1 : 0.55 });
      if (mine && buzz && navigator.vibrate) setTimeout(() => navigator.vibrate(buzz), opts.delayMs || 0);
    }

    // Прокрутка до результата result (номер картинки на каждом барабане);
    // won/done — исход этой прокрутки (для звука в конце).
    spin(result, won, done) {
      const last = reduced() ? 0 : STOP_MS[REELS - 1];
      this.sound("lever", {}, 30);
      if (!reduced()) {
        this.sound("ticks", { arg: last });
        STOP_MS.forEach((ms, i) => this.sound("stop", { delayMs: ms, arg: i }, 25));
      }
      if (won) this.sound("jackpot", { delayMs: last + 120 }, [80, 60, 80, 60, 200]);
      else if (done) this.sound("lose", { delayMs: last + 200 }, 300);
      if (reduced()) {
        result.forEach((s, i) => restStrip(this.strips[i], s));
        return;
      }
      this.spinningUntil = Date.now() + STOP_MS[REELS - 1] + 150;
      this.strips.forEach((strip, i) => {
        // Лента: текущий символ, много случайных, итоговый с соседями.
        const from = Number(strip.dataset.symbol) || 0;
        const middle = 10 + i * 4;
        let html = cell(rnd()) + cell(from);
        for (let k = 0; k < middle; k++) html += cell(rnd());
        html += cell(result[i]) + cell(rnd());
        strip.innerHTML = html;
        const len = middle + 4, pct = (k) => `translateY(${(-k / len * 100).toFixed(4)}%)`;
        strip.style.transform = pct(1);
        strip.parentElement.classList.add("spinning");
        strip.animate([{ transform: pct(1) }, { transform: pct(len - 2) }], {
          duration: STOP_MS[i], easing: "cubic-bezier(.12,.55,.22,1.06)", fill: "forwards",
        }).finished.then(() => {
          strip.getAnimations().forEach((a) => a.cancel());
          restStrip(strip, result[i]);
          strip.parentElement.classList.remove("spinning");
          strip.parentElement.classList.add("stopped");
          setTimeout(() => strip.parentElement.classList.remove("stopped"), 300);
        });
      });
      clearTimeout(this.timer);
      this.timer = setTimeout(() => this.render(), STOP_MS[REELS - 1] + 200);
      this.render();
    }
  }

  window.CasinoMachine = CasinoMachine;
  window.CASINO_SYMBOLS = SYMBOLS;
})();
