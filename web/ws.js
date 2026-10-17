// Общая обёртка над WebSocket для всех трёх клиентов (host/player/display).
// onState(view) вызывается при каждом новом снимке игры от сервера.
// onOpen(api) — при каждом (пере)подключении: там клиент заново входит в игру.
// Сервер узнаёт устройство по сессионной cookie, поэтому после обрыва связи
// или перезагрузки страницы игрок возвращается в игру тем же игроком.
function connectGame({ onState, onError, onOpen }) {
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
    bid: (amount) => send({ type: "bid", amount }),
    passBid: () => send({ type: "pass_bid" }),
    assignSecret: (playerId) => send({ type: "assign_secret", playerId }),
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

function sceneHtml(scene) {
  switch (scene.type) {
    case "text":
      return `<div class="scene scene-text">${escapeHtml(scene.content)}</div>`;
    case "image":
      return `<img class="scene scene-image" src="${encodeURI(scene.content)}">`;
    case "audio":
      return `<audio class="scene scene-audio" src="${encodeURI(scene.content)}" controls autoplay></audio>`;
    case "video":
      return `<video class="scene scene-video" src="${encodeURI(scene.content)}" controls autoplay></video>`;
    default:
      return "";
  }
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
    html += `<div class="board-theme cat-${ti % 5}">${escapeHtml(t.name)}</div>`;
    for (let qi = 0; qi < cols; qi++) {
      const q = t.questions[qi];
      if (!q || q.asked) { html += `<div class="board-cell asked"></div>`; continue; }
      const pick = clickable ? ` role="button" tabindex="0" aria-label="${escapeHtml(t.name)}, ${q.price}" onclick="ws.selectQuestion(${g.currentRound},${ti},${qi})"` : "";
      const badge = q.type === "stake" ? `<span class="board-badge" title="Вопрос со ставкой">★</span>`
        : q.type === "secret" ? `<span class="board-badge" title="Вопрос с секретом">?</span>` : "";
      html += `<div class="board-cell"${pick}>${badge}<span class="plate">${q.price}</span></div>`;
    }
  });
  return html + "</div></div></div>";
}

// Нижний ряд карточек игроков.
function playersHtml(g) {
  return (g.players || []).map(p => {
    let cls = `pcard acc-${playerColor(p)}`;
    if (p.id === g.answeringPlayerId) cls += " answering";
    if (p.id === g.currentPickerId) cls += " picking";
    if (p.lockedOut) cls += " locked";
    if (!p.connected) cls += " offline";
    let bid = "";
    if (g.bidding) {
      const b = g.bidding.bidders.find(x => x.playerId === p.id);
      if (b) {
        cls += b.passed ? " bid-passed" : b.amount ? " bid-active" : "";
        bid = b.passed ? `<div class="pcard-bid pass">пас</div>`
          : b.amount ? `<div class="pcard-bid">${b.amount}</div>` : "";
      }
    }
    return `<div class="${cls}">
      ${avatarHtml(p)}
      <div class="pcard-name">${escapeHtml(p.name)}</div>
      <div class="pcard-score${p.score < 0 ? " neg" : ""}">${p.score}</div>
      ${bid}
    </div>`;
  }).join("");
}

// Номер подписного цвета игрока (выдаёт сервер по порядку входа), 0..5.
function playerColor(p) {
  return Number.isInteger(p.color) ? ((p.color % 6) + 6) % 6 : 0;
}

// Аватарка игрока: загруженное фото или портрет монстра в цвете игрока.
function avatarHtml(p, extraClass) {
  const cls = "pcard-avatar" + (extraClass ? " " + extraClass : "");
  if (p.avatar && p.avatar.startsWith("/avatars/")) {
    return `<div class="${cls} has-photo"><img src="${encodeURI(p.avatar)}" alt=""></div>`;
  }
  // Без фото — портрет монстра в подписном цвете игрока (из halloween.js),
  // а если декор не загрузился — первая буква имени.
  if (window.noirMonster) {
    return `<div class="${cls}"><img class="monster" src="${noirMonster(playerColor(p))}" alt=""></div>`;
  }
  return `<div class="${cls}">${escapeHtml(Array.from(p.name || "?")[0].toUpperCase())}</div>`;
}

// Сцены вопроса; текстовые сцены разбиты на буквы, и цвет проходит по ним
// с шагом READ_MS_PER_CHAR. Несколько текстовых сцен читаются одна за другой.
function readingScenesHtml(scenes) {
  let offset = 0;
  return scenes.map(s => {
    if (s.type !== "text") return sceneHtml(s);
    const letters = Array.from(s.content).map(ch =>
      `<span style="--i:${offset++}">${escapeHtml(ch)}</span>`).join("");
    return `<div class="scene scene-text rd" style="--step:${READ_MS_PER_CHAR}ms">${letters}</div>`;
  }).join("");
}
