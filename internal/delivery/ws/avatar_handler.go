package ws

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"sigame/internal/avatar"
	"sigame/internal/delivery/session"
)

// AvatarUploadHandler принимает аватарку игрока: POST /avatar, тело —
// сама картинка (JPEG/PNG/GIF). Аватарка привязывается к сессии браузера,
// поэтому её можно загрузить и до входа в игру, и во время игры — тогда
// новое состояние сразу рассылается всем играм, где есть этот игрок.
type AvatarUploadHandler struct {
	hub     *Hub
	avatars *avatar.Store
}

func NewAvatarUploadHandler(hub *Hub, avatars *avatar.Store) *AvatarUploadHandler {
	return &AvatarUploadHandler{hub: hub, avatars: avatars}
}

func (h *AvatarUploadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSONError(w, http.StatusMethodNotAllowed, "только POST")
		return
	}
	sid, fromCookie := session.FromRequest(r)
	if !fromCookie {
		writeJSONError(w, http.StatusForbidden, "нет сессии: включи cookies в браузере")
		return
	}

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, avatar.MaxUploadBytes))
	if err != nil {
		writeJSONError(w, http.StatusRequestEntityTooLarge, avatar.ErrTooLarge.Error())
		return
	}
	img, err := avatar.Normalize(data)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := h.avatars.Put(sid, img)
	if errors.Is(err, avatar.ErrFull) {
		writeJSONError(w, http.StatusServiceUnavailable, err.Error())
		return
	} else if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	url := avatar.URLFor(id)
	for _, g := range h.hub.games.SetAvatar(sid, url) {
		h.hub.Broadcast(g)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"url": url})
}

// AvatarFileHandler отдаёт аватарки: GET /avatars/<id>.jpg.
type AvatarFileHandler struct {
	avatars *avatar.Store
}

func NewAvatarFileHandler(avatars *avatar.Store) *AvatarFileHandler {
	return &AvatarFileHandler{avatars: avatars}
}

func (h *AvatarFileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/avatars/"), ".jpg")
	data, ok := h.avatars.Get(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// ID меняется при каждой новой загрузке, так что картинку можно кэшировать.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
