package main

import (
	"log"
	"net/http"

	"sigame/internal/delivery/ws"
	"sigame/internal/repository"
	"sigame/internal/usecase"
)

func main() {
	packs := repository.NewFilePackRepository("internal/pack/example")
	games := usecase.NewGameUseCase(packs)
	hub := ws.NewHub(games)
	handler := ws.NewHandler(hub)

	http.Handle("/ws", handler)
	http.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir("internal/pack/example"))))
	http.Handle("/", http.FileServer(http.Dir("web")))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
