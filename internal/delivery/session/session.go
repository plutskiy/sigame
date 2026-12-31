// Package session выдаёт каждому браузеру сессионную cookie, по которой
// сервер узнаёт устройство при повторном входе: один браузер — один игрок
// в игре, а ведущий может вернуться к своей игре после перезагрузки.
package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"
)

const (
	CookieName = "sigame_sid"
	maxAge     = 30 * 24 * time.Hour
	idBytes    = 16
)

type ctxKey struct{}

type info struct {
	id string
	// fromCookie — сессия пришла в cookie запроса, а не выдана только что.
	// WebSocket без cookie означает, что браузер её не хранит.
	fromCookie bool
}

// Middleware кладёт ID сессии в контекст запроса; если валидной cookie
// нет, генерирует новую и выставляет её в ответе.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := info{}
		if c, err := r.Cookie(CookieName); err == nil && valid(c.Value) {
			s = info{id: c.Value, fromCookie: true}
		} else {
			s.id = newID()
		}
		// Продлеваем cookie при каждом заходе на страницу.
		http.SetCookie(w, &http.Cookie{
			Name:     CookieName,
			Value:    s.id,
			Path:     "/",
			MaxAge:   int(maxAge / time.Second),
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
		})
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, s)))
	})
}

// FromRequest возвращает ID сессии и признак того, что он пришёл в cookie.
// Без Middleware вернёт пустую строку.
func FromRequest(r *http.Request) (id string, fromCookie bool) {
	s, _ := r.Context().Value(ctxKey{}).(info)
	return s.id, s.fromCookie
}

func newID() string {
	b := make([]byte, idBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func valid(v string) bool {
	if len(v) != idBytes*2 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}
