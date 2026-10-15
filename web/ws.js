// Общая обёртка над WebSocket для всех трёх клиентов (host/player/display).
// state(view) вызывается при каждом новом снимке игры от сервера.
function connectGame({ onState, onError }) {
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(`${proto}//${location.host}/ws`);

  socket.onmessage = (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.type === "state") onState(msg.game);
    else if (msg.type === "error") onError(msg.message);
  };

  socket.onerror = () => onError("Ошибка соединения");

  function send(obj) {
    socket.send(JSON.stringify(obj));
  }

  return {
    createGame: (pack) => send({ type: "create_game", pack }),
    join: (code, role, name) => send({ type: "join", code, role, name }),
    start: () => send({ type: "start" }),
    selectQuestion: (round, theme, question) =>
      send({ type: "select_question", round, theme, question }),
    buzz: () => send({ type: "buzz" }),
    judge: (correct) => send({ type: "judge", correct }),
    raw: socket,
  };
}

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
// clickable — для ведущего: клик по цене открывает вопрос.
function boardHtml(g, clickable) {
  const themes = g.round.themes;
  const cols = Math.max(1, ...themes.map(t => t.questions.length));
  let html = `<div class="board${clickable ? " board-click" : ""}" style="--cols:${cols};--rows:${themes.length}">`;
  themes.forEach((t, ti) => {
    html += `<div class="board-theme">${escapeHtml(t.name)}</div>`;
    for (let qi = 0; qi < cols; qi++) {
      const q = t.questions[qi];
      if (!q || q.asked) { html += `<div class="board-cell asked"></div>`; continue; }
      const pick = clickable ? ` role="button" tabindex="0" onclick="ws.selectQuestion(${g.currentRound},${ti},${qi})"` : "";
      html += `<div class="board-cell"${pick}>${q.price}</div>`;
    }
  });
  return html + "</div>";
}

// Нижний ряд карточек игроков.
function playersHtml(g) {
  return (g.players || []).map(p => {
    let cls = "pcard";
    if (p.id === g.answeringPlayerId) cls += " answering";
    if (p.lockedOut) cls += " locked";
    if (!p.connected) cls += " offline";
    const initial = escapeHtml(Array.from(p.name || "?")[0].toUpperCase());
    return `<div class="${cls}">
      <div class="pcard-avatar">${initial}</div>
      <div class="pcard-name">${escapeHtml(p.name)}</div>
      <div class="pcard-score${p.score < 0 ? " neg" : ""}">${p.score}</div>
    </div>`;
  }).join("");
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
