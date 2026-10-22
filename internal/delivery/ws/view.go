package ws

import (
	"sort"
	"time"

	"sigame/internal/domain"
	"sigame/internal/pack"
)

// GameView — то, что видит конкретный клиент. Ответ (Answer) попадает в вид
// только для ведущего — игроки и табло не должны его видеть до объявления.
type GameView struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	PackName string `json:"packName"`
	State    string `json:"state"`

	YourRole     string `json:"yourRole"`
	YourPlayerID string `json:"yourPlayerId"`

	CurrentRound int        `json:"currentRound"`
	Round        *RoundView `json:"round,omitempty"`

	Current *QuestionView `json:"current,omitempty"`

	Players           []PlayerView `json:"players"`
	AnsweringPlayerID string       `json:"answeringPlayerId,omitempty"`
	// Paused — игра на паузе (табло и телефоны затемнены).
	Paused bool `json:"paused,omitempty"`

	// CurrentPickerID — чья очередь выбирать вопрос с табло.
	CurrentPickerID string `json:"currentPickerId,omitempty"`
	// Bidding — статус аукциона, заполняется только пока State == "bidding".
	Bidding *BiddingView `json:"bidding,omitempty"`
	// Auction — итог торгов по текущему вопросу (после вскрытия ставок).
	Auction *AuctionView `json:"auction,omitempty"`
	// Casino — партия в автомат, пока идёт вопрос-казино.
	Casino *CasinoView `json:"casino,omitempty"`
	// Pull — карточки вопроса-«крутки», пока он идёт.
	Pull *PullView `json:"pull,omitempty"`
	// All — ответы на вопрос для всех, пока он идёт.
	All *AllView `json:"all,omitempty"`
}

// AllView — вопрос для всех. Текст ответа виден ведущему всегда, самому
// игроку — свой, остальным и табло — только когда ответ открыт.
type AllView struct {
	Answers  []AllAnswerView `json:"answers"` // в порядке открытия
	Revealed int             `json:"revealed"`
	MaxLen   int             `json:"maxLen"`
}

type AllAnswerView struct {
	PlayerID  string `json:"playerId"`
	Submitted bool   `json:"submitted"`
	Text      string `json:"text,omitempty"`
	Shown     bool   `json:"shown"` // открыт на табло
	Judged    bool   `json:"judged"`
	Correct   bool   `json:"correct"`
}

// PullView — крутка для всех клиентов. Cards — только уже открытые карточки
// (0..Index): следующие клиенты не видят, чтобы их нельзя было подсмотреть.
type PullView struct {
	PlayerID string         `json:"playerId"`
	Cards    []PullCardView `json:"cards"`
	Index    int            `json:"index"`
	Total    int            `json:"total"`
	Taken    bool           `json:"taken"`
	Min      int            `json:"min"`
	Max      int            `json:"max"`
}

type PullCardView struct {
	Character int `json:"character"`
	Points    int `json:"points"`
}

// CasinoView — состояние автомата для всех клиентов.
type CasinoView struct {
	PlayerID string  `json:"playerId"`
	Spins    [][]int `json:"spins"`    // номера картинок по барабанам
	MaxSpins int     `json:"maxSpins"` // сколько прокруток всего
	Symbols  int     `json:"symbols"`  // сколько разных картинок
	Won      bool    `json:"won"`
	Done     bool    `json:"done"`
	Prize    int     `json:"prize"` // выигрыш при джекпоте
	Loss     int     `json:"loss"`  // потеря при проигрыше
}

// BiddingView — статус текущего аукциона для всех клиентов.
type BiddingView struct {
	MinBid  int          `json:"minBid"`
	Bidders []BidderView `json:"bidders"`
}

// BidderView — участник торгов. Ставки вслепую: сумму видит только сам
// игрок и ведущий, остальным — лишь что ставка сделана (Bid).
type BidderView struct {
	PlayerID string `json:"playerId"`
	Amount   int    `json:"amount,omitempty"`
	Bid      bool   `json:"bid"`
	Passed   bool   `json:"passed"`
	Eligible bool   `json:"eligible"`
}

// AuctionView — вскрытые ставки: кто поставил больше всех и сколько,
// и ставки всех участников. Есть, пока идёт ответ на вопрос-аукцион.
type AuctionView struct {
	WinnerID string           `json:"winnerId"`
	Amount   int              `json:"amount"`
	NoBids   bool             `json:"noBids"`
	Bids     []AuctionBidView `json:"bids"`
}

type AuctionBidView struct {
	PlayerID string `json:"playerId"`
	Amount   int    `json:"amount,omitempty"`
	Passed   bool   `json:"passed"`
}

type RoundView struct {
	Name   string      `json:"name"`
	Themes []ThemeView `json:"themes"`
}

type ThemeView struct {
	Name      string         `json:"name"`
	Questions []QuestionCell `json:"questions"`
}

type QuestionCell struct {
	Price int    `json:"price"`
	Asked bool   `json:"asked"`
	Type  string `json:"type,omitempty"` // "stake"/"secret", пусто для обычных
}

type QuestionView struct {
	Round    int          `json:"round"`
	Theme    int          `json:"theme"`
	Question int          `json:"question"`
	Price    int          `json:"price"`
	Type     string       `json:"type,omitempty"`
	Scenes   []pack.Scene `json:"scenes"`
	Answer   string       `json:"answer,omitempty"`
}

type PlayerView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Score     int    `json:"score"`
	Connected bool   `json:"connected"`
	LockedOut bool   `json:"lockedOut"`
	Avatar    string `json:"avatar,omitempty"`
	Color     int    `json:"color"`
	// Streak — верных ответов подряд (с StreakMin на клиенте горит пламя).
	Streak int `json:"streak"`
	// Emote — эмоция вместо аватарки, только пока не истекла; EmoteSeq —
	// её номер, EmoteAge — сколько мс она уже видна (для клиентов,
	// подключившихся посреди показа).
	Emote    string `json:"emote,omitempty"`
	EmoteSeq int    `json:"emoteSeq,omitempty"`
	EmoteAge int64  `json:"emoteAge,omitempty"`
	// LateBuzz — нажал «Ответить», но другой успел раньше (пока тот отвечает).
	LateBuzz bool `json:"lateBuzz,omitempty"`
}

// BuildView строит персональный снимок игры для клиента с ролью role и
// идентификатором playerID (пустой для display).
func BuildView(g *domain.Game, role domain.Role, playerID string) GameView {
	v := GameView{
		ID:                g.ID,
		Code:              g.Code,
		PackName:          g.Pack.Name,
		State:             string(g.State),
		YourRole:          string(role),
		YourPlayerID:      playerID,
		CurrentRound:      g.CurrentRound,
		AnsweringPlayerID: g.AnsweringPlayerID,
		CurrentPickerID:   g.CurrentPickerID,
		Paused:            g.Paused,
	}

	if g.State != domain.StateLobby && g.State != domain.StateFinished {
		v.Round = buildRoundView(g)
	}

	if g.Current != nil {
		v.Current = buildQuestionView(g, *g.Current, role)
	}

	if g.State == domain.StateBidding {
		v.Bidding = buildBiddingView(g, role, playerID)
	}
	if g.Auction != nil && g.Current != nil {
		v.Auction = buildAuctionView(g)
	}
	if g.Casino != nil && g.Current != nil {
		v.Casino = buildCasinoView(g)
	}
	if g.Pull != nil && g.Current != nil {
		v.Pull = buildPullView(g)
	}
	if g.All != nil && g.Current != nil {
		v.All = buildAllView(g, role, playerID)
	}

	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		pv := PlayerView{
			ID:        p.ID,
			Name:      p.Name,
			Score:     p.Score,
			Connected: p.Connected,
			LockedOut: g.LockedOut[id],
			Avatar:    p.AvatarURL,
			Color:     p.Color,
			Streak:    p.Streak,
			LateBuzz:  g.Buzz != nil && g.Buzz.Late[id],
		}
		if age := time.Since(p.EmoteAt); p.Emote != "" && age < domain.EmoteTTL {
			pv.Emote, pv.EmoteSeq, pv.EmoteAge = p.Emote, p.EmoteSeq, age.Milliseconds()
		}
		v.Players = append(v.Players, pv)
	}
	// Players — map, порядок обхода случайный; сортируем, чтобы карточки
	// игроков на табло не перескакивали при каждом обновлении.
	sort.Slice(v.Players, func(i, j int) bool {
		if v.Players[i].Name != v.Players[j].Name {
			return v.Players[i].Name < v.Players[j].Name
		}
		return v.Players[i].ID < v.Players[j].ID
	})

	return v
}

func buildRoundView(g *domain.Game) *RoundView {
	round := g.Pack.Rounds[g.CurrentRound]
	rv := &RoundView{Name: round.Name}

	for ti, theme := range round.Themes {
		tv := ThemeView{Name: theme.Name}
		for qi, q := range theme.Questions {
			ref := domain.QuestionRef{Round: g.CurrentRound, Theme: ti, Question: qi}
			tv.Questions = append(tv.Questions, QuestionCell{
				Price: q.Price,
				Asked: g.Asked[ref],
				Type:  string(q.Type),
			})
		}
		rv.Themes = append(rv.Themes, tv)
	}
	return rv
}

func buildQuestionView(g *domain.Game, ref domain.QuestionRef, role domain.Role) *QuestionView {
	q := g.Question(ref)
	if q == nil {
		return nil
	}
	qv := &QuestionView{
		Round:    ref.Round,
		Theme:    ref.Theme,
		Question: ref.Question,
		Price:    q.Price,
		Type:     string(q.Type),
	}

	// Пока идёт аукцион или ведущий выбирает получателя секрета, сам вопрос
	// не раскрывается игрокам и табло (категория/номинал уже видны отдельно).
	// Секрет-вопрос ведущий видит сразу, чтобы успеть его прочитать.
	hidden := g.State == domain.StateBidding || g.State == domain.StateSecretPicking ||
		g.State == domain.StateCasinoOffer || g.State == domain.StateCasino ||
		g.State == domain.StatePullOffer || g.State == domain.StatePull
	if !hidden || role == domain.RoleHost {
		qv.Scenes = resolveSceneURLs(g.PackID, q.Scenes)
	}
	if role == domain.RoleHost {
		qv.Answer = q.Answer
	}
	return qv
}

func buildAllView(g *domain.Game, role domain.Role, viewerID string) *AllView {
	all := g.All
	av := &AllView{Revealed: all.Revealed, MaxLen: domain.AllAnswerMaxLen}
	for i, id := range all.Order {
		a := all.Answers[id]
		shown := i < all.Revealed
		v := AllAnswerView{PlayerID: id, Submitted: a.Submitted, Shown: shown, Judged: a.Judged, Correct: a.Correct}
		if shown || role == domain.RoleHost || id == viewerID {
			v.Text = a.Text
		}
		av.Answers = append(av.Answers, v)
	}
	return av
}

func buildPullView(g *domain.Game) *PullView {
	q := g.Question(*g.Current)
	p := g.Pull
	max := 2 * q.Price
	if max < domain.PullMinPoints {
		max = domain.PullMinPoints
	}
	pv := &PullView{
		PlayerID: p.PlayerID, Cards: []PullCardView{}, Index: p.Index, Total: domain.PullCards,
		Taken: p.Taken, Min: domain.PullMinPoints, Max: max,
	}
	for i := 0; i < len(p.Cards) && i <= p.Index; i++ {
		pv.Cards = append(pv.Cards, PullCardView{Character: p.Cards[i].Character, Points: p.Cards[i].Points})
	}
	return pv
}

func buildCasinoView(g *domain.Game) *CasinoView {
	q := g.Question(*g.Current)
	c := g.Casino
	cv := &CasinoView{
		PlayerID: c.PlayerID, Spins: [][]int{}, MaxSpins: domain.CasinoSpins, Symbols: domain.CasinoSymbols,
		Won: c.Won, Done: c.Done, Prize: domain.CasinoPayout * q.Price, Loss: q.Price,
	}
	for _, s := range c.Spins {
		cv.Spins = append(cv.Spins, append([]int(nil), s[:]...))
	}
	return cv
}

// buildBiddingView собирает статус торгов для всех игроков (кроме ведущего).
// Eligible — у кого очков хватает на номинал. Суммы ставок — только ведущему
// и самому игроку: торги вслепую.
func buildBiddingView(g *domain.Game, role domain.Role, viewerID string) *BiddingView {
	q := g.Question(*g.Current)
	bv := &BiddingView{MinBid: q.Price}
	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		amount, bid := g.Bids[id]
		b := BidderView{PlayerID: id, Bid: bid, Passed: g.PassedBidders[id], Eligible: p.Score >= q.Price}
		if bid && (role == domain.RoleHost || id == viewerID) {
			b.Amount = amount
		}
		bv.Bidders = append(bv.Bidders, b)
	}
	sort.Slice(bv.Bidders, func(i, j int) bool { return bv.Bidders[i].PlayerID < bv.Bidders[j].PlayerID })
	return bv
}

func buildAuctionView(g *domain.Game) *AuctionView {
	a := g.Auction
	av := &AuctionView{WinnerID: a.WinnerID, Amount: a.Amount, NoBids: a.NoBids, Bids: []AuctionBidView{}}
	for id, amount := range a.Bids {
		av.Bids = append(av.Bids, AuctionBidView{PlayerID: id, Amount: amount})
	}
	for id, passed := range a.Passed {
		if passed {
			av.Bids = append(av.Bids, AuctionBidView{PlayerID: id, Passed: true})
		}
	}
	// Сначала самые крупные ставки, пасы в конце.
	sort.Slice(av.Bids, func(i, j int) bool {
		if av.Bids[i].Amount != av.Bids[j].Amount {
			return av.Bids[i].Amount > av.Bids[j].Amount
		}
		return av.Bids[i].PlayerID < av.Bids[j].PlayerID
	})
	return av
}

// resolveSceneURLs превращает пути к медиа, относительные к каталогу пака
// (например "media/zombie.jpg"), в URL, по которому сервер их раздаёт
// (см. "/media/" хендлер в cmd/server/main.go).
func resolveSceneURLs(packID string, scenes []pack.Scene) []pack.Scene {
	out := make([]pack.Scene, len(scenes))
	for i, s := range scenes {
		if s.Type != pack.SceneText {
			s.Content = "/media/" + packID + "/" + s.Content
		}
		out[i] = s
	}
	return out
}
