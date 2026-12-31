package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"

	"sigame/internal/domain"
	"sigame/internal/usecase"
)

// Client — одно подключение (игрок, ведущий или табло) по WebSocket.
type Client struct {
	conn *websocket.Conn
	send chan []byte

	gameID    string
	role      domain.Role
	playerID  string
	sessionID string
}

// Hub держит все активные подключения по играм и рассылает им
// персональные снимки состояния после каждого действия.
type Hub struct {
	games usecase.GameUseCase

	mu      sync.Mutex
	clients map[string]map[*Client]bool // gameID -> clients
}

func NewHub(games usecase.GameUseCase) *Hub {
	return &Hub{
		games:   games,
		clients: make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.clients[c.gameID] == nil {
		h.clients[c.gameID] = make(map[*Client]bool)
	}
	h.clients[c.gameID][c] = true
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients[c.gameID], c)
	close(c.send)
}

// HasPlayerConnection сообщает, есть ли у игрока ещё открытое подключение
// к игре (например, он перезагрузил страницу и новое соединение уже открыто).
func (h *Hub) HasPlayerConnection(gameID, playerID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[gameID] {
		if c.playerID == playerID {
			return true
		}
	}
	return false
}

// Broadcast строит и отправляет персональный снимок игры g каждому
// клиенту, подключённому к этой игре. Снимки строятся под блокировкой
// usecase (games.Read), а отправляются уже после неё.
func (h *Hub) Broadcast(g *domain.Game) {
	h.mu.Lock()
	clients := make([]*Client, 0, len(h.clients[g.ID]))
	for c := range h.clients[g.ID] {
		clients = append(clients, c)
	}
	h.mu.Unlock()

	payloads := make([][]byte, len(clients))
	err := h.games.Read(g.ID, func(g *domain.Game) {
		for i, c := range clients {
			view := BuildView(g, c.role, c.playerID)
			data, err := json.Marshal(stateMsg{Type: "state", Game: view})
			if err != nil {
				log.Printf("marshal state for client: %v", err)
				continue
			}
			payloads[i] = data
		}
	})
	if err != nil {
		log.Printf("broadcast: %v", err)
		return
	}

	for i, c := range clients {
		if payloads[i] == nil {
			continue
		}
		select {
		case c.send <- payloads[i]:
		default:
			log.Printf("client send buffer full, dropping state update")
		}
	}
}

// BroadcastMediaSync передаёт табло текущее положение видео/аудио вопроса
// у ведущего (играет/на паузе и секунда), минуя снимок игры — это сугубо
// событие плеера, а не изменение состояния игры.
func (h *Hub) BroadcastMediaSync(gameID string, playing bool, timeSec float64) {
	data, err := json.Marshal(mediaSyncOutMsg{Type: "media_sync", Playing: playing, Time: timeSec})
	if err != nil {
		log.Printf("marshal media sync: %v", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[gameID] {
		if c.role != domain.RoleDisplay {
			continue
		}
		select {
		case c.send <- data:
		default:
		}
	}
}

// NotifyAll шлёт всем подключённым клиентам всех игр короткое сообщение
// {"type": msgType} — например, что список реакций изменился.
func (h *Hub) NotifyAll(msgType string) {
	data, _ := json.Marshal(map[string]string{"type": msgType})
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, clients := range h.clients {
		for c := range clients {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

func (h *Hub) sendError(c *Client, message string) {
	data, _ := json.Marshal(errorMsg{Type: "error", Message: message})
	select {
	case c.send <- data:
	default:
	}
}
