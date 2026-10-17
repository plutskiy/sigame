package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"path"

	qrcode "github.com/skip2/go-qrcode"

	"sigame/internal/avatar"
	"sigame/internal/delivery/session"
	"sigame/internal/delivery/ws"
	"sigame/internal/reaction"
	"sigame/internal/repository"
	"sigame/internal/usecase"
)

func main() {
	packs := repository.NewFilePackRepository("internal/pack/example")
	// Реакции ведущего хранятся на диске, чтобы пережить перезапуск.
	reactions, err := reaction.Open(reactionsDir)
	if err != nil {
		log.Fatalf("реакции: %v", err)
	}
	games := usecase.NewGameUseCase(packs, usecase.WithCustomEmotes(reactions.Has))
	hub := ws.NewHub(games)
	avatars := avatar.NewStore()

	mux := http.NewServeMux()
	mux.Handle("/ws", ws.NewHandler(hub, avatars))
	mux.Handle("/avatar", ws.NewAvatarUploadHandler(hub, avatars))
	mux.Handle("/avatars/", ws.NewAvatarFileHandler(avatars))
	mux.Handle("/reactions", ws.NewReactionsHandler(hub, reactions))
	mux.Handle("/reactions/", ws.NewReactionsHandler(hub, reactions))
	mux.HandleFunc("/join-info", joinInfo)
	mux.HandleFunc("/join-qr.png", joinQR)
	mux.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir("internal/pack/example"))))
	mux.Handle("/", noCache(http.FileServer(http.Dir("web"))))

	for _, u := range playerURLs() {
		log.Printf("игроки заходят на %s", u)
	}
	log.Printf("listening on %s", port)
	// session.Middleware выдаёт каждому браузеру сессионную cookie.
	log.Fatal(http.ListenAndServe(port, session.Middleware(mux)))
}

const port = ":8080"

// reactionsDir — куда сохраняются реакции, загруженные ведущим.
const reactionsDir = "data/reactions"

// noCache просит браузер перепроверять страницы, скрипты и стили при каждой
// загрузке (сервер ответит 304, если файл не менялся). Иначе после обновления
// браузер мог взять старый ws.js из кэша к новой странице — и игра ломалась.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path.Ext(r.URL.Path) {
		case "", ".html", ".js", ".css":
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

// joinInfo отдаёт адреса страницы игрока в локальной сети — табло и
// ведущий показывают их в лобби, чтобы телефоны зашли без кода игры.
func joinInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string][]string{"urls": joinURLs(r)})
}

// joinQR — QR-код со ссылкой на страницу игрока, генерируется на сервере,
// чтобы работать без интернета.
func joinQR(w http.ResponseWriter, r *http.Request) {
	png, err := qrcode.Encode(joinURLs(r)[0], qrcode.Medium, 512)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(png)
}

// joinURLs — адреса в локальной сети, а если их не нашлось — адрес, по
// которому открыта сама страница.
func joinURLs(r *http.Request) []string {
	if urls := playerURLs(); len(urls) > 0 {
		return urls
	}
	return []string{"http://" + r.Host + "/player.html"}
}

// playerURLs — http://<IPv4 этой машины в локальной сети>:8080/player.html.
func playerURLs() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var urls, urls192 []string
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() || ipnet.IP.To4() == nil || !ipnet.IP.IsPrivate() {
			continue
		}
		url := "http://" + ipnet.IP.String() + port + "/player.html"
		if ipnet.IP.To4()[0] == 192 {
			urls192 = append(urls192, url)
		} else {
			urls = append(urls, url)
		}
	}
	return append(urls192, urls...)
}
