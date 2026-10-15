package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	"sigame/internal/domain"
)

var upgrader = websocket.Upgrader{
	// Локальный сервер для игры в одной сети — любой источник допустим.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Handler отдаёт HTTP-хендлер для апгрейда соединения до WebSocket.
// Привязка к конкретной игре и роли происходит первым сообщением клиента
// (create_game или join), а не параметрами URL.
type Handler struct {
	hub *Hub
}

func NewHandler(hub *Hub) *Handler {
	return &Handler{hub: hub}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}

	c := &Client{conn: conn, send: make(chan []byte, 16)}
	go c.writePump()
	h.readPump(c)
}

func (h *Handler) readPump(c *Client) {
	defer func() {
		if c.gameID != "" {
			h.hub.Unregister(c)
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

func (h *Handler) handle(c *Client, msgType string, raw []byte) error {
	switch msgType {
	case "create_game":
		var m createGameMsg
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		g, err := h.hub.games.CreateGame(m.Pack)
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
		player, g, err := h.hub.games.JoinGame(m.Code, domain.Role(m.Role), m.Name)
		if err != nil {
			return err
		}
		c.gameID = g.ID
		c.role = domain.Role(m.Role)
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

	default:
		return errUnknownMessageType(msgType)
	}
}

func (c *Client) writePump() {
	for data := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
			return
		}
	}
}

type errUnknownMessageType string

func (e errUnknownMessageType) Error() string { return "unknown message type: " + string(e) }
