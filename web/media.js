// Медиа вопроса на табло: картинка и видео растягиваются на всё свободное
// место (рамка обнимает сам кадр, а не пустые поля), а вопрос «только звук»
// показывается как проигрыватель — пластинка, эквалайзер и полоса времени.
(function () {
  const EQ_BARS = 28;

  function fmt(sec) {
    if (!Number.isFinite(sec)) return "0:00";
    sec = Math.floor(sec);
    return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, "0")}`;
  }

  // Вписывает элемент с собственными пропорциями в коробку-обёртку целиком
  // (и увеличивает маленькие видео/картинки, а не только уменьшает).
  function fit(box, el) {
    const w = el.naturalWidth || el.videoWidth, h = el.naturalHeight || el.videoHeight;
    if (!w || !h) return;
    const frame = 2 * (parseFloat(getComputedStyle(el).borderLeftWidth) || 0);
    const pad = frame + 10;
    const bw = box.clientWidth - pad, bh = box.clientHeight - pad;
    if (bw <= 0 || bh <= 0) return;
    const k = Math.min(bw / w, bh / h);
    el.style.width = Math.floor(w * k) + frame + "px";
    el.style.height = Math.floor(h * k) + frame + "px";
  }

  function wrapVisual(el) {
    const box = document.createElement("div");
    box.className = "scene-media";
    el.replaceWith(box);
    box.append(el);
    const refit = () => fit(box, el);
    el.addEventListener(el.tagName === "IMG" ? "load" : "loadedmetadata", refit);
    new ResizeObserver(refit).observe(box);
    refit();
  }

  function radio(audio) {
    const box = document.createElement("div");
    box.className = "scene-media radio is-paused";
    const bars = Array.from({ length: EQ_BARS }, (_, i) =>
      `<i style="--i:${i};--h:${(0.35 + 0.65 * Math.abs(Math.sin(i * 1.7))).toFixed(2)}"></i>`).join("");
    box.innerHTML = `<div class="radio-panel">
        <div class="radio-disc" aria-hidden="true"><div class="radio-label">${window.noirEmblems ? noirEmblems(["pumpkin"], [1]) : ""}</div></div>
        <div class="radio-side">
          <div class="kicker">Угадай по звуку</div>
          <div class="radio-title">Слушайте…</div>
          <div class="radio-eq" aria-hidden="true">${bars}</div>
          <div class="radio-progress"><b></b></div>
          <div class="radio-time">0:00 / 0:00</div>
          <button type="button" class="radio-play" hidden>▶ Включить звук</button>
        </div>
      </div>`;
    audio.replaceWith(box);
    audio.removeAttribute("controls");
    box.append(audio);

    const title = box.querySelector(".radio-title");
    const bar = box.querySelector(".radio-progress b");
    const time = box.querySelector(".radio-time");
    const play = box.querySelector(".radio-play");
    const sync = () => {
      const on = !audio.paused && !audio.ended;
      box.classList.toggle("is-paused", !on);
      title.textContent = on ? "Слушайте…" : audio.ended ? "Звук закончился" : "Тишина…";
      if (on) play.hidden = true;
    };
    const tick = () => {
      const d = audio.duration;
      bar.style.transform = `scaleX(${d ? Math.min(1, audio.currentTime / d) : 0})`;
      time.textContent = `${fmt(audio.currentTime)} / ${fmt(d)}`;
    };
    ["play", "playing", "pause", "ended"].forEach(e => audio.addEventListener(e, sync));
    ["timeupdate", "loadedmetadata", "durationchange"].forEach(e => audio.addEventListener(e, tick));
    // Браузер не дал включить звук сам (не было нажатий на странице) — кнопка.
    play.onclick = () => audio.play().catch(() => {});
    setTimeout(() => { if (audio.paused && !audio.ended && audio.currentTime === 0) play.hidden = false; }, 1200);
    sync();
    tick();
  }

  window.noirMedia = {
    enhance(root) {
      const q = root.querySelector(".question");
      if (!q) return;
      const media = q.querySelectorAll("img.scene, video.scene, audio.scene");
      q.classList.toggle("has-media", media.length > 0);
      media.forEach(el => (el.tagName === "AUDIO" ? radio(el) : wrapVisual(el)));
    },
  };
})();
