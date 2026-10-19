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
  function makeNoise() {
    noiseBuf = ctx.createBuffer(1, ctx.sampleRate * 0.5, ctx.sampleRate);
    const d = noiseBuf.getChannelData(0);
    for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
    return noiseBuf;
  }
  // Короткий шум через фильтр — щелчки, удары, звон монет.
  function noise(t, dur, vol, filterType, freq, dest) {
    if (!noiseBuf) makeNoise();
    const s = ctx.createBufferSource(), f = ctx.createBiquadFilter(), g = ctx.createGain();
    s.buffer = noiseBuf;
    f.type = filterType; f.frequency.value = freq;
    g.gain.setValueAtTime(vol, t);
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    s.connect(f).connect(g).connect(dest || out);
    s.start(t); s.stop(t + dur + 0.02);
  }

  const note = (n) => 440 * Math.pow(2, (n - 69) / 12); // MIDI-номер -> Гц

  // Шина с реверберацией: смесь сухого звука и «зала» (импульс — затухающий
  // шум, генерируется один раз). mix — доля «зала».
  let irBuf = null;
  function wet(mix) {
    if (!irBuf) {
      const len = ctx.sampleRate * 2.2;
      irBuf = ctx.createBuffer(2, len, ctx.sampleRate);
      for (let ch = 0; ch < 2; ch++) {
        const d = irBuf.getChannelData(ch);
        for (let i = 0; i < len; i++) d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, 3);
      }
    }
    const input = ctx.createGain(), conv = ctx.createConvolver(), send = ctx.createGain();
    conv.buffer = irBuf;
    send.gain.value = mix;
    input.connect(out);
    input.connect(send).connect(conv).connect(out);
    return input;
  }

  // Медь: на каждую ноту три чуть расстроенных «пилы» через фильтр, который
  // раскрывается на атаке (характерное «вау» духовых); vibrato — дрожание.
  function brass(notes, t, dur, vol, dest, vibrato) {
    const f = ctx.createBiquadFilter(), g = ctx.createGain();
    f.type = "lowpass"; f.Q.value = 2;
    f.frequency.setValueAtTime(500, t);
    f.frequency.exponentialRampToValueAtTime(4200, t + 0.06);
    f.frequency.exponentialRampToValueAtTime(1900, t + Math.min(dur, 0.5));
    g.gain.setValueAtTime(0.0001, t);
    g.gain.exponentialRampToValueAtTime(1, t + 0.03);
    g.gain.setValueAtTime(1, t + dur * 0.7);
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    f.connect(g).connect(dest || out);
    let lfo = null;
    if (vibrato) {
      lfo = ctx.createOscillator();
      lfo.frequency.value = 5.5;
      lfo.start(t + 0.35); lfo.stop(t + dur);
    }
    for (const n of notes) {
      for (const det of [-9, 0, 8]) {
        const o = ctx.createOscillator(), og = ctx.createGain();
        o.type = "sawtooth";
        o.frequency.value = note(n);
        o.detune.value = det;
        if (lfo) { const d = ctx.createGain(); d.gain.value = 14; lfo.connect(d).connect(o.detune); }
        og.gain.value = vol / 3;
        o.connect(og).connect(f);
        o.start(t); o.stop(t + dur + 0.02);
      }
    }
  }

  // Колокольчик: чистый тон с быстрой атакой и долгим хвостом, pan — -1..1.
  function bell(freq, t, dur, vol, dest, pan) {
    const p = ctx.createStereoPanner ? ctx.createStereoPanner() : ctx.createGain();
    if (p.pan) p.pan.value = pan || 0;
    p.connect(dest || out);
    tone("sine", freq, t, dur, vol, p);
  }

  // Удар: басовый «бум» и тарелка.
  function boom(t, v, dest) {
    tone("sine", [120, 38], t, 0.45, 0.7 * v, dest);
    const s = ctx.createBufferSource(), f = ctx.createBiquadFilter(), g = ctx.createGain();
    s.buffer = noiseBuf || makeNoise();
    f.type = "highpass"; f.frequency.value = 5200;
    g.gain.setValueAtTime(0.22 * v, t);
    g.gain.exponentialRampToValueAtTime(0.0001, t + 1.6);
    s.loop = true;
    s.connect(f).connect(g).connect(dest || out);
    s.start(t); s.stop(t + 1.65);
  }

  // ---------- Звуки ----------

  const SOUNDS = {
    // Выбран вопрос: глухой удар, колокол и короткий взлёт-перелив.
    pick(t, v) {
      const bus = wet(0.3);
      tone("sine", [160, 55], t, 0.35, 0.35 * v, bus);
      bell(note(76), t, 0.9, 0.09 * v, bus, 0);
      bell(note(83), t, 0.7, 0.05 * v, bus, 0);
      [79, 83, 86, 91].forEach((n, i) => bell(note(n), t + 0.12 + i * 0.05, 0.35, 0.04 * v, bus, (i - 1.5) * 0.3));
    },
    // Верный ответ: восходящий мажорный перезвон и искорки.
    right(t, v) {
      const bus = wet(0.3);
      [72, 76, 79, 84].forEach((n, i) => {
        bell(note(n), t + i * 0.075, 0.5, 0.1 * v, bus, (i - 1.5) * 0.25);
        tone("triangle", note(n), t + i * 0.075, 0.18, 0.05 * v, bus);
      });
      tone("triangle", note(88), t + 0.3, 0.7, 0.06 * v, bus);
      for (let i = 0; i < 6; i++) bell(3200 + Math.random() * 2000, t + 0.32 + Math.random() * 0.4, 0.1, 0.03 * v, bus, Math.random() * 2 - 1);
    },
    // Неверный ответ: низкий двойной гудок «э-э», как ошибка в викторине.
    wrong(t, v) {
      const f = ctx.createBiquadFilter();
      f.type = "lowpass"; f.frequency.value = 900; f.Q.value = 3;
      f.connect(out);
      [[0, 0.16], [0.2, 0.32]].forEach(([at, d]) => {
        tone("square", [note(43), note(41)], t + at, d, 0.16 * v, f);
        tone("sawtooth", [note(44), note(42)], t + at, d, 0.08 * v, f);
      });
    },
    // Сообщение: короткий двойной «блип», как пришедшее в мессенджере.
    message(t, v) {
      tone("sine", note(84), t, 0.09, 0.16 * v);
      tone("sine", note(91), t + 0.08, 0.14, 0.14 * v);
    },
    // Свайп карточки: шорох-«вжух» слева направо.
    swipe(t, v) {
      const s = ctx.createBufferSource(), f = ctx.createBiquadFilter(), g = ctx.createGain();
      s.buffer = noiseBuf || makeNoise();
      f.type = "bandpass"; f.Q.value = 1.4;
      f.frequency.setValueAtTime(600, t);
      f.frequency.exponentialRampToValueAtTime(3200, t + 0.22);
      g.gain.setValueAtTime(0.0001, t);
      g.gain.exponentialRampToValueAtTime(0.5 * v, t + 0.06);
      g.gain.exponentialRampToValueAtTime(0.0001, t + 0.3);
      const pan = ctx.createStereoPanner ? ctx.createStereoPanner() : ctx.createGain();
      if (pan.pan) { pan.pan.setValueAtTime(0.6, t); pan.pan.linearRampToValueAtTime(-0.8, t + 0.3); }
      s.connect(f).connect(g).connect(pan).connect(out);
      s.start(t); s.stop(t + 0.32);
    },
    // Мэтч: два тёплых «дзынь» вверх, затем ~4 с нежной мелодии колокольчиков
    // поверх мягких аккордов (E — A — B — E) и искорки.
    match(t, v) {
      const bus = wet(0.4);
      bell(note(76), t, 0.5, 0.12 * v, bus, -0.2);
      bell(note(83), t + 0.13, 0.9, 0.12 * v, bus, 0.2);
      [[64, 68, 71], [69, 73, 76], [71, 75, 78], [64, 68, 71, 76]].forEach((chord, i) =>
        chord.forEach((n) => tone("triangle", note(n), t + 0.3 + i * 1, i === 3 ? 1.6 : 1.05, 0.04 * v, bus)));
      [83, 80, 76, 81, 85, 88, 87, 83, 78, 76, 80, 83, 88].forEach((n, i) =>
        bell(note(n), t + 0.35 + i * 0.3, 0.5, 0.075 * v, bus, Math.sin(i) * 0.4));
      for (let i = 0; i < 24; i++) bell(3000 + Math.random() * 2500, t + 0.3 + Math.random() * 4, 0.12, 0.03 * v, bus, Math.random() * 2 - 1);
    },
    // Поцелуй: короткий «чмок» — щелчок с быстрым спадом высоты.
    kiss(t, v) {
      tone("sine", [1400, 380], t, 0.07, 0.22 * v);
      noise(t, 0.025, 0.18 * v, "bandpass", 2200);
      tone("sine", [900, 1500], t + 0.07, 0.05, 0.08 * v);
    },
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
    // Джекпот: удар с тарелкой, «та-да-да» медью, большой медный аккорд с
    // вибрато, восходящий перезвон и монеты, рассыпающиеся по стерео, — всё
    // с реверберацией, чтобы звучало широко, как в зале казино.
    jackpot(t, v) {
      const bus = wet(0.35);
      boom(t, v, bus);
      [72, 76, 79].forEach((n, i) => brass([n], t + i * 0.11, 0.1, 0.11 * v, bus));
      boom(t + 0.36, v * 0.8, bus);
      brass([48, 60, 64, 67, 72, 76, 79], t + 0.36, 1.7, 0.13 * v, bus, true);
      tone("triangle", note(36), t + 0.36, 1.7, 0.22 * v, bus);
      // Перезвон вверх по пентатонике.
      [84, 86, 88, 91, 93, 96, 98, 100, 103, 105, 108].forEach((n, i) =>
        bell(note(n), t + 0.4 + i * 0.05, 0.6, 0.06 * v, bus, (i % 2 ? 1 : -1) * 0.5));
      // Монеты: по две частоты (звон), каждая в своей точке стерео.
      for (let i = 0; i < 44; i++) {
        const at = t + 0.55 + Math.pow(Math.random(), 0.8) * 2.2;
        const f = 2400 + Math.random() * 2600, pan = Math.random() * 2 - 1;
        bell(f, at, 0.14, 0.09 * v, bus, pan);
        bell(f * 2.76, at, 0.08, 0.035 * v, bus, pan);
      }
      // Финальный «блеск»: высокий аккорд-колокол.
      [96, 100, 103, 108].forEach((n) => bell(note(n), t + 2.1, 1.3, 0.05 * v, bus, 0));
    },
    // Стая летучих мышей: шелест множества крыльев (шум, «порхающий» с
    // разной частотой), свист воздуха и редкий писк. Звук пролетает по
    // стерео в сторону стаи (dir: 1 — слева направо) и громче всего в
    // середине, когда стая закрывает экран.
    swarm(t, v, { dir = 1, ms = 2400 } = {}) {
      const D = ms / 1000;
      const pan = ctx.createStereoPanner ? ctx.createStereoPanner() : ctx.createGain();
      if (pan.pan) {
        pan.pan.setValueAtTime(-0.9 * dir, t);
        pan.pan.linearRampToValueAtTime(0.9 * dir, t + D);
      }
      // Звучит дважды на каждом вопросе — поэтому тише звуков казино.
      const env = ctx.createGain(), peak = 0.5 * v;
      env.gain.setValueAtTime(0, t);
      env.gain.linearRampToValueAtTime(peak * 0.45, t + D * 0.2);
      env.gain.linearRampToValueAtTime(peak, t + D * 0.45);
      env.gain.setValueAtTime(peak, t + D * 0.62);
      env.gain.linearRampToValueAtTime(peak * 0.35, t + D * 0.85);
      env.gain.linearRampToValueAtTime(0, t + D);
      env.connect(pan).connect(wet(0.25));

      const src = (start) => {
        const s = ctx.createBufferSource();
        s.buffer = noiseBuf || makeNoise();
        s.loop = true;
        s.playbackRate.value = 0.8 + Math.random() * 0.4;
        s.start(t, start); s.stop(t + D + 0.05);
        return s;
      };
      // Крылья: несколько слоёв шума, каждый «хлопает» со своей частотой.
      [[13, 700, 0.5], [17, 1100, 0.42], [21, 1500, 0.36], [26, 2100, 0.3], [31, 2900, 0.22]].forEach(([rate, freq, vol], i) => {
        const f = ctx.createBiquadFilter(), g = ctx.createGain(), lfo = ctx.createOscillator(), depth = ctx.createGain();
        f.type = "bandpass"; f.frequency.value = freq; f.Q.value = 1.1;
        g.gain.value = vol * 0.5;
        lfo.type = "triangle";
        lfo.frequency.setValueAtTime(rate * 0.85, t);
        lfo.frequency.linearRampToValueAtTime(rate * 1.15, t + D);
        depth.gain.value = vol * 0.5;
        lfo.connect(depth).connect(g.gain); // громкость качается 0..vol — взмахи
        lfo.start(t + i * 0.013); lfo.stop(t + D + 0.05);
        src(i * 0.07).connect(f).connect(g).connect(env);
      });
      // Свист воздуха: низкий шум, фильтр открывается к середине пролёта.
      const air = ctx.createBiquadFilter(), ag = ctx.createGain();
      air.type = "lowpass"; air.Q.value = 0.7;
      air.frequency.setValueAtTime(250, t);
      air.frequency.exponentialRampToValueAtTime(1800, t + D * 0.5);
      air.frequency.exponentialRampToValueAtTime(300, t + D);
      ag.gain.value = 0.9;
      src(0.2).connect(air).connect(ag).connect(env);
      // Писк: короткие ультразвуковые «чирики» вверх-вниз, кое-где двойные.
      for (let i = 0; i < 12; i++) {
        const at = t + D * (0.15 + Math.random() * 0.65);
        const f0 = 5200 + Math.random() * 2400;
        const chirp = (x) => {
          const o = ctx.createOscillator(), g = ctx.createGain();
          o.type = "sine";
          o.frequency.setValueAtTime(f0, x);
          o.frequency.exponentialRampToValueAtTime(f0 * 1.35, x + 0.025);
          o.frequency.exponentialRampToValueAtTime(f0 * 0.8, x + 0.06);
          g.gain.setValueAtTime(0.0001, x);
          g.gain.exponentialRampToValueAtTime(0.05, x + 0.008);
          g.gain.exponentialRampToValueAtTime(0.0001, x + 0.065);
          o.connect(g).connect(env);
          o.start(x); o.stop(x + 0.08);
        };
        chirp(at);
        if (Math.random() < 0.4) chirp(at + 0.09);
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

  // ---------- Фоновая музыка: хэллоуинская петля, генерируется на лету ----------
  // Ля минор (гармонический, с соль-диезом), 104 удара в минуту, петля из 16
  // тактов: щипковый бас, клавесинное арпеджио, органный пэд, мелодия
  // «музыкальной шкатулки», тихая перкуссия, колокол в начале петли и
  // терменвокс в середине второй части. Ноты расставляются заранее на шкале
  // времени аудио (планировщик с запасом ~0,3 с), поэтому не «плывут».
  const BPM = 104, STEP = 60 / BPM / 2; // восьмая нота
  const CHORDS = { Am: [57, 60, 64], F: [53, 57, 60], Dm: [50, 53, 57], E: [52, 56, 59], E7: [52, 56, 59, 62],
    G: [55, 59, 62], Em: [52, 55, 59], C: [48, 52, 55] };
  const BASS = { Am: 45, F: 41, Dm: 38, E: 40, E7: 40, G: 43, Em: 40, C: 36 };
  // 16 тактов: часть A (тише, мелодия во второй половине) и часть B.
  const SONG = ["Am", "F", "Dm", "E", "Am", "F", "Dm", "E7", "F", "G", "Em", "Am", "Dm", "Am", "F", "E7"];
  // Мелодия по восьмым (0 — пауза), только где играет шкатулка.
  const MELODY = {
    4: [69, 0, 72, 0, 76, 0, 81, 0], 5: [84, 0, 81, 0, 77, 0, 72, 0],
    6: [74, 0, 77, 0, 76, 0, 80, 0], 7: [81, 0, 0, 0, 80, 0, 76, 0],
    8: [81, 0, 79, 0, 77, 0, 76, 0], 9: [74, 0, 79, 0, 83, 0, 86, 0],
    10: [83, 0, 79, 0, 76, 0, 71, 0], 11: [72, 0, 76, 0, 81, 0, 84, 0],
    12: [86, 0, 84, 0, 81, 0, 77, 0], 13: [76, 0, 81, 0, 84, 0, 88, 0],
    14: [89, 0, 88, 0, 84, 0, 81, 0], 15: [80, 0, 76, 0, 71, 0, 68, 0],
  };
  const ARP = [0, 1, 2, 3, 2, 1, 0, 1];
  const music = { enabled: true, want: false, playing: false, bus: null, timer: null, next: 0, step: 0 };
  try { music.enabled = localStorage.getItem("sigame.music") !== "off"; } catch (e) {}

  // Один шаг (восьмая) музыки в момент t на шину dest.
  function musicStep(t, step, dest) {
    const bar = Math.floor(step / 8) % SONG.length, pos = step % 8;
    const name = SONG[bar], chord = CHORDS[name], partB = bar >= 8;
    if (pos === 0) {
      // Органный пэд на весь такт: два расстроенных «пилы» через мягкий фильтр.
      const f = ctx.createBiquadFilter(), g = ctx.createGain(), len = STEP * 8;
      f.type = "lowpass"; f.frequency.value = partB ? 1100 : 800;
      g.gain.setValueAtTime(0.0001, t);
      g.gain.linearRampToValueAtTime(0.035, t + 0.5);
      g.gain.setValueAtTime(0.035, t + len - 0.4);
      g.gain.linearRampToValueAtTime(0.0001, t + len + 0.1);
      f.connect(g).connect(dest);
      chord.forEach((n) => [-7, 7].forEach((det) => {
        const o = ctx.createOscillator();
        o.type = "sawtooth"; o.frequency.value = note(n); o.detune.value = det;
        o.connect(f); o.start(t); o.stop(t + len + 0.15);
      }));
      // Колокол в начале петли, терменвокс в середине второй части.
      if (bar === 0) [1, 2.4, 3.0, 4.2].forEach((k, i) => bell(note(45) * k, t, 3.2 - i * 0.5, 0.06 / (i + 1), dest, 0));
      if (bar === 12) {
        const o = tone("sine", note(81), t + STEP * 2, STEP * 6, 0.05, dest);
        o.frequency.setValueAtTime(note(81), t + STEP * 2);
        o.frequency.linearRampToValueAtTime(note(88), t + STEP * 4);
        o.frequency.linearRampToValueAtTime(note(84), t + STEP * 7);
        const lfo = ctx.createOscillator(), d = ctx.createGain();
        lfo.frequency.value = 6; d.gain.value = 10;
        lfo.connect(d).connect(o.frequency); lfo.start(t); lfo.stop(t + STEP * 8.2);
      }
    }
    // Щипковый бас: на «раз» и «три» основной тон, на «и» второй доли — квинта.
    if (pos === 0 || pos === 4 || pos === 3 || pos === 7) {
      const b = BASS[name] + (pos === 3 || pos === 7 ? 7 : 0);
      tone("triangle", note(b), t, 0.32, pos === 0 ? 0.2 : 0.13, dest);
      tone("sine", note(b - 12), t, 0.28, pos === 0 ? 0.16 : 0.08, dest);
    }
    // Клавесинное арпеджио по аккорду (октавой выше), чуть влево.
    const tones = [chord[0] + 12, chord[1] + 12, chord[2] + 12, chord[0] + 24];
    const a = ctx.createStereoPanner ? ctx.createStereoPanner() : ctx.createGain();
    if (a.pan) a.pan.value = -0.3;
    a.connect(dest);
    const hf = ctx.createBiquadFilter();
    hf.type = "lowpass"; hf.frequency.value = 2600; hf.connect(a);
    tone("square", note(tones[ARP[pos]]), t, 0.16, partB ? 0.03 : 0.024, hf);
    // Мелодия шкатулки: чистый тон + призвук, вправо.
    const m = MELODY[bar] && MELODY[bar][pos];
    if (m) {
      bell(note(m), t, 0.7, 0.06, dest, 0.3);
      bell(note(m) * 3, t, 0.25, 0.012, dest, 0.3);
    }
    // Перкуссия: мягкий удар на «раз» и «три», «тик» на слабые доли.
    if (pos === 0 || pos === 4) tone("sine", [95, 42], t, 0.22, partB ? 0.22 : 0.16, dest);
    if (pos % 2 === 1) noise(t, 0.03, partB ? 0.05 : 0.035, "highpass", 7000, dest);
  }

  function musicTick() {
    while (music.next < ctx.currentTime + 0.3) {
      musicStep(music.next, music.step, music.bus);
      music.next += STEP;
      music.step++;
    }
  }

  // Включить или выключить музыку с плавным переходом.
  function musicApply() {
    const on = music.enabled && music.want && ready();
    if (on && !music.playing) {
      music.playing = true;
      const g = ctx.createGain();
      g.gain.setValueAtTime(0.0001, ctx.currentTime);
      g.gain.linearRampToValueAtTime(0.55, ctx.currentTime + 2.5);
      g.connect(wet(0.25));
      music.bus = g;
      music.step = 0; // каждый раз — с начала петли, с колокола
      music.next = ctx.currentTime + 0.1;
      musicTick();
      music.timer = setInterval(musicTick, 100);
    } else if (!on && music.playing) {
      music.playing = false;
      clearInterval(music.timer);
      const g = music.bus, now = ctx.currentTime;
      g.gain.cancelScheduledValues(now);
      g.gain.setValueAtTime(g.gain.value, now);
      g.gain.linearRampToValueAtTime(0.0001, now + 1.2);
      setTimeout(() => g.disconnect(), 1500);
    }
  }

  window.noirMusic = {
    // Играть ли сейчас (табло: всегда, кроме открытого вопроса).
    set(want) { music.want = !!want; audio(); musicApply(); },
    // Кнопка «♫ Музыка» в углу табло: вкл/выкл, запоминается в браузере.
    toggleButton() {
      const btn = document.createElement("button");
      btn.className = "music-toggle";
      btn.type = "button";
      const label = () => { btn.textContent = music.enabled ? "♫ Музыка: вкл" : "♫ Музыка: выкл"; btn.classList.toggle("off", !music.enabled); };
      btn.onclick = () => {
        music.enabled = !music.enabled;
        try { localStorage.setItem("sigame.music", music.enabled ? "on" : "off"); } catch (e) {}
        label(); unlock(); setTimeout(musicApply, 100);
      };
      label();
      document.body.append(btn);
    },
    // Играет ли музыка сейчас.
    get playing() { return music.playing; },
    // Для превью: расставить steps восьмых, начиная с t, на основной выход.
    _render(t, steps) { for (let i = 0; i < steps; i++) musicStep(t + i * STEP, i, out); },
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
      if (ctx) ctx.onstatechange = () => { sync(); musicApply(); };
      sync();
    },
  };
})();
