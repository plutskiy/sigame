package domain

import (
	"time"

	"sigame/internal/pack"
)

// Emotes — эмоции, которые игрок может показать вместо аватарки (как реакции
// в видеозвонке). Сервер принимает только их.
var Emotes = []string{"😂", "😱", "🔥", "👏", "🤔", "😭", "💀", "🎃", "👻", "❤️"}

const (
	// EmoteTTL — сколько эмоция видна вместо аватарки.
	EmoteTTL = 4 * time.Second
	// EmoteCooldown — не чаще одной эмоции за это время от игрока, чтобы
	// нельзя было завалить всех рассылками.
	EmoteCooldown = 1200 * time.Millisecond
)

type GameState string

const (
	StateLobby         GameState = "lobby"
	StateRoundBoard    GameState = "round_board"
	StateQuestionShown GameState = "question_shown"
	StateAnswering     GameState = "answering"
	StateFinished      GameState = "finished"

	// StateBidding — открыт вопрос-аукцион: каждый игрок, у кого хватает
	// очков на номинал, один раз делает ставку вслепую или пасует.
	StateBidding GameState = "bidding"
	// StateSecretPicking — открыт вопрос-секрет: ведущий выбирает, кому из
	// игроков (кроме выбравшего вопрос) его отдать.
	StateSecretPicking GameState = "secret_picking"
	// StateCasinoOffer — открыт вопрос-казино: выбравший его игрок решает,
	// сыграть ли в автомат или ответить на вопрос как обычно (со всеми).
	StateCasinoOffer GameState = "casino_offer"
	// StateCasino — игрок крутит автомат (до CasinoSpins раз). Когда исход
	// известен, ведущий закрывает казино — тогда начисляются очки.
	StateCasino GameState = "casino"
	// StatePullOffer — открыт вопрос-«крутка»: выбравший решает, листать ли
	// карточки или ответить на вопрос как обычно (со всеми).
	StatePullOffer GameState = "pull_offer"
	// StatePull — игрок листает карточки: «беру» — номинал карточки его,
	// «дальше» — следующая (назад нельзя), последнюю забирает обязательно.
	// Очки начисляются, когда ведущий закрывает крутку.
	StatePull GameState = "pull"
	// StateAllWriting — вопрос для всех: игроки пишут ответы на телефонах.
	StateAllWriting GameState = "all_writing"
	// StateAllReveal — ведущий по очереди открывает ответы на табло и судит.
	StateAllReveal GameState = "all_reveal"
	// StateQuestionRevealed — вопрос «угадай по аудио» отсужен (или все
	// заблокированы), но ещё не закрыт: ведущему и табло показывают видео
	// с картинкой вместо звука, ведущий закрывает вопрос сам, досмотрев его.
	StateQuestionRevealed GameState = "question_revealed"
)

type Role string

const (
	RoleHost    Role = "host"
	RolePlayer  Role = "player"
	RoleDisplay Role = "display"
)

type Player struct {
	ID        string
	Name      string
	Score     int
	Connected bool

	// SessionID — сессия браузера (cookie), с которой зашёл игрок. По ней
	// повторный вход с того же устройства возвращает этого же игрока.
	SessionID string
	// AvatarURL — адрес загруженной аватарки, пусто если её нет.
	AvatarURL string
	// Emote — последняя эмоция игрока (из Emotes), EmoteSeq растёт с каждой
	// новой (чтобы клиенты отличили повтор той же эмоции), EmoteAt — когда.
	Emote    string
	EmoteSeq int
	EmoteAt  time.Time
	// Streak — сколько вопросов подряд игрок взял верным ответом. Сбрасывается,
	// когда он ошибается или вопрос верно берёт кто-то другой.
	Streak int
	// Color — номер подписного цвета игрока (0..PlayerColors-1), выдаётся по
	// порядку входа, чтобы у соседей по табло цвета не совпадали.
	Color int
}

// PlayerColors — сколько подписных цветов в палитре игроков на клиенте.
const PlayerColors = 6

// QuestionRef адресует конкретный вопрос в паке.
type QuestionRef struct {
	Round    int
	Theme    int
	Question int
}

// Game — состояние одной игровой сессии.
type Game struct {
	ID     string
	Code   string // короткий код для подключения игроков/табло
	PackID string // имя подкаталога пака, используется для URL медиафайлов
	Pack   *pack.Package

	HostID  string
	Players map[string]*Player // playerID -> Player

	State GameState
	// Paused — ведущий поставил игру на паузу: табло затемнено, ходы
	// (кроме эмоций) не принимаются, пока пауза не снята.
	Paused bool

	CurrentRound int
	Current      *QuestionRef // текущий открытый вопрос, nil если на табло

	// Asked — какие вопросы уже сыграны (закрыты с ответом или без).
	Asked map[QuestionRef]bool

	// LockedOut — кто уже дал неверный ответ на текущий вопрос и не может
	// жать кнопку повторно, пока вопрос не закрыт.
	LockedOut map[string]bool

	// AnsweringPlayerID — кто сейчас нажал buzz и ждёт решения ведущего, либо
	// (для вопросов-аукционов/секретов) кто назначен отвечать без buzz.
	AnsweringPlayerID string
	// Buzz — кто нажал «Ответить» первым и кто опоздал (nil, пока не жали).
	Buzz *BuzzRace

	// CurrentPickerID — чья очередь выбирать вопрос с табло: игрок, который
	// последним ответил на вопрос верно (или первый игрок при старте игры).
	// Используется, чтобы знать, кому «принадлежит» выбор вопроса-аукциона
	// или вопроса-секрета (самому себе секрет отдать нельзя).
	CurrentPickerID string

	// Bids — ставки текущего аукциона: playerID -> сумма ставки. Каждый
	// ставит один раз, вслепую; актуальны только пока State == StateBidding.
	Bids map[string]int
	// BidOrder — в каком порядке сделаны ставки (при равных побеждает ранняя).
	BidOrder []string
	// Auction — итог последнего аукциона по текущему вопросу (кто поставил
	// больше всех и все ставки) — показывается на табло, пока идёт ответ.
	Auction *Auction
	// PassedBidders — кто безвозвратно спасовал в текущем аукционе.
	PassedBidders map[string]bool
	// WinningBid — ставка, за которую отвечает победитель аукциона; это сумма
	// начисления/списания в Judge для вопроса-аукциона вместо номинала.
	WinningBid int

	// Casino — партия в автомат по текущему вопросу-казино (nil вне казино).
	Casino *Casino
	// Pull — карточки текущего вопроса-«крутки» (nil вне крутки).
	Pull *Pull
	// All — ответы на текущий вопрос для всех (nil вне такого вопроса).
	All *AllRound
}

// BuzzLateWindow — сколько после первого нажатия ещё засчитываются
// опоздавшие (их аватарки подсвечиваются на табло).
const BuzzLateWindow = 2 * time.Second

// BuzzRace — гонка за кнопку «Ответить»: кто успел первым и кто опоздал.
type BuzzRace struct {
	WinnerID string
	At       time.Time
	Late     map[string]bool // кто тоже нажал, но не успел
}

// AllAnswerMaxLen — максимальная длина письменного ответа в символах.
const AllAnswerMaxLen = 80

// AllRound — вопрос для всех: кто участвует (порядок открытия ответов),
// их ответы и сколько ответов уже открыто на табло.
type AllRound struct {
	Order    []string
	Answers  map[string]*AllAnswer
	Revealed int // открыто первых Revealed ответов из Order
}

// AllAnswer — письменный ответ игрока и решение ведущего по нему.
type AllAnswer struct {
	Text      string
	Submitted bool
	Judged    bool
	Correct   bool
}

const (
	// PullCards — сколько карточек в крутке (по одной на каждого персонажа).
	PullCards = 3
	// PullMinPoints и PullStep — номинал карточки: от PullMinPoints до
	// 2× номинала вопроса с шагом PullStep.
	PullMinPoints = 100
	PullStep      = 50
	// PullSwipeGap — минимум между свайпами, чтобы экраны доиграли анимацию.
	PullSwipeGap = 700 * time.Millisecond
)

// Pull — крутка: карточки и до какой из них игрок долистал.
type Pull struct {
	PlayerID string
	Cards    []PullCard
	// Index — открытая сейчас карточка; Taken — игрок её забрал.
	Index       int
	Taken       bool
	LastSwipeAt time.Time
}

// PullCard — карточка: персонаж (номер картинки) и номинал в очках.
type PullCard struct {
	Character int
	Points    int
}

const (
	// CasinoSpins — сколько раз можно крутить автомат.
	CasinoSpins = 3
	// CasinoSymbols — сколько разных картинок на барабанах.
	CasinoSymbols = 4
	// CasinoReels — сколько барабанов; выигрыш — все картинки одинаковые.
	CasinoReels = 3
	// CasinoPayout — во сколько раз номинала выигрыш; проигрыш — минус номинал.
	CasinoPayout = 2
	// CasinoSpinGap — минимум между прокрутками, чтобы все экраны успели
	// доиграть анимацию барабанов.
	CasinoSpinGap = 2500 * time.Millisecond
)

// Auction — вскрытые ставки аукциона.
type Auction struct {
	WinnerID string
	Amount   int
	// NoBids — никто не поставил: отвечает выбравший вопрос за номинал.
	NoBids bool
	Bids   map[string]int
	Passed map[string]bool
}

// Casino — партия в автомат.
type Casino struct {
	PlayerID string
	// Spins — результаты прокруток: номера картинок на каждом барабане.
	Spins [][CasinoReels]int
	// Won — выпали одинаковые картинки; Done — исход известен (выиграл или
	// кончились прокрутки).
	Won, Done  bool
	LastSpinAt time.Time
}

func NewGame(id, code, packID string, p *pack.Package, hostID string) *Game {
	return &Game{
		ID:            id,
		Code:          code,
		PackID:        packID,
		Pack:          p,
		HostID:        hostID,
		Players:       make(map[string]*Player),
		State:         StateLobby,
		Asked:         make(map[QuestionRef]bool),
		LockedOut:     make(map[string]bool),
		Bids:          make(map[string]int),
		PassedBidders: make(map[string]bool),
	}
}

// Question возвращает вопрос по ссылке, или nil если ссылка некорректна.
func (g *Game) Question(ref QuestionRef) *pack.Question {
	if ref.Round < 0 || ref.Round >= len(g.Pack.Rounds) {
		return nil
	}
	round := g.Pack.Rounds[ref.Round]
	if ref.Theme < 0 || ref.Theme >= len(round.Themes) {
		return nil
	}
	theme := round.Themes[ref.Theme]
	if ref.Question < 0 || ref.Question >= len(theme.Questions) {
		return nil
	}
	return &theme.Questions[ref.Question]
}

// RoundFinished сообщает, все ли вопросы текущего раунда сыграны.
func (g *Game) RoundFinished() bool {
	round := g.Pack.Rounds[g.CurrentRound]
	for ti, theme := range round.Themes {
		for qi := range theme.Questions {
			ref := QuestionRef{Round: g.CurrentRound, Theme: ti, Question: qi}
			if !g.Asked[ref] {
				return false
			}
		}
	}
	return true
}
