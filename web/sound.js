// Звуки казино, синтезированные в браузере (Web Audio) — без аудиофайлов.
// Браузер разрешает звук только после действия пользователя на странице,
// поэтому на табло есть кнопка «Включить звук» (noirSound.unlockButton).
(function () {
  let ctx = null, out = null;

  function audio() {
    if (ctx) return ctx;
    const AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return null;
    ctx = new AC();
    // Компрессор, чтобы наложение звуков (тиканье + остановка барабана) не хрипело.
    const comp = ctx.createDynamicsCompressor();
    comp.threshold.value = -14; comp.ratio.value = 4;
    out = ctx.createGain();
    out.gain.value = 0.7;
    out.connect(comp).connect(ctx.destination);
    return ctx;
  }
  const ready = () => ctx && ctx.state === "running";

  // Любое касание или нажатие клавиши разрешает звук.
  const unlock = () => { const a = audio(); if (a && a.state !== "running") a.resume(); };
  ["pointerdown", "keydown", "touchstart"].forEach((e) => addEventListener(e, unlock, { passive: true }));

  // ---------- Кирпичики ----------

  // Тон с огибающей: тип волны, частота (или [от, до] — глиссандо), начало,
  // длительность, громкость.
  function tone(type, freq, t, dur, vol, dest) {
    const o = ctx.createOscillator(), g = ctx.createGain();
    o.type = type;
    const [f0, f1] = Array.isArray(freq) ? freq : [freq, freq];
    o.frequency.setValueAtTime(f0, t);
    if (f1 !== f0) o.frequency.exponentialRampToValueAtTime(f1, t + dur);
    g.gain.setValueAtTime(0.0001, t);
    g.gain.exponentialRampToValueAtTime(vol, t + Math.min(0.012, dur / 4));
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    o.connect(g).connect(dest || out);
    o.start(t); o.stop(t + dur + 0.02);
    return o;
  }

  let noiseBuf = null;
  // Короткий шум через фильтр — щелчки, удары, звон монет.
  function noise(t, dur, vol, filterType, freq) {
    if (!noiseBuf) {
      noiseBuf = ctx.createBuffer(1, ctx.sampleRate * 0.5, ctx.sampleRate);
      const d = noiseBuf.getChannelData(0);
      for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
    }
    const s = ctx.createBufferSource(), f = ctx.createBiquadFilter(), g = ctx.createGain();
    s.buffer = noiseBuf;
    f.type = filterType; f.frequency.value = freq;
    g.gain.setValueAtTime(vol, t);
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    s.connect(f).connect(g).connect(out);
    s.start(t); s.stop(t + dur + 0.02);
  }

  const note = (n) => 440 * Math.pow(2, (n - 69) / 12); // MIDI-номер -> Гц

  // ---------- Звуки ----------

  const SOUNDS = {
    // Предложение сыграть: зловещий «терменвокс» и колокольчик.
    offer(t, v) {
      const o = tone("sine", [note(62), note(69)], t, 0.9, 0.26 * v);
      const lfo = ctx.createOscillator(), depth = ctx.createGain();
      lfo.frequency.value = 7; depth.gain.value = 9;
      lfo.connect(depth).connect(o.frequency);
      lfo.start(t); lfo.stop(t + 0.95);
      tone("triangle", note(86), t + 0.55, 1.2, 0.12 * v);
      tone("sine", note(98), t + 0.55, 0.8, 0.05 * v);
    },
    // Рычаг: глухой удар и пружина.
    lever(t, v) {
      tone("sine", [140, 45], t, 0.22, 0.5 * v);
      noise(t, 0.08, 0.35 * v, "lowpass", 1400);
      tone("square", [900, 1300], t + 0.05, 0.06, 0.05 * v);
    },
    // Трещотка барабанов: щелчки всё реже до остановки последнего (до ms).
    ticks(t, v, ms) {
      let at = 0.08, gap = 0.045;
      while (at < ms / 1000 - 0.05) {
        noise(t + at, 0.018, 0.22 * v, "highpass", 2500);
        tone("triangle", 1700, t + at, 0.02, 0.05 * v);
        at += gap;
        gap = Math.min(0.16, gap * 1.035);
      }
    },
    // Остановка барабана: «тук», у каждого следующего чуть выше.
    stop(t, v, i) {
      tone("sine", [220 + i * 40, 70], t, 0.16, 0.55 * v);
      noise(t, 0.05, 0.3 * v, "bandpass", 1800);
    },
    // Джекпот: фанфара-арпеджио, аккорд и звон монет.
    jackpot(t, v) {
      [72, 76, 79, 84, 88, 91].forEach((n, i) => {
        tone("square", note(n), t + i * 0.08, 0.22, 0.09 * v);
        tone("triangle", note(n), t + i * 0.08, 0.3, 0.12 * v);
      });
      [84, 88, 91, 96].forEach((n) => tone("triangle", note(n), t + 0.5, 1.4, 0.08 * v));
      for (let i = 0; i < 26; i++) {
        const at = t + 0.5 + Math.random() * 1.4;
        tone("sine", 2600 + Math.random() * 2200, at, 0.09, 0.05 * v);
        noise(at, 0.03, 0.05 * v, "highpass", 6000);
      }
    },
    // Проигрыш: «грустный тромбон» — четыре ноты вниз, последняя с вибрато.
    lose(t, v) {
      const f = ctx.createBiquadFilter();
      f.type = "lowpass"; f.frequency.value = 1100; f.Q.value = 4;
      f.connect(out);
      [[55, 0, 0.32], [54, 0.36, 0.32], [53, 0.72, 0.32], [52, 1.08, 1.1]].forEach(([n, at, d], i) => {
        const o = tone("sawtooth", note(n), t + at, d, 0.26 * v, f);
        if (i === 3) {
          const lfo = ctx.createOscillator(), depth = ctx.createGain();
          lfo.frequency.value = 6; depth.gain.value = 6;
          lfo.connect(depth).connect(o.frequency);
          lfo.start(t + at); lfo.stop(t + at + d);
        }
      });
    },
  };

  window.noirSound = {
    // Проиграть звук name через delayMs; volume — 0..1; arg — доп. параметр.
    play(name, { delayMs = 0, volume = 1, arg } = {}) {
      if (!audio() || !SOUNDS[name]) return;
      if (ctx.state !== "running") ctx.resume();
      SOUNDS[name](ctx.currentTime + 0.02 + delayMs / 1000, volume, arg);
    },
    // Кнопка «Включить звук» в углу экрана — видна, пока браузер не разрешил звук.
    unlockButton() {
      const btn = document.createElement("button");
      btn.className = "sound-unlock";
      btn.type = "button";
      btn.textContent = "🔊 Включить звук";
      btn.onclick = () => { unlock(); setTimeout(sync, 100); };
      document.body.append(btn);
      const sync = () => { btn.hidden = ready(); };
      // Состояние меняется после любого касания страницы.
      addEventListener("pointerdown", () => setTimeout(sync, 100));
      addEventListener("keydown", () => setTimeout(sync, 100));
      audio();
      if (ctx) ctx.onstatechange = sync;
      sync();
    },
  };
})();
