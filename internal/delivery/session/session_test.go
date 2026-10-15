package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddleware_IssuesAndKeepsCookie(t *testing.T) {
	var gotID string
	var gotFromCookie bool
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID, gotFromCookie = FromRequest(r)
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName || !cookies[0].HttpOnly {
		t.Fatalf("cookies = %+v, want one HttpOnly %s", cookies, CookieName)
	}
	if gotID != cookies[0].Value || gotFromCookie {
		t.Fatalf("first request: id=%q fromCookie=%v, want %q false", gotID, gotFromCookie, cookies[0].Value)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookies[0])
	h.ServeHTTP(httptest.NewRecorder(), req)
	if gotID != cookies[0].Value || !gotFromCookie {
		t.Fatalf("second request: id=%q fromCookie=%v, want same id from cookie", gotID, gotFromCookie)
	}
}

func TestMiddleware_ReplacesInvalidCookie(t *testing.T) {
	var gotID string
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID, _ = FromRequest(r)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: "../../etc"})
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !valid(gotID) {
		t.Fatalf("id = %q, want a freshly generated one", gotID)
	}
}
