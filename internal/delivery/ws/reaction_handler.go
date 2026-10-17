package ws

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"sigame/internal/delivery/session"
	"sigame/internal/reaction"
)

// ReactionsHandler — реакции, загруженные ведущим:
//
//	GET    /reactions       — список (JSON) для кнопок у игроков и ведущего;
//	POST   /reactions       — загрузить (только ведущий), тело — сам файл;
//	DELETE /reactions/<id>  — удалить (только ведущий);
//	GET    /reactions/<id>  — сам файл.
//
// После изменения списка всем клиентам уходит {"type":"reactions"}, и они
// перечитывают список.
type ReactionsHandler struct {
	hub       *Hub
	reactions *reaction.Store
}

func NewReactionsHandler(hub *Hub, reactions *reaction.Store) *ReactionsHandler {
	return &ReactionsHandler{hub: hub, reactions: reactions}
}

func (h *ReactionsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/reactions"), "/")
	switch {
	case r.Method == http.MethodGet && id == "":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		_ = json.NewEncoder(w).Encode(h.reactions.List())
	case r.Method == http.MethodGet:
		h.serveFile(w, r, id)
	case r.Method == http.MethodPost && id == "":
		if !h.isHost(w, r) {
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, reaction.MaxUploadBytes))
		if err != nil {
			writeJSONError(w, http.StatusRequestEntityTooLarge, reaction.ErrTooLarge.Error())
			return
		}
		re, err := h.reactions.Add(data)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, reaction.ErrFull) {
				status = http.StatusConflict
			} else if !errors.Is(err, reaction.ErrNotImage) && !errors.Is(err, reaction.ErrTooLarge) {
				status = http.StatusInternalServerError
			}
			writeJSONError(w, status, err.Error())
			return
		}
		h.hub.NotifyAll("reactions")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(re)
	case r.Method == http.MethodDelete && id != "":
		if !h.isHost(w, r) {
			return
		}
		if err := h.reactions.Delete(id); errors.Is(err, reaction.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, err.Error())
			return
		} else if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		h.hub.NotifyAll("reactions")
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

// isHost — менять реакции может только ведущий (браузер, создавший игру),
// иначе любой телефон в сети мог бы загружать всем что угодно.
func (h *ReactionsHandler) isHost(w http.ResponseWriter, r *http.Request) bool {
	sid, fromCookie := session.FromRequest(r)
	if !fromCookie || !h.hub.games.IsHostSession(sid) {
		writeJSONError(w, http.StatusForbidden, "реакции может менять только ведущий — сначала создай игру")
		return false
	}
	return true
}

func (h *ReactionsHandler) serveFile(w http.ResponseWriter, r *http.Request, id string) {
	path, contentType, err := h.reactions.File(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// Тип — тот, что определён по содержимому при загрузке; nosniff не даёт
	// браузеру трактовать файл как что-то другое.
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, "", info.ModTime(), f)
}
