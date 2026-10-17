package usecase

import (
	"testing"
	"time"

	"sigame/internal/domain"
	"sigame/internal/pack"
)

// casinoRef — вопрос-казино из примера пака (тема «Звуки ночи», 300).
var casinoRef = domain.QuestionRef{Round: 0, Theme: 1, Question: 1}

func newCasinoGame(t *testing.T) (*gameUseCase, *domain.Game, *domain.Player, *domain.Player, *time.Time) {
	t.Helper()
	gu, g, p1, p2 := newTestGame(t)
	u := gu.(*gameUseCase)
	now := time.Date(2026, 10, 31, 21, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	if q := g.Question(casinoRef); q == nil || q.Type != pack.QuestionCasino {
		t.Fatalf("pack has no casino question at %+v", casinoRef)
	}
	g.CurrentPickerID = p1.ID
	if _, err := u.SelectQuestion(g.ID, casinoRef); err != nil {
		t.Fatalf("SelectQuestion(casino) error = %v", err)
	}
	if g.State != domain.StateCasinoOffer || g.Casino.PlayerID != p1.ID {
		t.Fatalf("state=%v casino=%+v, want offer to picker", g.State, g.Casino)
	}
	return u, g, p1, p2, &now
}

func TestCasino_DeclineOpensQuestionForEveryone(t *testing.T) {
	u, g, _, p2, _ := newCasinoGame(t)
	if _, err := u.DeclineCasino(g.ID, p2.ID); err == nil {
		t.Fatal("another player declined someone else's casino")
	}
	if _, err := u.DeclineCasino(g.ID, g.Casino.PlayerID); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateQuestionShown || g.Casino != nil {
		t.Fatalf("state=%v casino=%v, want normal question", g.State, g.Casino)
	}
}

func TestCasino_ThreeSpinsThenLossCostsPrice(t *testing.T) {
	u, g, p1, _, now := newCasinoGame(t)
	if _, err := u.AcceptCasino(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; !g.Casino.Done; i++ {
		got, err := u.SpinCasino(g.ID, p1.ID)
		if err != nil || got == nil {
			t.Fatalf("spin %d = %v, %v", i, got, err)
		}
		// Сразу ещё раз — слишком часто, отбрасывается.
		if got, _ := u.SpinCasino(g.ID, p1.ID); got != nil && !g.Casino.Done {
			t.Fatal("spin during gap accepted")
		}
		*now = now.Add(domain.CasinoSpinGap)
	}
	if n := len(g.Casino.Spins); n < 1 || n > domain.CasinoSpins {
		t.Fatalf("spins = %d", n)
	}
	won := g.Casino.Won
	if _, err := u.CloseCasino(g.ID); err != nil {
		t.Fatal(err)
	}
	want := -300
	if won {
		want = 600
	}
	if p1.Score != want || g.State != domain.StateRoundBoard || !g.Asked[casinoRef] {
		t.Fatalf("score=%d state=%v asked=%v, want %d on board", p1.Score, g.State, g.Asked[casinoRef], want)
	}
}

func TestCasino_JackpotPaysDouble(t *testing.T) {
	u, g, p1, _, _ := newCasinoGame(t)
	if _, err := u.AcceptCasino(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	// Подкручиваем исход: джекпот на первой прокрутке.
	g.Casino.Spins = [][domain.CasinoReels]int{{2, 2, 2}}
	g.Casino.Won, g.Casino.Done = true, true
	if _, err := u.SpinCasino(g.ID, p1.ID); err == nil {
		t.Fatal("spin after the casino is over accepted")
	}
	if _, err := u.CloseCasino(g.ID); err != nil {
		t.Fatal(err)
	}
	if p1.Score != 600 {
		t.Fatalf("score = %d, want 600", p1.Score)
	}
}

func TestCasino_CannotCloseBeforeOutcome(t *testing.T) {
	u, g, p1, _, _ := newCasinoGame(t)
	if _, err := u.AcceptCasino(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := u.CloseCasino(g.ID); err == nil {
		t.Fatal("closed casino before any spin")
	}
}
