package ws

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"sigame/internal/avatar"
	"sigame/internal/delivery/session"
	"sigame/internal/domain"
)

var upgrader = websocket.Upgrader{
	// Локальный сервер для игры в одной сети — любой источник допустим.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// pongWait — сколько ждём ответный pong или любое сообщение от клиента,
// прежде чем считать соединение мёртвым. pingPeriod — как часто пингуем,
// с запасом, чтобы pong успел дойти до истечения pongWait. Без этого
// подвисшее соединение (отвалившийся Wi-Fi у табло/телефона) не детектится:
// ReadMessage блокируется бесконечно, клиент остаётся в Hub зарегистрированным,
// но больше никогда не получает ни снимки игры, ни media_sync.
const (
	pongWait   = 60 * time.Second
	pingPeriod = pongWait * 9 / 10
	writeWait  = 10 * time.Second
)

// Handler отдаёт HTTP-хендлер для апгрейда соединения до WebSocket.
// Привязка к конкретной игре и роли происходит первым сообщением клиента
// (create_game или join), а не параметрами URL.
// Сессию клиента (cookie, см. пакет session) хендлер берёт из запроса на
// апгрейд — её должен выставить session.Middleware.
type Handler struct {
	hub     *Hub
	avatars *avatar.Store
}

func NewHandler(hub *Hub, avatars *avatar.Store) *Handler {
	return &Handler{hub: hub, avatars: avatars}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}

	c := &Client{conn: conn, send: make(chan []byte, 16)}
	// Без cookie в запросе браузер сессию не хранит — такой клиент может
	// смотреть табло, но не войти игроком или ведущим (см. usecase).
	if sid, fromCookie := session.FromRequest(r); fromCookie {
		c.sessionID = sid
	}
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	go c.writePump()
	h.readPump(c)
}

func (h *Handler) readPump(c *Client) {
	defer func() {
		if c.gameID != "" {
			h.hub.Unregister(c)
			h.markDisconnected(c)
		} else {
			close(c.send)
		}
		c.conn.Close()
	}()

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			h.hub.sendError(c, "invalid message")
			continue
		}

		if err := h.handle(c, env.Type, data); err != nil {
			h.hub.sendError(c, err.Error())
		}
	}
}

// pauseAllowed — что можно делать, пока игра на паузе: снять паузу,
// подключиться, показать эмоцию и поправить счёт. Остальные ходы ждут продолжения.
var pauseAllowed = map[string]bool{"pause": true, "join": true, "create_game": true, "emote": true, "set_score": true}

func (h *Handler) handle(c *Client, msgType string, raw []byte) error {
	if c.gameID != "" && !pauseAllowed[msgType] {
		paused := false
		_ = h.hub.games.Read(c.gameID, func(g *domain.Game) { paused = g.Paused })
		if paused {
			return errors.New("игра на паузе")
		}
	}
	switch msgType {
	case "set_score":
		if c.role != domain.RoleHost {
			return errors.New("менять очки может только ведущий")
		}
		var m setScoreMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.SetScore(c.gameID, m.PlayerID, m.Score)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "pause":
		if c.role != domain.RoleHost {
			return errors.New("поставить паузу может только ведущий")
		}
		var m pauseMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.SetPaused(c.gameID, m.Paused)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "create_game":
		if c.gameID != "" {
			return errAlreadyJoined
		}
		var m createGameMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.CreateGame(m.Pack, c.sessionID)
		if err != nil {
			return err
		}
		c.gameID = g.ID
		c.role = domain.RoleHost
		c.playerID = g.HostID
		h.hub.Register(c)
		h.hub.Broadcast(g)
		return nil

	case "join":
		var m joinMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		if c.gameID != "" {
			return errAlreadyJoined
		}
		player, g, err := h.hub.games.JoinGame(m.Code, domain.Role(m.Role), m.Name, c.sessionID)
		if err != nil {
			return err
		}
		if c.role = domain.Role(m.Role); c.role == domain.RolePlayer {
			// Аватарку могли загрузить до входа в игру.
			if url := h.avatars.URL(c.sessionID); url != "" {
				h.hub.games.SetAvatar(c.sessionID, url)
			}
		}
		c.gameID = g.ID
		if player != nil {
			c.playerID = player.ID
		}
		h.hub.Register(c)
		h.hub.Broadcast(g)
		return nil

	case "start":
		g, err := h.hub.games.StartGame(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "select_question":
		var m selectQuestionMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		ref := domain.QuestionRef{Round: m.Round, Theme: m.Theme, Question: m.Question}
		g, err := h.hub.games.SelectQuestion(c.gameID, ref)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "buzz":
		g, err := h.hub.games.Buzz(c.gameID, c.playerID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "judge":
		var m judgeMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.Judge(c.gameID, m.Correct)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "bid":
		var m bidMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.Bid(c.gameID, c.playerID, m.Amount)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "close_bidding":
		if c.role != domain.RoleHost {
			return errors.New("закрыть торги может только ведущий")
		}
		g, err := h.hub.games.CloseBidding(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "pass_bid":
		g, err := h.hub.games.PassBid(c.gameID, c.playerID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "emote":
		var m emoteMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.Emote(c.gameID, c.playerID, m.Emote)
		if err != nil {
			return err
		}
		if g != nil { // nil — эмоция отброшена антиспамом
			h.hub.Broadcast(g)
		}
		return nil

	case "casino_accept", "casino_decline", "casino_spin":
		act := map[string]func(string, string) (*domain.Game, error){
			"casino_accept":  h.hub.games.AcceptCasino,
			"casino_decline": h.hub.games.DeclineCasino,
			"casino_spin":    h.hub.games.SpinCasino,
		}[msgType]
		g, err := act(c.gameID, c.playerID)
		if err != nil {
			return err
		}
		if g != nil { // nil — прокрутка отброшена (слишком часто)
			h.hub.Broadcast(g)
		}
		return nil

	case "pull_accept", "pull_decline":
		act := h.hub.games.AcceptPull
		if msgType == "pull_decline" {
			act = h.hub.games.DeclinePull
		}
		g, err := act(c.gameID, c.playerID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "pull_swipe":
		var m pullSwipeMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.SwipePull(c.gameID, c.playerID, m.Take)
		if err != nil {
			return err
		}
		if g != nil { // nil — свайп отброшен (слишком часто)
			h.hub.Broadcast(g)
		}
		return nil

	case "pull_close":
		if c.role != domain.RoleHost {
			return errors.New("закрыть крутку может только ведущий")
		}
		g, err := h.hub.games.ClosePull(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "all_answer":
		var m answerMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.SubmitAnswer(c.gameID, c.playerID, m.Text)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "all_start_reveal", "all_reveal_next", "all_close":
		if c.role != domain.RoleHost {
			return errors.New("это может только ведущий")
		}
		act := map[string]func(string) (*domain.Game, error){
			"all_start_reveal": h.hub.games.StartReveal,
			"all_reveal_next":  h.hub.games.RevealNext,
			"all_close":        h.hub.games.CloseAll,
		}[msgType]
		g, err := act(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "all_judge":
		if c.role != domain.RoleHost {
			return errors.New("оценивать может только ведущий")
		}
		var m judgeMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.JudgeAnswer(c.gameID, m.Correct)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "casino_close":
		if c.role != domain.RoleHost {
			return errors.New("закрыть казино может только ведущий")
		}
		g, err := h.hub.games.CloseCasino(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "close_question":
		if c.role != domain.RoleHost {
			return errors.New("закрыть вопрос может только ведущий")
		}
		g, err := h.hub.games.CloseQuestion(c.gameID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	case "media_sync":
		if c.role != domain.RoleHost {
			return errors.New("синхронизировать видео может только ведущий")
		}
		var m mediaSyncMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		h.hub.BroadcastMediaSync(c.gameID, m.Playing, m.Time)
		return nil

	case "assign_secret":
		var m assignSecretMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.AssignSecret(c.gameID, m.PlayerID)
		if err != nil {
			return err
		}
		h.hub.Broadcast(g)
		return nil

	default:
		return errUnknownMessageType(msgType)
	}
}

// markDisconnected помечает игрока отключённым, если у него не осталось
// других подключений (при перезагрузке страницы новое может открыться раньше,
// чем закроется старое).
func (h *Handler) markDisconnected(c *Client) {
	if c.playerID == "" || h.hub.HasPlayerConnection(c.gameID, c.playerID) {
		return
	}
	if g, err := h.hub.games.Disconnect(c.gameID, c.playerID); err == nil {
		h.hub.Broadcast(g)
	}
}

// writePump — при ошибке записи или неотвеченном ping закрывает соединение,
// а не просто завершает горутину: иначе readPump мог бы блокироваться на
// чтении сколько угодно, не замечая, что отправка клиенту уже не работает,
// и клиент оставался бы зарегистрированным в Hub как живой навсегда.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case data, ok := <-c.send:
			if !ok {
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

var errAlreadyJoined = errors.New("это подключение уже в игре")

type errUnknownMessageType string

func (e errUnknownMessageType) Error() string { return "unknown message type: " + string(e) }
