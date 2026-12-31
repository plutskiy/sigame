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

  // Текстура лучей рисуется один раз: веер золотых полос, гаснущих к краю.
  // Вращать готовую картинку дешевле, чем CSS-градиент с маской.
  let raysUrl = null;
  function raysTexture() {
    if (raysUrl) return raysUrl;
    const S = 512, c = document.createElement("canvas");
    c.width = c.height = S;
    const g = c.getContext("2d");
    g.translate(S / 2, S / 2);
    g.fillStyle = "rgba(255, 214, 102, .38)";
    for (let a = 0; a < 360; a += 20) {
      g.beginPath();
      g.moveTo(0, 0);
      g.arc(0, 0, S, (a * Math.PI) / 180, ((a + 7) * Math.PI) / 180);
      g.fill();
    }
    g.globalCompositeOperation = "destination-in";
    const fade = g.createRadialGradient(0, 0, 0, 0, 0, S / 2);
    fade.addColorStop(0, "#000"); fade.addColorStop(0.4, "rgba(0,0,0,.6)"); fade.addColorStop(1, "transparent");
    g.fillStyle = fade;
    g.fillRect(-S / 2, -S / 2, S, S);
    raysUrl = c.toDataURL();
    return raysUrl;
  }

  // Счётчик выигрыша: число бежит от 0 до to за ms.
  function countUp(el, to, ms) {
    const start = performance.now();
    const step = (now) => {
      const k = Math.min(1, (now - start) / ms);
      el.textContent = "+" + Math.round(to * (1 - Math.pow(1 - k, 3)));
      if (k < 1 && el.isConnected) requestAnimationFrame(step);
    };
    requestAnimationFrame(step);
  }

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
      this.readyAt = 0;       // до этого момента кнопки заблокированы (ждём стаю мышей на табло)
      this.timer = null;
      this.readyTimer = null;
      this.offerSounded = false;
      this.celebrated = false; // фейерверк джекпота уже был
      this.resultKey = "";     // что сейчас в строке результата (чтобы не перезапускать штамп)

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

    update(g, readyAt) {
      this.g = g;
      if (readyAt) this.readyAt = readyAt;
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
        this.celebrated = c.won; // открыли страницу уже после джекпота — без фейерверка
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
      if (c.won && !spinning && !this.celebrated) {
        this.celebrated = true;
        this.celebrate(c);
      }

      let html;
      if (g.state === "casino_offer") {
        html = `<span class="casino-rule">Три одинаковых — <b>+${c.prize}</b>, иначе <b>−${c.loss}</b>. Три попытки.</span>`;
      } else if (spinning) {
        html = `<span class="casino-rule">Крутим…</span>`;
      } else if (c.won) {
        html = `<span class="stamp casino-stamp win">Джекпот! <span class="casino-prize" data-to="${c.prize}">+${c.prize}</span></span>`;
      } else if (c.done) {
        html = `<span class="stamp casino-stamp lose">Не повезло −${c.loss}</span>`;
      } else if (c.spins.length) {
        html = `<span class="casino-rule">Мимо! Осталось попыток: <b>${left}</b></span>`;
      } else {
        html = `<span class="casino-rule">Три одинаковых — <b>+${c.prize}</b>. Попыток: <b>${left}</b></span>`;
      }
      // Состояние игры приходит часто (эмоции, переподключения) — перерисовываем
      // строку только когда она изменилась, иначе штамп выскакивал бы заново.
      if (html !== this.resultKey) {
        this.resultKey = html;
        result.innerHTML = html;
        const prize = result.querySelector(".casino-prize");
        if (prize && !reduced()) countUp(prize, c.prize, 1100);
      }

      if (!mine) {
        actions.innerHTML = this.role === "player" && g.state === "casino_offer"
          ? `<div class="casino-wait">Ждём, решится ли…</div>` : "";
        return;
      }
      // Пока на табло ещё летит стая мышей, кнопки блокируем — иначе игрок
      // крутит автомат или отвечает раньше, чем вопрос появился на экране.
      clearTimeout(this.readyTimer);
      const notReady = Date.now() < this.readyAt;
      if (notReady) this.readyTimer = setTimeout(() => this.render(), this.readyAt - Date.now());
      if (g.state === "casino_offer") {
        actions.innerHTML = `<button class="casino-go"${notReady ? " disabled" : ""}>Крутить казино</button>
          <button class="ghost casino-no"${notReady ? " disabled" : ""}>Ответить на вопрос</button>`;
        actions.querySelector(".casino-go").onclick = () => this.onDecide(true);
        actions.querySelector(".casino-no").onclick = () => this.onDecide(false);
      } else if (!c.done || spinning) {
        actions.innerHTML = `<button class="casino-spin"${spinning || notReady ? " disabled" : ""}>Крутить!</button>`;
        actions.querySelector(".casino-spin").onclick = (ev) => {
          ev.currentTarget.disabled = true; // до ответа сервера
          this.onSpin();
        };
      } else {
        actions.innerHTML = `<div class="casino-wait">Ведущий закрывает казино…</div>`;
      }
    }

    // Фейерверк джекпота: вспышка, лучи за автоматом и фонтан монет и
    // эмблем выигравшего символа на весь экран. Только transform/opacity —
    // анимации идут на композиторе и не тормозят.
    celebrate(c) {
      if (reduced()) return;
      const symbol = c.spins.length ? c.spins[c.spins.length - 1][0] : 0;
      const cab = this.root.querySelector(".casino-cabinet").getBoundingClientRect();
      const cx = cab.left + cab.width / 2, cy = cab.top + cab.height / 2;
      const W = innerWidth, H = innerHeight, big = this.role === "display";

      const fx = document.createElement("div");
      fx.className = "jackpot-fx";
      fx.setAttribute("aria-hidden", "true");
      fx.innerHTML = `<div class="fx-flash"></div>`;
      // Лучи — на весь экран, но позади интерфейса (поверх они засветили бы
      // барабаны): отдельный слой между фоновым декором и содержимым страницы.
      const layer = document.createElement("div");
      layer.className = "fx-rays-layer";
      layer.setAttribute("aria-hidden", "true");
      const rays = document.createElement("div");
      rays.className = "fx-rays";
      rays.style.backgroundImage = `url(${raysTexture()})`;
      rays.style.left = cx + "px";
      rays.style.top = cy + "px";
      layer.append(rays);
      document.body.append(layer);
      setTimeout(() => layer.remove(), 4300);
      const rnd = (a, b) => a + Math.random() * (b - a);
      const n = big ? 64 : 34;
      for (let i = 0; i < n; i++) {
        const el = document.createElement("i");
        const emblem = i % 4 === 0;
        const size = emblem ? rnd(0.05, 0.09) * Math.min(W, H) * (big ? 1.4 : 1.8) : rnd(0.025, 0.045) * Math.min(W, H) * (big ? 1 : 1.6);
        el.className = emblem ? "fx-emblem" : "fx-coin";
        el.style.width = el.style.height = size + "px";
        if (emblem) el.innerHTML = `<img src="assets/halloween/${SYMBOLS[symbol].file}.webp" alt="">`;
        fx.append(el);
        // Две трети — фонтан из автомата: по параболе вверх и в стороны, потом
        // вниз за экран. Остальные — дождь сверху по всей ширине, с покачиванием.
        const fountain = i % 3 !== 2;
        const spin = rnd(-720, 720), frames = [];
        let dur, delay;
        if (fountain) {
          const vx = rnd(-0.45, 0.45) * W, vy = -rnd(0.75, 1.3) * H, grav = 1.25 * H;
          dur = (-vy + Math.sqrt(vy * vy + 2 * grav * (H - cy + size))) / grav; // до низа экрана
          delay = rnd(0, 500);
          for (let k = 0; k <= 12; k++) {
            const t = (k / 12) * dur;
            const x = cx + vx * t - size / 2, y = cy + vy * t + grav * t * t / 2 - size / 2;
            frames.push({ transform: `translate(${x.toFixed(0)}px, ${y.toFixed(0)}px) rotate(${(spin * k / 12).toFixed(0)}deg) scale(${k ? 1 : 0.3})` });
          }
        } else {
          const x0 = rnd(0, W), sway = rnd(20, 60) * (Math.random() < 0.5 ? -1 : 1);
          dur = rnd(1.8, 2.8);
          delay = rnd(350, 1500);
          for (let k = 0; k <= 8; k++) {
            const x = x0 + Math.sin(k / 8 * Math.PI * 2) * sway - size / 2, y = -size + (H + 2 * size) * (k / 8) - size / 2;
            frames.push({ transform: `translate(${x.toFixed(0)}px, ${y.toFixed(0)}px) rotate(${(spin * k / 8).toFixed(0)}deg)` });
          }
        }
        el.animate(frames, { duration: dur * 1000, delay, easing: "linear", fill: "both" });
      }
      document.body.append(fx);
      setTimeout(() => fx.remove(), 4800);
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
