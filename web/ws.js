// Общая обёртка над WebSocket для всех трёх клиентов (host/player/display).
// onState(view) вызывается при каждом новом снимке игры от сервера.
// onOpen(api) — при каждом (пере)подключении: там клиент заново входит в игру.
// Сервер узнаёт устройство по сессионной cookie, поэтому после обрыва связи
// или перезагрузки страницы игрок возвращается в игру тем же игроком.
function connectGame({ onState, onError, onOpen, onMediaSync }) {
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  let socket = null;
  let stopped = false;
  let retryMs = 1000;

  function open() {
    socket = new WebSocket(`${proto}//${location.host}/ws`);
    socket.onopen = () => { retryMs = 1000; if (onOpen) onOpen(api); };
    socket.onmessage = (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.type === "state") onState(msg.game);
      else if (msg.type === "error") onError(msg.message);
      else if (msg.type === "reactions") loadReactions();
      else if (msg.type === "media_sync" && onMediaSync) onMediaSync(msg.playing, msg.time);
    };
    socket.onclose = () => {
      if (stopped) return;
      onError("Связь потеряна, переподключаемся…");
      setTimeout(open, retryMs);
      retryMs = Math.min(retryMs * 2, 10000);
    };
  }

  function send(obj) {
    if (socket && socket.readyState === WebSocket.OPEN) socket.send(JSON.stringify(obj));
  }

  const api = {
    createGame: (pack) => send({ type: "create_game", pack }),
    join: (code, role, name) => send({ type: "join", code, role, name }),
    start: () => send({ type: "start" }),
    selectQuestion: (round, theme, question) =>
      send({ type: "select_question", round, theme, question }),
    buzz: () => send({ type: "buzz" }),
    judge: (correct) => send({ type: "judge", correct }),
    closeQuestion: () => send({ type: "close_question" }),
    pause: (paused) => send({ type: "pause", paused }),
    setScore: (playerId, score) => send({ type: "set_score", playerId, score }),
    bid: (amount) => send({ type: "bid", amount }),
    passBid: () => send({ type: "pass_bid" }),
    closeBidding: () => send({ type: "close_bidding" }),
    assignSecret: (playerId) => send({ type: "assign_secret", playerId }),
    mediaSync: (playing, time) => send({ type: "media_sync", playing, time }),
    emote: (emote) => send({ type: "emote", emote }),
    casinoAccept: () => send({ type: "casino_accept" }),
    casinoDecline: () => send({ type: "casino_decline" }),
    casinoSpin: () => send({ type: "casino_spin" }),
    casinoClose: () => send({ type: "casino_close" }),
    pullAccept: () => send({ type: "pull_accept" }),
    pullDecline: () => send({ type: "pull_decline" }),
    pullSwipe: (take) => send({ type: "pull_swipe", take }),
    pullClose: () => send({ type: "pull_close" }),
    allAnswer: (text) => send({ type: "all_answer", text }),
    allStartReveal: () => send({ type: "all_start_reveal" }),
    allRevealNext: () => send({ type: "all_reveal_next" }),
    allJudge: (correct) => send({ type: "all_judge", correct }),
    allClose: () => send({ type: "all_close" }),
    close: () => { stopped = true; if (socket) socket.close(); },
  };
  open();
  return api;
}

// Текст ошибки сервера, когда ведущий ещё не создал игру (usecase.ErrNoGame):
// табло и игроки в этом случае ждут и пробуют подключиться снова.
const NO_GAME = "ведущий ещё не создал игру";

// Запоминание игры в браузере, чтобы после перезагрузки страницы зайти
// обратно автоматически. key — "host" | "player" | "display".
const savedGame = {
  get(key) { try { return JSON.parse(localStorage.getItem("sigame." + key)); } catch (e) { return null; } },
  set(key, v) { try { localStorage.setItem("sigame." + key, JSON.stringify(v)); } catch (e) {} },
  clear(key) { try { localStorage.removeItem("sigame." + key); } catch (e) {} },
};

// audioOnly — для вопроса «угадай по аудио» (QuestionAudioGuess): пока он не
// раскрыт, video-сцена играет только звуком, картинка показывается после.
// Контент сцены вроде «🦇🧛🏰» — без единой буквы или цифры, значит это
// эмодзи-ребус, и его стоит показать крупнее, чем обычный текст вопроса.
const EMOJI_ONLY_RE = /^[^\p{L}\p{N}]+$/u;
function isEmojiOnly(text) {
  return EMOJI_ONLY_RE.test(text.trim());
}

function sceneHtml(scene, audioOnly) {
  switch (scene.type) {
    case "text": {
      const cls = isEmojiOnly(scene.content) ? "scene scene-text scene-emoji" : "scene scene-text";
      return `<div class="${cls}">${escapeHtml(scene.content)}</div>`;
    }
    case "image":
      return `<img class="scene scene-image" src="${encodeURI(scene.content)}">`;
    case "audio":
      return `<audio class="scene scene-audio" src="${encodeURI(scene.content)}" controls autoplay></audio>`;
    case "video":
      if (audioOnly) {
        return `<audio class="scene scene-audio" src="${encodeURI(scene.content)}" controls autoplay></audio>`;
      }
      return `<video class="scene scene-video" src="${encodeURI(scene.content)}" controls autoplay></video>`;
    default:
      return "";
  }
}

// Пока кто-то отвечает на вопрос «угадай по аудио», звук ставится на паузу
// (чтобы отвечающего не подслушивал звук из динамиков), и возобновляется,
// если ответ неверный и вопрос снова открыт для остальных.
function pauseWhileAnswering(container, answering) {
  const el = container.querySelector("#scenes audio.scene-audio, .scene-audio");
  if (!el) return;
  if (answering) el.pause();
  else if (el.paused) el.play().catch(() => {});
}

// Останавливает и отвязывает video/audio перед тем, как их заменит новая
// разметка вопроса — иначе браузер держит их сетевые соединения открытыми
// (буферизация и autoplay не прерываются сборщиком мусора сразу), и после
// нескольких вопросов с медиа подряд упирается в лимит соединений к серверу,
// из-за чего следующая картинка/видео перестаёт загружаться.
function releaseMedia(container) {
  container.querySelectorAll("video, audio").forEach(el => {
    el.pause();
    el.removeAttribute("src");
    el.load();
  });
}

// Ведущий перемотал, поставил на паузу или запустил видео/аудио вопроса на
// своём экране — рассылаем табло ту же позицию, чтобы оно повторило перемотку.
function hostMediaSync(container) {
  const el = container.querySelector("#scenes video.scene, #scenes audio.scene-audio");
  if (!el) return;
  const send = () => ws.mediaSync(!el.paused, el.currentTime);
  el.addEventListener("play", send);
  el.addEventListener("pause", send);
  el.addEventListener("seeked", send);
}

// Табло применяет пришедшую от ведущего позицию к своему видео/аудио вопроса.
function applyMediaSync(container, playing, time) {
  const el = container.querySelector("video.scene, audio.scene");
  if (!el) return;
  if (Math.abs(el.currentTime - time) > 0.4) el.currentTime = time;
  if (playing) el.play().catch(() => {});
  else el.pause();
}

function escapeHtml(s) {
  const div = document.createElement("div");
  div.textContent = s;
  return div.innerHTML;
}

// ---------- Общая отрисовка для табло и ведущего ----------

// Скорость «чтения» вопроса: столько миллисекунд на один символ.
// Длительность анимации = длина текста × READ_MS_PER_CHAR.
const READ_MS_PER_CHAR = 60;

// Ключ текущего вопроса: меняется только когда открыли другой вопрос,
// поэтому по нему понятно, надо ли перезапускать анимацию и задержку кнопки.
// ---------- Пауза: весь экран темнеет, поверх — крупная надпись «Пауза» ----------
// resume — только у ведущего: кнопка «Продолжить» прямо на затемнении.
function syncPause(g, resume) {
  let el = document.getElementById("pauseOverlay");
  document.body.classList.toggle("game-paused", !!(g && g.paused));
  if (!g || !g.paused) {
    if (el) el.remove();
    return;
  }
  if (el) return;
  el = document.createElement("div");
  el.id = "pauseOverlay";
  el.setAttribute("role", "status");
  el.innerHTML = `<div class="pause-title">Пауза</div>
    <div class="kicker">${resume ? "Игроки ждут продолжения" : "Ведущий скоро продолжит игру"}</div>
    ${resume ? `<button class="ok">Продолжить</button>` : ""}`;
  if (resume) el.querySelector("button").onclick = resume;
  document.body.appendChild(el);
}

function questionKey(g) {
  const c = g.current;
  return c ? `${c.round}:${c.theme}:${c.question}` : "";
}

// Табло: строка на тему — название слева, цены справа (как в оригинальной «Своей игре»).
// Оформлено как панель-пергамент с вывеской раунда; у темы — язычок цвета
// категории (янтарь / бирюза / пурпур / индиго / алый по кругу), цена — на шильдике.
// clickable — для ведущего: клик по цене открывает вопрос.
function boardHtml(g, clickable) {
  const themes = g.round.themes;
  const cols = Math.max(1, ...themes.map(t => t.questions.length));
  let html = `<div class="panel-wrap board-wrap"><div class="panel holed board-panel">
    <div class="board-head"><span class="banner">
      <span class="banner-title">${escapeHtml(g.round.name)}</span>
      ${g.packName ? `<span class="banner-sub">${escapeHtml(g.packName)}</span>` : ""}
    </span></div>
    <div class="board${clickable ? " board-click" : ""}" style="--cols:${cols};--rows:${themes.length}">`;
  themes.forEach((t, ti) => {
    html += `<div class="board-theme cat-${ti % 5}" data-t="${ti}">${escapeHtml(t.name)}</div>`;
    for (let qi = 0; qi < cols; qi++) {
      const q = t.questions[qi];
      if (!q || q.asked) { html += `<div class="board-cell asked"></div>`; continue; }
      const pick = clickable ? ` role="button" tabindex="0" aria-label="${escapeHtml(t.name)}, ${q.price}" onclick="pickFromBoard(this,${g.currentRound},${ti},${qi})"` : "";
      const badge = q.type === "stake" ? `<span class="board-badge" title="Вопрос со ставкой">★</span>`
        : q.type === "secret" ? `<span class="board-badge" title="Вопрос с секретом">?</span>`
        : q.type === "casino" ? `<span class="board-badge" title="Вопрос-казино">777</span>`
        : q.type === "pull" ? `<span class="board-badge" title="Вопрос-крутка">♥</span>`
        : q.type === "all" ? `<span class="board-badge" title="Вопрос для всех">ВСЕ</span>` : "";
      html += `<div class="board-cell" data-t="${ti}" data-q="${qi}"${pick}>${badge}<span class="plate">${q.price}</span></div>`;
    }
  });
  return html + "</div></div></div>";
}

// Клик ведущего по клетке табло. После клика табло «занято», пока сервер не
// ответит и не пройдёт анимация выбора, — иначе второй клик (двойной или по
// другой клетке) ушёл бы на сервер, когда вопрос уже открыт.
function pickFromBoard(cell, round, theme, question) {
  const board = cell.closest(".board");
  if (!board || board.classList.contains("busy") || board.classList.contains("picking")) return;
  board.classList.add("busy");
  ws.selectQuestion(round, theme, question);
}

// Сколько показывается выбранный вопрос на табло, прежде чем налетит стая
// мышей (игроки учитывают это в задержке кнопки «Ответить»).
const PICK_MS = 1100;

// Показать в container, какой вопрос выбран: клетка g.current приподнимается
// и загорается, строка её темы подсвечивается, остальное табло тускнеет.
// Промис выполняется, когда показ закончен; если табло не на экране — сразу.
function showPickedQuestion(container, g) {
  const c = g.current;
  const board = c && container.querySelector(".board");
  const cell = board && board.querySelector(`.board-cell[data-t="${c.theme}"][data-q="${c.question}"]`);
  if (!cell) return Promise.resolve();
  // Клетка у края табло растёт внутрь, иначе её срезал бы край пергамента.
  const b = board.getBoundingClientRect(), r = cell.getBoundingClientRect();
  const x = r.right > b.right - 4 ? "right" : r.left < b.left + 4 ? "left" : "center";
  const y = r.bottom > b.bottom - 4 ? "bottom" : r.top < b.top + 4 ? "top" : "center";
  cell.style.transformOrigin = `${x} ${y}`;
  board.classList.add("picking");
  cell.classList.add("picked");
  const theme = board.querySelector(`.board-theme[data-t="${c.theme}"]`);
  if (theme) theme.classList.add("picked");
  if (window.noirSound) noirSound.play("pick");
  return new Promise((resolve) => setTimeout(resolve, PICK_MS));
}

// Нижний ряд карточек игроков.
function playersHtml(g) {
  return (g.players || []).map(p => {
    let cls = `pcard acc-${playerColor(p)}`;
    if (p.id === g.answeringPlayerId) cls += " answering";
    if (p.id === g.currentPickerId) cls += " picking";
    if (p.lockedOut) cls += " locked";
    if (p.lateBuzz) cls += " late-buzz";
    if (!p.connected) cls += " offline";
    // Торги вслепую: пока идут — только «ставка ✓»/«пас» (сумму видят
    // сам игрок и ведущий), после вскрытия — суммы всех.
    let bid = "";
    if (g.bidding) {
      const b = g.bidding.bidders.find(x => x.playerId === p.id);
      if (b) {
        cls += b.passed ? " bid-passed" : b.bid ? " bid-active" : "";
        bid = b.passed ? `<div class="pcard-bid pass">пас</div>`
          : b.bid ? `<div class="pcard-bid">${b.amount ? b.amount : "ставка ✓"}</div>` : "";
      }
    } else if (g.auction) {
      const b = g.auction.bids.find(x => x.playerId === p.id);
      if (b) {
        cls += b.passed ? " bid-passed" : p.id === g.auction.winnerId ? " bid-active" : "";
        bid = b.passed ? `<div class="pcard-bid pass">пас</div>` : `<div class="pcard-bid">${b.amount}</div>`;
      }
    }
    // Вопрос для всех: пока игрок пишет — пузырёк с тремя точками, отправил —
    // «✓», ответ открыт и оценён — ✓/✗ (сам текст — в ленте на табло).
    // Карточки перерисовываются при каждом обновлении игры (у всех — когда
    // кто-то один отправил ответ), поэтому «выскакивает» только пузырёк, чей
    // статус сменился, а точки после вставки выравнивает syncTypingDots.
    let chat = "";
    const ans = g.all && g.all.answers.find(x => x.playerId === p.id);
    if (ans) {
      const status = ans.judged ? (ans.correct ? "ok" : "bad") : ans.shown ? "shown" : ans.submitted ? "done" : "typing";
      const key = questionKey(g) + ":" + p.id;
      const fresh = chatSeen[key] !== status ? " fresh" : "";
      chatSeen[key] = status;
      chat = status === "typing"
        ? `<span class="chat-mini typing${fresh}" aria-label="пишет ответ"><i></i><i></i><i></i></span>`
        : `<span class="chat-mini ${status}${fresh}">${{ ok: "✓", bad: "✗", shown: "💬", done: "✓" }[status]}</span>`;
    }
    return `<div class="${cls}">
      ${chat}
      ${avatarHtml(p)}
      <div class="pcard-name"><span>${escapeHtml(p.name)}</span></div>
      <div class="pcard-score${p.score < 0 ? " neg" : ""}">${p.score}</div>
      ${streakHtml(p, "card")}
      ${bid}
    </div>`;
  }).join("");
}

// ---------- Стрики: пламя у игрока, взявшего несколько вопросов подряд ----------
// Сервер считает серию (streak); пламя загорается с STREAK_MIN, с STREAK_BLAZE
// оно крупнее и раскалено добела.
const STREAK_MIN = 3, STREAK_BLAZE = 5;
// Какую серию каждый блок уже показывал — чтобы «вспышка» появления играла
// только когда серия выросла, а не при каждой перерисовке.
const streakSeen = {};

function flameSvg() {
  return `<svg class="flame" viewBox="0 0 24 28" aria-hidden="true">
    <path class="flame-outer" d="M12 1C13 7 19 10 19 19a7 7 0 0 1-14 0c0-4 2-6 3-8 .5 2 1.5 3 2.5 3C10 10 11 5 12 1z"/>
    <path class="flame-mid" d="M12 11c.6 3.5 4.5 5 4.5 9.5a4.5 4.5 0 0 1-9 0c0-2.3 1.2-3.6 2-4.6.3 1.2 1 1.8 1.7 1.8C10.8 15.6 11.4 13.6 12 11z"/>
    <path class="flame-core" d="M12 18.5c.5 1.9 2.6 2.9 2.6 5a2.6 2.6 0 0 1-5.2 0c0-1.5 1-2.7 2.6-5z"/></svg>`;
}

// Значок серии для игрока p; where — в каком блоке страницы он стоит
// (карточка, плашка «Отвечает…», шапка телефона). Пусто, пока серия короткая.
function streakHtml(p, where) {
  const n = p.streak || 0, key = where + ":" + p.id;
  const up = key in streakSeen && n > streakSeen[key];
  streakSeen[key] = n;
  if (n < STREAK_MIN) return "";
  const cls = `streak streak-${where}${n >= STREAK_BLAZE ? " blaze" : ""}${up ? " up" : ""}`;
  return `<span class="${cls}" title="${n} верных ответов подряд">${flameSvg()}<b>${n}</b></span>`;
}

// Точки «пишет…» привязываем к началу шкалы времени страницы: тогда после
// любой перерисовки карточек они прыгают с того же места, а не начинают заново.
// Вызывать после вставки playersHtml в страницу.
function syncTypingDots(root) {
  root.querySelectorAll(".chat-mini.typing i").forEach(d => d.getAnimations().forEach(a => { a.startTime = 0; }));
}

// Бегущая строка только для имён, которые не поместились в карточку игрока.
// Привязываем анимацию к startTime = 0, чтобы перерисовки карточек не сбрасывали
// её в начало, и пересчитываем при изменении ширины контейнера и загрузке шрифтов.
function syncPlayerNames(root) {
  if (!root) return;
  if (!root._nameRO && typeof ResizeObserver === "function") {
    root._nameRO = new ResizeObserver(() => syncPlayerNames(root));
    root._nameRO.observe(root);
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(() => syncPlayerNames(root));
  }
  root.querySelectorAll(".pcard-name").forEach(el => {
    const span = el.firstElementChild;
    if (!span) return;
    const cs = getComputedStyle(el);
    const avail = el.clientWidth - (parseFloat(cs.paddingLeft) || 0) - (parseFloat(cs.paddingRight) || 0);
    const overflow = Math.ceil(span.offsetWidth - avail);
    if (overflow > 1) {
      const dur = Math.max(4.5, +(overflow / 26 + 2.6).toFixed(2));
      el.style.setProperty("--marquee-dist", -overflow + "px");
      el.style.setProperty("--marquee-dur", dur + "s");
      el.classList.add("is-marquee");
      span.getAnimations().forEach(a => { a.startTime = 0; });
    } else {
      el.classList.remove("is-marquee");
      el.style.removeProperty("--marquee-dist");
      el.style.removeProperty("--marquee-dur");
    }
  });
}

// Какой статус пузырька каждого игрока уже показан: "вопрос:игрок" -> статус.
const chatSeen = {};

// Сообщение с ответом игрока для ленты на табло (вопрос для всех): аватарка,
// имя и пузырь с текстом; оценённый ответ — со штампом ✓/✗.
function chatMessageHtml(g, ans, current) {
  const p = (g.players || []).find(x => x.id === ans.playerId) || { id: ans.playerId, name: "Игрок" };
  const verdict = ans.judged ? `<span class="chat-verdict ${ans.correct ? "ok" : "bad"}">${ans.correct ? "✓ верно" : "✗ мимо"}</span>` : "";
  const text = ans.submitted ? escapeHtml(ans.text || "") : `<i class="chat-empty">не успел ответить</i>`;
  return `<div class="chat-msg acc-${playerColor(p)}${current ? " current" : ""}${ans.judged ? (ans.correct ? " ok" : " bad") : ""}" data-id="${ans.playerId}">
    ${avatarHtml(p, "chat-ava")}
    <div class="chat-body"><div class="chat-name">${escapeHtml(p.name)}</div><div class="chat-text">${text}</div></div>
    ${verdict}
  </div>`;
}

// Номер подписного цвета игрока (выдаёт сервер по порядку входа), 0..5.
function playerColor(p) {
  return Number.isInteger(p.color) ? ((p.color % 6) + 6) % 6 : 0;
}

// ---------- Эмоции: игрок выбирает эмодзи, и оно на время закрывает его аватарку ----------
// Тот же список, что domain.Emotes на сервере; EMOTE_MS — domain.EmoteTTL.
const EMOTES = ["😂", "😱", "🔥", "👏", "🤔", "😭", "💀", "🎃", "👻", "❤️"];
const EMOTE_MS = 4000;
// Реакции, загруженные ведущим (GIF и картинки): [{id, url}]. Эмоция игрока
// с такой реакцией — "r:<id>". Список перечитывается, когда сервер сообщает
// об изменении; после загрузки страницам приходит событие "reactions".
let REACTIONS = [];
function loadReactions() {
  return fetch("/reactions").then(r => r.json()).then(list => {
    REACTIONS = Array.isArray(list) ? list : [];
    document.dispatchEvent(new Event("reactions"));
  }).catch(() => {});
}
loadReactions();
const REACTION_RE = /^r:([0-9a-f]{16})$/;

// Содержимое эмоции: эмодзи или картинка реакции ведущего.
function emoteContent(emote) {
  const m = REACTION_RE.exec(emote || "");
  if (m) return `<img src="/reactions/${m[1]}" alt="" draggable="false">`;
  return EMOTES.includes(emote) ? emote : "";
}

// Когда (по часам этого браузера) началась каждая эмоция: "id:seq" -> ms.
// Нужно, чтобы перерисовка карточек не запускала её анимацию заново.
const emoteStart = {};

function emoteHtml(p) {
  const content = emoteContent(p.emote);
  if (!content) return "";
  const key = p.id + ":" + p.emoteSeq;
  if (!(key in emoteStart)) emoteStart[key] = Date.now() - (p.emoteAge || 0);
  const elapsed = Date.now() - emoteStart[key];
  if (elapsed >= EMOTE_MS) return "";
  // Отрицательная задержка продолжает анимацию с того же места.
  const label = REACTION_RE.test(p.emote) ? "реакция" : "эмоция " + p.emote;
  return `<span class="emote" style="animation-delay:-${elapsed}ms" role="img" aria-label="${label}">${content}</span>`;
}

// Аватарка игрока: загруженное фото или портрет монстра в цвете игрока,
// поверх — его эмоция, если она сейчас показывается.
function avatarHtml(p, extraClass) {
  const cls = "pcard-avatar" + (extraClass ? " " + extraClass : "");
  const emote = emoteHtml(p);
  if (p.avatar && p.avatar.startsWith("/avatars/")) {
    return `<div class="${cls} has-photo"><img src="${encodeURI(p.avatar)}" alt="">${emote}</div>`;
  }
  // Без фото — портрет монстра в подписном цвете игрока (из halloween.js),
  // а если декор не загрузился — первая буква имени.
  if (window.noirMonster) {
    return `<div class="${cls}"><img class="monster" src="${noirMonster(playerColor(p))}" alt="">${emote}</div>`;
  }
  return `<div class="${cls}">${escapeHtml(Array.from(p.name || "?")[0].toUpperCase())}${emote}</div>`;
}

// Сцены вопроса; текстовые сцены разбиты на буквы, и цвет проходит по ним
// с шагом READ_MS_PER_CHAR. Несколько текстовых сцен читаются одна за другой.
function readingScenesHtml(scenes, audioOnly) {
  let offset = 0;
  return scenes.map(s => {
    if (s.type !== "text") return sceneHtml(s, audioOnly);
    const letters = Array.from(s.content).map(ch =>
      `<span style="--i:${offset++}">${escapeHtml(ch)}</span>`).join("");
    const cls = isEmojiOnly(s.content) ? "scene scene-text scene-emoji rd" : "scene scene-text rd";
    return `<div class="${cls}" style="--step:${READ_MS_PER_CHAR}ms">${letters}</div>`;
  }).join("");
}
