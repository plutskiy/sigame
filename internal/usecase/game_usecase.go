package usecase

import (
	"crypto/rand"
	"fmt"
	"sync"

	"sigame/internal/domain"
	"sigame/internal/repository"
)

var ErrNotFound = fmt.Errorf("game not found")

// GameUseCase — бизнес-логика игровой сессии: создание игры, подключение
// ролей, выбор вопроса, buzz и судейство. Детали транспорта (ws/http) сюда
// не просачиваются; каждый метод возвращает актуальный снимок игры, который
// вызывающий слой (ws handler) рассылает всем подключённым клиентам.
type GameUseCase interface {
	CreateGame(packID string) (*domain.Game, error)
	JoinGame(code string, role domain.Role, playerName string) (*domain.Player, *domain.Game, error)
	StartGame(gameID string) (*domain.Game, error)
	SelectQuestion(gameID string, ref domain.QuestionRef) (*domain.Game, error)
	Buzz(gameID, playerID string) (*domain.Game, error)
	Judge(gameID string, correct bool) (*domain.Game, error)
}

type gameUseCase struct {
	packs repository.PackRepository

	mu    sync.Mutex
	games map[string]*domain.Game // gameID -> Game
	codes map[string]string       // code -> gameID
}

func NewGameUseCase(packs repository.PackRepository) GameUseCase {
	return &gameUseCase{
		packs: packs,
		games: make(map[string]*domain.Game),
		codes: make(map[string]string),
	}
}

func (u *gameUseCase) CreateGame(packID string) (*domain.Game, error) {
	p, err := u.packs.Load(packID)
	if err != nil {
		return nil, fmt.Errorf("load pack: %w", err)
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	id := randomID(16)
	code := u.generateCode()
	hostID := randomID(16)

	g := domain.NewGame(id, code, packID, p, hostID)
	g.Players[hostID] = &domain.Player{ID: hostID, Name: "Ведущий", Connected: true}

	u.games[id] = g
	u.codes[code] = id

	return g, nil
}

func (u *gameUseCase) JoinGame(code string, role domain.Role, playerName string) (*domain.Player, *domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByCodeLocked(code)
	if err != nil {
		return nil, nil, err
	}

	switch role {
	case domain.RoleHost:
		host := g.Players[g.HostID]
		host.Connected = true
		return host, g, nil
	case domain.RoleDisplay:
		// Табло не регистрируется как игрок, просто смотрит на игру.
		return nil, g, nil
	case domain.RolePlayer:
		p := &domain.Player{ID: randomID(16), Name: playerName, Connected: true}
		g.Players[p.ID] = p
		return p, g, nil
	default:
		return nil, nil, fmt.Errorf("unknown role %q", role)
	}
}

func (u *gameUseCase) StartGame(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateLobby {
		return nil, fmt.Errorf("game %s is not in lobby", gameID)
	}

	g.CurrentRound = 0
	g.State = domain.StateRoundBoard
	return g, nil
}

func (u *gameUseCase) SelectQuestion(gameID string, ref domain.QuestionRef) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateRoundBoard {
		return nil, fmt.Errorf("game %s is not showing round board", gameID)
	}
	if g.Asked[ref] {
		return nil, fmt.Errorf("question %+v already asked", ref)
	}
	if g.Question(ref) == nil {
		return nil, fmt.Errorf("invalid question ref %+v", ref)
	}

	g.Current = &ref
	g.LockedOut = make(map[string]bool)
	g.AnsweringPlayerID = ""
	g.State = domain.StateQuestionShown
	return g, nil
}

func (u *gameUseCase) Buzz(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateQuestionShown {
		// Кто-то уже отвечает или вопрос не открыт — игнорируем лишние нажатия.
		return g, nil
	}
	if g.LockedOut[playerID] {
		return g, nil
	}
	if _, ok := g.Players[playerID]; !ok {
		return nil, fmt.Errorf("unknown player %s", playerID)
	}

	g.AnsweringPlayerID = playerID
	g.State = domain.StateAnswering
	return g, nil
}

func (u *gameUseCase) Judge(gameID string, correct bool) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateAnswering {
		return nil, fmt.Errorf("game %s is not waiting for judgement", gameID)
	}

	ref := *g.Current
	q := g.Question(ref)
	player := g.Players[g.AnsweringPlayerID]

	if correct {
		player.Score += q.Price
		u.closeQuestion(g, ref)
		return g, nil
	}

	player.Score -= q.Price
	g.LockedOut[player.ID] = true
	g.AnsweringPlayerID = ""

	if u.allPlayersLockedOut(g) {
		u.closeQuestion(g, ref)
	} else {
		g.State = domain.StateQuestionShown
	}
	return g, nil
}

// closeQuestion помечает вопрос сыгранным и возвращает игру на табло
// (или завершает раунд/игру, если вопросов больше не осталось).
func (u *gameUseCase) closeQuestion(g *domain.Game, ref domain.QuestionRef) {
	g.Asked[ref] = true
	g.Current = nil
	g.AnsweringPlayerID = ""
	g.LockedOut = make(map[string]bool)
	g.State = domain.StateRoundBoard

	if !g.RoundFinished() {
		return
	}
	if g.CurrentRound+1 < len(g.Pack.Rounds) {
		g.CurrentRound++
		return
	}
	g.State = domain.StateFinished
}

func (u *gameUseCase) allPlayersLockedOut(g *domain.Game) bool {
	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		if !g.LockedOut[id] && p.Connected {
			return false
		}
	}
	return true
}

func (u *gameUseCase) findByIDLocked(gameID string) (*domain.Game, error) {
	g, ok := u.games[gameID]
	if !ok {
		return nil, ErrNotFound
	}
	return g, nil
}

func (u *gameUseCase) findByCodeLocked(code string) (*domain.Game, error) {
	id, ok := u.codes[code]
	if !ok {
		return nil, ErrNotFound
	}
	return u.findByIDLocked(id)
}

func (u *gameUseCase) generateCode() string {
	for {
		code := fmt.Sprintf("%04d", randomInt(10000))
		if _, exists := u.codes[code]; !exists {
			return code
		}
	}
}

func randomID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func randomInt(max int) int {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	v := int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])
	if v < 0 {
		v = -v
	}
	return v % max
}
