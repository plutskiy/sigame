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
