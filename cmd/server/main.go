package main

import (
	"log"
	"net/http"

	"sigame/internal/avatar"
	"sigame/internal/delivery/session"
	"sigame/internal/delivery/ws"
	"sigame/internal/repository"
	"sigame/internal/usecase"
)

func main() {
	packs := repository.NewFilePackRepository("internal/pack/example")
	games := usecase.NewGameUseCase(packs)
	hub := ws.NewHub(games)
	avatars := avatar.NewStore()

	mux := http.NewServeMux()
	mux.Handle("/ws", ws.NewHandler(hub, avatars))
	mux.Handle("/avatar", ws.NewAvatarUploadHandler(hub, avatars))
	mux.Handle("/avatars/", ws.NewAvatarFileHandler(avatars))
	mux.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir("internal/pack/example"))))
	mux.Handle("/", http.FileServer(http.Dir("web")))

	log.Println("listening on :8080")
	// session.Middleware выдаёт каждому браузеру сессионную cookie.
	log.Fatal(http.ListenAndServe(":8080", session.Middleware(mux)))
}
