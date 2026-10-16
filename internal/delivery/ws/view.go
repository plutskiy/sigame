package ws

import (
	"sort"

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
	Price int  `json:"price"`
	Asked bool `json:"asked"`
}

type QuestionView struct {
	Round    int          `json:"round"`
	Theme    int          `json:"theme"`
	Question int          `json:"question"`
	Price    int          `json:"price"`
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
	}

	if g.State != domain.StateLobby && g.State != domain.StateFinished {
		v.Round = buildRoundView(g)
	}

	if g.Current != nil {
		v.Current = buildQuestionView(g, *g.Current, role)
	}

	for id, p := range g.Players {
		if id == g.HostID {
			continue
		}
		v.Players = append(v.Players, PlayerView{
			ID:        p.ID,
			Name:      p.Name,
			Score:     p.Score,
			Connected: p.Connected,
			LockedOut: g.LockedOut[id],
			Avatar:    p.AvatarURL,
			Color:     p.Color,
		})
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
		Scenes:   resolveSceneURLs(g.PackID, q.Scenes),
	}
	if role == domain.RoleHost {
		qv.Answer = q.Answer
	}
	return qv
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
