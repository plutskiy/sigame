package usecase

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"sigame/internal/domain"
	"sigame/internal/pack"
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
	// ErrQuestionOpen — ведущий выбирает вопрос, пока предыдущий ещё не закрыт.
	ErrQuestionOpen = errors.New("сейчас уже открыт вопрос — дождись, пока он закроется")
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
	// SetScore — ведущий вручную выставляет игроку счёт (исправить ошибку
	// судейства, штраф, бонус).
	SetScore(gameID, playerID string, score int) (*domain.Game, error)
	// SetPaused ставит игру на паузу или снимает её (только после старта).
	SetPaused(gameID string, paused bool) (*domain.Game, error)
	SelectQuestion(gameID string, ref domain.QuestionRef) (*domain.Game, error)
	Buzz(gameID, playerID string) (*domain.Game, error)
	Judge(gameID string, correct bool) (*domain.Game, error)
	// CloseQuestion — ведущий закрывает вопрос «угадай по аудио» после
	// видео-раскрытия (StateQuestionRevealed).
	CloseQuestion(gameID string) (*domain.Game, error)
	// Bid — ставка в вопросе-аукционе: один раз и вслепую, от номинала до
	// очков игрока. Когда все участники сходили, ставки вскрываются.
	Bid(gameID, playerID string, amount int) (*domain.Game, error)
	// PassBid — игрок отказывается от ставки (тоже один раз).
	PassBid(gameID, playerID string) (*domain.Game, error)
	// CloseBidding — ведущий вскрывает ставки, не дожидаясь остальных
	// (например, кто-то отошёл от телефона).
	CloseBidding(gameID string) (*domain.Game, error)
	// AssignSecret — ведущий назначает, кто отвечает на вопрос-секрет.
	// recipientID не может совпадать с тем, чья была очередь выбирать вопрос.
	AssignSecret(gameID, recipientID string) (*domain.Game, error)
	// Emote показывает эмоцию игрока вместо его аватарки на EmoteTTL. Слишком
	// частые эмоции молча отбрасываются — тогда возвращается nil-игра (рассылать нечего).
	Emote(gameID, playerID, emote string) (*domain.Game, error)
	// AcceptCasino / DeclineCasino — игрок (или ведущий за него) решает,
	// играть ли в казино. Отказ открывает вопрос всем как обычный.
	AcceptCasino(gameID, playerID string) (*domain.Game, error)
	DeclineCasino(gameID, playerID string) (*domain.Game, error)
	// SpinCasino крутит автомат. Слишком частые прокрутки молча
	// отбрасываются (nil-игра — рассылать нечего).
	SpinCasino(gameID, playerID string) (*domain.Game, error)
	// CloseCasino — ведущий закрывает казино после исхода: начисляются очки
	// (+CasinoPayout× номинала или −номинал), вопрос уходит с табло.
	CloseCasino(gameID string) (*domain.Game, error)
	// AcceptPull / DeclinePull — игрок (или ведущий за него) решает, листать
	// ли карточки крутки. Отказ открывает вопрос всем как обычный.
	AcceptPull(gameID, playerID string) (*domain.Game, error)
	DeclinePull(gameID, playerID string) (*domain.Game, error)
	// SwipePull: take — забрать открытую карточку, иначе — следующая.
	// Слишком частые свайпы молча отбрасываются (nil-игра).
	SwipePull(gameID, playerID string, take bool) (*domain.Game, error)
	// ClosePull — ведущий закрывает крутку: номинал забранной карточки
	// начисляется игроку, вопрос уходит с табло.
	ClosePull(gameID string) (*domain.Game, error)
	// SubmitAnswer — письменный ответ игрока на вопрос для всех (можно
	// поправить, пока ответы не начали открывать). Когда ответили все — сразу
	// переход к открытию ответов.
	SubmitAnswer(gameID, playerID, text string) (*domain.Game, error)
	// StartReveal — ведущий переходит к открытию ответов, не дожидаясь всех.
	StartReveal(gameID string) (*domain.Game, error)
	// RevealNext — ведущий открывает на табло следующий ответ (предыдущий
	// должен быть уже оценён).
	RevealNext(gameID string) (*domain.Game, error)
	// JudgeAnswer — ведущий оценивает открытый ответ: верно — +номинал.
	JudgeAnswer(gameID string, correct bool) (*domain.Game, error)
	// CloseAll — ведущий закрывает вопрос для всех, когда все ответы оценены.
	CloseAll(gameID string) (*domain.Game, error)
	// IsHostSession сообщает, ведущий ли это браузер (ведёт хотя бы одну игру).
	IsHostSession(sessionID string) bool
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

	now func() time.Time // часы (подменяются в тестах)
	// customEmote — есть ли такая загруженная ведущим реакция (кроме эмодзи).
	customEmote func(emote string) bool
}

// Option настраивает GameUseCase.
type Option func(*gameUseCase)

// WithCustomEmotes разрешает игрокам, кроме встроенных эмодзи, показывать
// эмоции, для которых has возвращает true (реакции, загруженные ведущим).
func WithCustomEmotes(has func(emote string) bool) Option {
	return func(u *gameUseCase) { u.customEmote = has }
}

func NewGameUseCase(packs repository.PackRepository, opts ...Option) GameUseCase {
	u := &gameUseCase{
		packs:       packs,
		games:       make(map[string]*domain.Game),
		codes:       make(map[string]string),
		now:         time.Now,
		customEmote: func(string) bool { return false },
	}
	for _, o := range opts {
		o(u)
	}
	return u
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
	// Отключившегося участника торгов не ждём: если остальные уже сходили —
	// вскрываем ставки.
	if g.State == domain.StateBidding && biddingDone(g, g.Question(*g.Current).Price) {
		u.resolveBidding(g, *g.Current)
	}
	// Так же не ждём отключившегося в вопросе для всех.
	if g.State == domain.StateAllWriting && allSubmitted(g) {
		g.State = domain.StateAllReveal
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

func (u *gameUseCase) Emote(gameID, playerID, emote string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	p, ok := g.Players[playerID]
	if !ok || playerID == g.HostID {
		return nil, fmt.Errorf("unknown player %s", playerID)
	}
	if !slices.Contains(domain.Emotes, emote) && !u.customEmote(emote) {
		return nil, fmt.Errorf("unknown emote %q", emote)
	}
	now := u.now()
	if !p.EmoteAt.IsZero() && now.Sub(p.EmoteAt) < domain.EmoteCooldown {
		return nil, nil
	}
	p.Emote, p.EmoteAt = emote, now
	p.EmoteSeq++
	return g, nil
}

// casinoActor проверяет, что действие в казино делает сам игрок казино или
// ведущий (за игрока, если у того сел телефон).
func casinoActor(g *domain.Game, playerID string) error {
	if g.Casino == nil || (playerID != g.Casino.PlayerID && playerID != g.HostID) {
		return fmt.Errorf("player %s is not playing the casino", playerID)
	}
	return nil
}

func (u *gameUseCase) AcceptCasino(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateCasinoOffer {
		return nil, fmt.Errorf("game %s is not offering a casino", gameID)
	}
	if err := casinoActor(g, playerID); err != nil {
		return nil, err
	}
	g.State = domain.StateCasino
	return g, nil
}

func (u *gameUseCase) DeclineCasino(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateCasinoOffer {
		return nil, fmt.Errorf("game %s is not offering a casino", gameID)
	}
	if err := casinoActor(g, playerID); err != nil {
		return nil, err
	}
	g.Casino = nil
	g.State = domain.StateQuestionShown
	return g, nil
}

func (u *gameUseCase) SpinCasino(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateCasino {
		return nil, fmt.Errorf("game %s is not playing a casino", gameID)
	}
	if err := casinoActor(g, playerID); err != nil {
		return nil, err
	}
	c := g.Casino
	if c.Done {
		return nil, fmt.Errorf("casino is over")
	}
	now := u.now()
	if !c.LastSpinAt.IsZero() && now.Sub(c.LastSpinAt) < domain.CasinoSpinGap {
		return nil, nil
	}

	var spin [domain.CasinoReels]int
	same := true
	for i := range spin {
		spin[i] = randomInt(domain.CasinoSymbols)
		same = same && spin[i] == spin[0]
	}
	c.Spins = append(c.Spins, spin)
	c.LastSpinAt = now
	c.Won = same
	c.Done = same || len(c.Spins) >= domain.CasinoSpins
	return g, nil
}

func (u *gameUseCase) CloseCasino(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateCasino || g.Casino == nil || !g.Casino.Done {
		return nil, fmt.Errorf("game %s has no finished casino", gameID)
	}
	q := g.Question(*g.Current)
	if p := g.Players[g.Casino.PlayerID]; p != nil {
		if g.Casino.Won {
			p.Score += domain.CasinoPayout * q.Price
		} else {
			p.Score -= q.Price
		}
	}
	u.closeQuestion(g, *g.Current)
	return g, nil
}

// pullActor — действие в крутке делает сам игрок или ведущий за него.
func pullActor(g *domain.Game, playerID string) error {
	if g.Pull == nil || (playerID != g.Pull.PlayerID && playerID != g.HostID) {
		return fmt.Errorf("player %s is not playing the pull", playerID)
	}
	return nil
}

// dealPull раскладывает карточки: каждый персонаж по разу в случайном
// порядке, номиналы — случайные от PullMinPoints до 2× цены с шагом PullStep.
func dealPull(price int) []domain.PullCard {
	max := 2 * price
	if max < domain.PullMinPoints {
		max = domain.PullMinPoints
	}
	steps := (max-domain.PullMinPoints)/domain.PullStep + 1
	order := []int{0, 1, 2}
	for i := len(order) - 1; i > 0; i-- {
		j := randomInt(i + 1)
		order[i], order[j] = order[j], order[i]
	}
	cards := make([]domain.PullCard, domain.PullCards)
	for i := range cards {
		cards[i] = domain.PullCard{
			Character: order[i%len(order)],
			Points:    domain.PullMinPoints + randomInt(steps)*domain.PullStep,
		}
	}
	return cards
}

func (u *gameUseCase) AcceptPull(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StatePullOffer {
		return nil, fmt.Errorf("game %s is not offering a pull", gameID)
	}
	if err := pullActor(g, playerID); err != nil {
		return nil, err
	}
	g.Pull.Cards = dealPull(g.Question(*g.Current).Price)
	g.Pull.LastSwipeAt = u.now()
	g.State = domain.StatePull
	return g, nil
}

func (u *gameUseCase) DeclinePull(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StatePullOffer {
		return nil, fmt.Errorf("game %s is not offering a pull", gameID)
	}
	if err := pullActor(g, playerID); err != nil {
		return nil, err
	}
	g.Pull = nil
	g.State = domain.StateQuestionShown
	return g, nil
}

func (u *gameUseCase) SwipePull(gameID, playerID string, take bool) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StatePull {
		return nil, fmt.Errorf("game %s is not playing a pull", gameID)
	}
	if err := pullActor(g, playerID); err != nil {
		return nil, err
	}
	p := g.Pull
	if p.Taken {
		return nil, errors.New("карточка уже забрана")
	}
	now := u.now()
	if now.Sub(p.LastSwipeAt) < domain.PullSwipeGap {
		return nil, nil
	}
	if !take && p.Index >= len(p.Cards)-1 {
		return nil, errors.New("это последняя карточка — её нужно забрать")
	}
	p.LastSwipeAt = now
	if take {
		p.Taken = true
	} else {
		p.Index++
	}
	return g, nil
}

func (u *gameUseCase) ClosePull(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StatePull || g.Pull == nil || !g.Pull.Taken {
		return nil, fmt.Errorf("game %s has no taken pull card", gameID)
	}
	if p := g.Players[g.Pull.PlayerID]; p != nil {
		p.Score += g.Pull.Cards[g.Pull.Index].Points
	}
	u.closeQuestion(g, *g.Current)
	return g, nil
}

func (u *gameUseCase) allLocked(gameID string, state domain.GameState) (*domain.Game, error) {
	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != state || g.All == nil {
		return nil, fmt.Errorf("game %s is not in %s", gameID, state)
	}
	return g, nil
}

func (u *gameUseCase) SubmitAnswer(gameID, playerID, text string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.allLocked(gameID, domain.StateAllWriting)
	if err != nil {
		return nil, err
	}
	a := g.All.Answers[playerID]
	if a == nil {
		return nil, errors.New("ты не участвуешь в этом вопросе")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("напиши ответ")
	}
	if utf8.RuneCountInString(text) > domain.AllAnswerMaxLen {
		text = string([]rune(text)[:domain.AllAnswerMaxLen])
	}
	a.Text, a.Submitted = text, true
	if allSubmitted(g) {
		g.State = domain.StateAllReveal
	}
	return g, nil
}

// allSubmitted — ответили все участники, кто на связи (отключившихся не ждём).
func allSubmitted(g *domain.Game) bool {
	for _, id := range g.All.Order {
		if !g.All.Answers[id].Submitted && g.Players[id].Connected {
			return false
		}
	}
	return true
}

func (u *gameUseCase) StartReveal(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.allLocked(gameID, domain.StateAllWriting)
	if err != nil {
		return nil, err
	}
	g.State = domain.StateAllReveal
	return g, nil
}

func (u *gameUseCase) RevealNext(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.allLocked(gameID, domain.StateAllReveal)
	if err != nil {
		return nil, err
	}
	all := g.All
	if all.Revealed >= len(all.Order) {
		return nil, errors.New("все ответы уже открыты")
	}
	if all.Revealed > 0 && !all.Answers[all.Order[all.Revealed-1]].Judged {
		return nil, errors.New("сначала оцени открытый ответ")
	}
	all.Revealed++
	return g, nil
}

func (u *gameUseCase) JudgeAnswer(gameID string, correct bool) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.allLocked(gameID, domain.StateAllReveal)
	if err != nil {
		return nil, err
	}
	all := g.All
	if all.Revealed == 0 {
		return nil, errors.New("сначала открой ответ")
	}
	id := all.Order[all.Revealed-1]
	a := all.Answers[id]
	if a.Judged {
		return nil, errors.New("этот ответ уже оценён")
	}
	a.Judged, a.Correct = true, correct
	if correct {
		if p := g.Players[id]; p != nil {
			p.Score += g.Question(*g.Current).Price
		}
	}
	return g, nil
}

func (u *gameUseCase) CloseAll(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.allLocked(gameID, domain.StateAllReveal)
	if err != nil {
		return nil, err
	}
	for _, id := range g.All.Order {
		if !g.All.Answers[id].Judged {
			return nil, errors.New("ещё не все ответы оценены")
		}
	}
	u.closeQuestion(g, *g.Current)
	return g, nil
}

func (u *gameUseCase) IsHostSession(sessionID string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if sessionID == "" {
		return false
	}
	for _, g := range u.games {
		if g.Players[g.HostID].SessionID == sessionID {
			return true
		}
	}
	return false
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

// ScoreLimit — допустимый по модулю счёт при ручной правке.
const ScoreLimit = 1_000_000

func (u *gameUseCase) SetScore(gameID, playerID string, score int) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	p := g.Players[playerID]
	if p == nil || playerID == g.HostID {
		return nil, fmt.Errorf("unknown player %s", playerID)
	}
	if score > ScoreLimit || score < -ScoreLimit {
		return nil, fmt.Errorf("счёт должен быть от %d до %d", -ScoreLimit, ScoreLimit)
	}
	p.Score = score
	return g, nil
}

func (u *gameUseCase) SetPaused(gameID string, paused bool) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if paused && (g.State == domain.StateLobby || g.State == domain.StateFinished) {
		return nil, fmt.Errorf("пауза доступна только во время игры")
	}
	g.Paused = paused
	return g, nil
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
	g.CurrentPickerID = firstPicker(g)
	return g, nil
}

// firstPicker выбирает, кто выбирает вопрос первым: первый игрок (не
// ведущий) в том же детерминированном порядке (имя, затем ID), в котором
// игроки показаны в GameView — чтобы подсветка очереди совпадала с тем, кого
// увидит ведущий первым в списке.
func firstPicker(g *domain.Game) string {
	var best *domain.Player
	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		if best == nil || p.Name < best.Name || (p.Name == best.Name && p.ID < best.ID) {
			best = p
		}
	}
	if best == nil {
		return ""
	}
	return best.ID
}

func (u *gameUseCase) SelectQuestion(gameID string, ref domain.QuestionRef) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateRoundBoard {
		// Повторный клик по уже открытому вопросу (двойной клик, клик во время
		// анимации на табло) — не ошибка, просто ничего не меняем.
		if g.Current != nil && *g.Current == ref {
			return g, nil
		}
		return nil, ErrQuestionOpen
	}
	if g.Asked[ref] {
		return nil, fmt.Errorf("question %+v already asked", ref)
	}
	q := g.Question(ref)
	if q == nil {
		return nil, fmt.Errorf("invalid question ref %+v", ref)
	}

	g.Current = &ref
	g.LockedOut = make(map[string]bool)
	g.AnsweringPlayerID = ""

	switch q.Type {
	case pack.QuestionStake:
		g.Bids = make(map[string]int)
		g.BidOrder = nil
		g.PassedBidders = make(map[string]bool)
		g.WinningBid = 0
		g.Auction = nil
		g.State = domain.StateBidding
		if biddingDone(g, q.Price) { // ставить некому
			u.resolveBidding(g, ref)
		}
	case pack.QuestionSecret:
		g.State = domain.StateSecretPicking
	case pack.QuestionCasino:
		// Предложить некому (никто ещё не брал вопрос и игроков нет) — обычный вопрос.
		if g.Players[g.CurrentPickerID] == nil || g.CurrentPickerID == g.HostID {
			g.State = domain.StateQuestionShown
			break
		}
		g.Casino = &domain.Casino{PlayerID: g.CurrentPickerID}
		g.State = domain.StateCasinoOffer
	case pack.QuestionPull:
		if g.Players[g.CurrentPickerID] == nil || g.CurrentPickerID == g.HostID {
			g.State = domain.StateQuestionShown
			break
		}
		g.Pull = &domain.Pull{PlayerID: g.CurrentPickerID}
		g.State = domain.StatePullOffer
	case pack.QuestionAll:
		// Отвечают все, кто сейчас в игре, — в том же порядке, что карточки на табло.
		all := &domain.AllRound{Answers: make(map[string]*domain.AllAnswer)}
		for id, p := range g.Players {
			if id != g.HostID && p.Connected {
				all.Order = append(all.Order, id)
				all.Answers[id] = &domain.AllAnswer{}
			}
		}
		sort.Slice(all.Order, func(i, j int) bool {
			a, b := g.Players[all.Order[i]], g.Players[all.Order[j]]
			return a.Name < b.Name || (a.Name == b.Name && a.ID < b.ID)
		})
		g.All = all
		g.State = domain.StateAllWriting
	default:
		g.State = domain.StateQuestionShown
	}
	return g, nil
}

// eligibleBidders — игроки (кроме ведущего), у которых очков хватает на
// номинал вопроса-аукциона.
func eligibleBidders(g *domain.Game, price int) []string {
	var ids []string
	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		if p.Score >= price {
			ids = append(ids, id)
		}
	}
	return ids
}

// biddingDone сообщает, сделали ли ход (ставку или пас) все участники
// аукциона, кто сейчас на связи: отключившихся не ждём.
func biddingDone(g *domain.Game, price int) bool {
	for _, id := range eligibleBidders(g, price) {
		_, bid := g.Bids[id]
		if !bid && !g.PassedBidders[id] && g.Players[id].Connected {
			return false
		}
	}
	return true
}

// resolveBidding вскрывает ставки: отвечает тот, кто поставил больше всех
// (при равных — кто поставил раньше); если ставок не было вообще, отвечает
// тот, чья была очередь выбирать вопрос, за номинал. Итог сохраняется в
// g.Auction, чтобы табло показало, кто сделал самую большую ставку.
func (u *gameUseCase) resolveBidding(g *domain.Game, ref domain.QuestionRef) {
	q := g.Question(ref)

	maxBid, winner := 0, ""
	for _, id := range g.BidOrder {
		if amount := g.Bids[id]; amount > maxBid {
			maxBid, winner = amount, id
		}
	}
	noBids := winner == ""
	if noBids {
		winner = g.CurrentPickerID
		maxBid = q.Price
	}
	if g.Players[winner] == nil {
		// Отвечать некому (игру начали без игроков) — иначе Judge
		// разыменовал бы пустого игрока и уронил сервер.
		u.closeQuestion(g, ref)
		return
	}

	g.Auction = &domain.Auction{WinnerID: winner, Amount: maxBid, NoBids: noBids, Bids: g.Bids, Passed: g.PassedBidders}
	g.WinningBid = maxBid
	g.AnsweringPlayerID = winner
	g.Bids = make(map[string]int)
	g.BidOrder = nil
	g.PassedBidders = make(map[string]bool)
	g.State = domain.StateAnswering
}

func (u *gameUseCase) Buzz(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State == domain.StateAnswering && g.Buzz != nil {
		// Кто-то уже отвечает — запоминаем опоздавшего и на сколько.
		recordLateBuzz(g, playerID, u.now())
		return g, nil
	}
	if g.State != domain.StateQuestionShown {
		// Вопрос не открыт — игнорируем лишние нажатия.
		return g, nil
	}
	if g.LockedOut[playerID] {
		return g, nil
	}
	if _, ok := g.Players[playerID]; !ok {
		return nil, fmt.Errorf("unknown player %s", playerID)
	}

	g.AnsweringPlayerID = playerID
	g.Buzz = &domain.BuzzRace{WinnerID: playerID, At: u.now(), Late: map[string]bool{}}
	g.State = domain.StateAnswering
	return g, nil
}

// recordLateBuzz отмечает опоздавшее нажатие: не победителя, не выбывших и только в пределах BuzzLateWindow.
func recordLateBuzz(g *domain.Game, playerID string, now time.Time) {
	b := g.Buzz
	if playerID == b.WinnerID || g.LockedOut[playerID] || g.Players[playerID] == nil {
		return
	}
	if now.Sub(b.At) > domain.BuzzLateWindow {
		return
	}
	b.Late[playerID] = true
}

func (u *gameUseCase) Bid(gameID, playerID string, amount int) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, q, err := u.bidderTurnLocked(gameID, playerID)
	if err != nil {
		return nil, err
	}
	player := g.Players[playerID]
	if amount < q.Price || amount > player.Score {
		return nil, fmt.Errorf("ставка должна быть от %d до %d", q.Price, player.Score)
	}
	g.Bids[playerID] = amount
	g.BidOrder = append(g.BidOrder, playerID)
	if biddingDone(g, q.Price) {
		u.resolveBidding(g, *g.Current)
	}
	return g, nil
}

func (u *gameUseCase) PassBid(gameID, playerID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, q, err := u.bidderTurnLocked(gameID, playerID)
	if err != nil {
		return nil, err
	}
	g.PassedBidders[playerID] = true
	if biddingDone(g, q.Price) {
		u.resolveBidding(g, *g.Current)
	}
	return g, nil
}

// bidderTurnLocked проверяет, что игрок может сходить в аукционе: торги
// идут, очков хватает на номинал и он ещё не ставил и не пасовал.
func (u *gameUseCase) bidderTurnLocked(gameID, playerID string) (*domain.Game, *pack.Question, error) {
	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, nil, err
	}
	if g.State != domain.StateBidding {
		return nil, nil, fmt.Errorf("game %s is not bidding", gameID)
	}
	player, ok := g.Players[playerID]
	if !ok || playerID == g.HostID {
		return nil, nil, fmt.Errorf("unknown player %s", playerID)
	}
	q := g.Question(*g.Current)
	if player.Score < q.Price {
		return nil, nil, errors.New("не хватает очков на номинал этого вопроса")
	}
	if _, bid := g.Bids[playerID]; bid || g.PassedBidders[playerID] {
		return nil, nil, errors.New("ты уже сделал ход в этих торгах")
	}
	return g, q, nil
}

func (u *gameUseCase) CloseBidding(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateBidding {
		return nil, fmt.Errorf("game %s is not bidding", gameID)
	}
	u.resolveBidding(g, *g.Current)
	return g, nil
}

func (u *gameUseCase) AssignSecret(gameID, recipientID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateSecretPicking {
		return nil, fmt.Errorf("game %s is not picking a secret recipient", gameID)
	}
	if _, ok := g.Players[recipientID]; !ok || recipientID == g.HostID {
		return nil, fmt.Errorf("unknown player %s", recipientID)
	}
	if recipientID == g.CurrentPickerID {
		return nil, fmt.Errorf("player %s picked this question and can't answer it", recipientID)
	}

	g.AnsweringPlayerID = recipientID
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

	amount := q.Price
	if q.Type == pack.QuestionStake {
		amount = g.WinningBid
	}
	// «Угадай по аудио» — вопрос с двойными очками: вдвое больше и при верном
	// ответе, и при ошибке.
	if q.Type == pack.QuestionAudioGuess {
		amount *= 2
	}

	if correct {
		player.Score += amount
		bumpStreak(g, player)
		g.CurrentPickerID = player.ID
		if q.Type == pack.QuestionAudioGuess {
			g.State = domain.StateQuestionRevealed
			return g, nil
		}
		u.closeQuestion(g, ref)
		return g, nil
	}

	player.Score -= amount
	player.Streak = 0

	// Вопросы-аукционы и секреты назначают одного конкретного отвечающего —
	// при неверном ответе выстрел один, другим шанс не передаётся.
	if q.Type == pack.QuestionStake || q.Type == pack.QuestionSecret {
		u.closeQuestion(g, ref)
		return g, nil
	}

	g.LockedOut[player.ID] = true
	g.AnsweringPlayerID = ""
	g.Buzz = nil

	if u.allPlayersLockedOut(g) {
		if q.Type == pack.QuestionAudioGuess {
			g.State = domain.StateQuestionRevealed
		} else {
			u.closeQuestion(g, ref)
		}
	} else {
		g.State = domain.StateQuestionShown
	}
	return g, nil
}

// CloseQuestion — ведущий закрывает вопрос «угадай по аудио» после того, как
// досмотрел видео-раскрытие (StateQuestionRevealed).
func (u *gameUseCase) CloseQuestion(gameID string) (*domain.Game, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	g, err := u.findByIDLocked(gameID)
	if err != nil {
		return nil, err
	}
	if g.State != domain.StateQuestionRevealed {
		return nil, fmt.Errorf("game %s question is not revealed", gameID)
	}
	u.closeQuestion(g, *g.Current)
	return g, nil
}

// closeQuestion помечает вопрос сыгранным и возвращает игру на табло
// (или завершает раунд/игру, если вопросов больше не осталось).
func (u *gameUseCase) closeQuestion(g *domain.Game, ref domain.QuestionRef) {
	g.Asked[ref] = true
	g.Auction = nil
	g.Casino = nil
	g.Pull = nil
	g.All = nil
	g.Current = nil
	g.AnsweringPlayerID = ""
	g.Buzz = nil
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

// bumpStreak продлевает серию верных ответов winner и обрывает её у всех
// остальных: «подряд» — значит, никто другой между его ответами вопрос не взял.
func bumpStreak(g *domain.Game, winner *domain.Player) {
	for _, p := range g.Players {
		if p != winner {
			p.Streak = 0
		}
	}
	winner.Streak++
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
