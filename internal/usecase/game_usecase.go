package usecase

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"sigame/internal/domain"
	"sigame/internal/repository"
)

var (
	ErrNotFound     = fmt.Errorf("game not found")
	ErrNotHost      = errors.New("эта игра создана на другом устройстве")
	ErrHostAsPlayer = errors.New("ведущий не может войти в свою игру игроком")
	ErrEmptyName    = errors.New("введи имя")
	ErrNoSession    = errors.New("нет сессии: включи cookies в браузере")
	// ErrNoGame — к «текущей игре» (пустой код) подключаются раньше, чем
	// ведущий её создал. Клиенты по этому тексту ждут и пробуют снова.
	ErrNoGame = errors.New("ведущий ещё не создал игру")
)

// MaxNameLength — максимальная длина имени игрока в символах.
const MaxNameLength = 24

// GameUseCase — бизнес-логика игровой сессии: создание игры, подключение
// ролей, выбор вопроса, buzz и судейство. Детали транспорта (ws/http) сюда
// не просачиваются; каждый метод возвращает актуальный снимок игры, который
// вызывающий слой (ws handler) рассылает всем подключённым клиентам.
type GameUseCase interface {
	// CreateGame создаёт игру; sessionID — сессия ведущего, только с неё
	// потом можно снова зайти ведущим в эту игру.
	CreateGame(packID, sessionID string) (*domain.Game, error)
	// JoinGame подключает ведущего, игрока или табло. Игрок с той же сессией
	// не создаётся заново — возвращается уже существующий (переподключение).
	// Пустой code — текущая (последняя созданная) игра: при локальной игре
	// код не нужен, все сразу попадают в лобби.
	JoinGame(code string, role domain.Role, playerName, sessionID string) (*domain.Player, *domain.Game, error)
	// Disconnect помечает игрока отключённым (закрыл вкладку, пропала сеть).
	Disconnect(gameID, playerID string) (*domain.Game, error)
	// SetAvatar ставит аватарку всем игрокам сессии во всех играх и
	// возвращает изменённые игры, чтобы разослать им новое состояние.
	SetAvatar(sessionID, avatarURL string) []*domain.Game
	StartGame(gameID string) (*domain.Game, error)
	SelectQuestion(gameID string, ref domain.QuestionRef) (*domain.Game, error)
	Buzz(gameID, playerID string) (*domain.Game, error)
	Judge(gameID string, correct bool) (*domain.Game, error)
	// Read вызывает fn с игрой под тем же мьютексом, под которым её меняют
	// остальные методы: так снимки для рассылки не читают игру посреди изменения.
	Read(gameID string, fn func(g *domain.Game)) error
}

type gameUseCase struct {
	packs repository.PackRepository

	mu      sync.Mutex
	games   map[string]*domain.Game // gameID -> Game
	codes   map[string]string       // code -> gameID
	current string                  // ID последней созданной игры
}

func NewGameUseCase(packs repository.PackRepository) GameUseCase {
	return &gameUseCase{
		packs: packs,
		games: make(map[string]*domain.Game),
		codes: make(map[string]string),
	}
}

func (u *gameUseCase) CreateGame(packID, sessionID string) (*domain.Game, error) {
	if sessionID == "" {
		return nil, ErrNoSession
	}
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
	g.Players[hostID] = &domain.Player{ID: hostID, Name: "Ведущий", Connected: true, SessionID: sessionID}

	u.games[id] = g
	u.codes[code] = id
	u.current = id

	return g, nil
}

func (u *gameUseCase) JoinGame(code string, role domain.Role, playerName, sessionID string) (*domain.Player, *domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByCodeLocked(code)
	if err != nil {
		return nil, nil, err
	}

	switch role {
	case domain.RoleHost:
		host := g.Players[g.HostID]
		if sessionID == "" || host.SessionID != sessionID {
			return nil, nil, ErrNotHost
		}
		host.Connected = true
		return host, g, nil
	case domain.RoleDisplay:
		// Табло не регистрируется как игрок, просто смотрит на игру.
		return nil, g, nil
	case domain.RolePlayer:
		if sessionID == "" {
			return nil, nil, ErrNoSession
		}
		if g.Players[g.HostID].SessionID == sessionID {
			return nil, nil, ErrHostAsPlayer
		}
		name := normalizeName(playerName)

		// Одно устройство — один игрок: повторный вход возвращает того же
		// игрока с его очками, а не создаёт нового.
		for id, p := range g.Players {
			if id != g.HostID && p.SessionID == sessionID {
				p.Connected = true
				if name != "" {
					p.Name = name
				}
				return p, g, nil
			}
		}

		if name == "" {
			return nil, nil, ErrEmptyName
		}
		p := &domain.Player{
			ID: randomID(16), Name: name, Connected: true, SessionID: sessionID,
			Color: (len(g.Players) - 1) % domain.PlayerColors, // минус ведущий
		}
		g.Players[p.ID] = p
		return p, g, nil
	default:
		return nil, nil, fmt.Errorf("unknown role %q", role)
	}
}

func (u *gameUseCase) Disconnect(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if p, ok := g.Players[playerID]; ok {
		p.Connected = false
	}
	return g, nil
}

func (u *gameUseCase) SetAvatar(sessionID, avatarURL string) []*domain.Game {
	u.mu.Lock()
	defer u.mu.Unlock()

	var changed []*domain.Game
	for _, g := range u.games {
		for id, p := range g.Players {
			if id != g.HostID && p.SessionID == sessionID {
				p.AvatarURL = avatarURL
				changed = append(changed, g)
			}
		}
	}
	return changed
}

func (u *gameUseCase) Read(gameID string, fn func(g *domain.Game)) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return err
	}
	fn(g)
	return nil
}

// normalizeName обрезает пробелы и слишком длинные имена.
func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > MaxNameLength {
		name = string([]rune(name)[:MaxNameLength])
	}
	return name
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
	if code == "" {
		if u.current == "" {
			return nil, ErrNoGame
		}
		return u.findByIDLocked(u.current)
	}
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
