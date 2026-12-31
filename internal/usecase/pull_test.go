package usecase

import (
	"testing"
	"time"

	"sigame/internal/domain"
	"sigame/internal/pack"
)

// pullRef — вопрос-«крутка» из примера пака (тема «Монстры», 300).
var pullRef = domain.QuestionRef{Round: 0, Theme: 0, Question: 2}

func newPullGame(t *testing.T) (*gameUseCase, *domain.Game, *domain.Player, *domain.Player, *time.Time) {
	t.Helper()
	gu, g, p1, p2 := newTestGame(t)
	u := gu.(*gameUseCase)
	now := time.Date(2026, 10, 31, 22, 0, 0, 0, time.UTC)
	u.now = func() time.Time { return now }
	if q := g.Question(pullRef); q == nil || q.Type != pack.QuestionPull {
		t.Fatalf("pack has no pull question at %+v", pullRef)
	}
	g.CurrentPickerID = p1.ID
	if _, err := u.SelectQuestion(g.ID, pullRef); err != nil {
		t.Fatalf("SelectQuestion(pull) error = %v", err)
	}
	if g.State != domain.StatePullOffer || g.Pull.PlayerID != p1.ID {
		t.Fatalf("state=%v pull=%+v, want offer to picker", g.State, g.Pull)
	}
	return u, g, p1, p2, &now
}

func TestPull_DealsEachCharacterOnceWithinRange(t *testing.T) {
	for i := 0; i < 200; i++ {
		cards := dealPull(300)
		seen := map[int]bool{}
		for _, c := range cards {
			seen[c.Character] = true
			if c.Points < 100 || c.Points > 600 || c.Points%domain.PullStep != 0 {
				t.Fatalf("points %d out of 100..600 step 50", c.Points)
			}
		}
		if len(cards) != domain.PullCards || len(seen) != 3 {
			t.Fatalf("cards = %+v, want 3 different characters", cards)
		}
	}
}

func TestPull_SkipTwiceThenLastCardMustBeTaken(t *testing.T) {
	u, g, p1, p2, now := newPullGame(t)
	if _, err := u.AcceptPull(g.ID, p2.ID); err == nil {
		t.Fatal("another player accepted someone else's pull")
	}
	if _, err := u.AcceptPull(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	// Сразу после открытия — слишком рано, свайп отбрасывается.
	if got, _ := u.SwipePull(g.ID, p1.ID, false); got != nil {
		t.Fatal("swipe during gap accepted")
	}
	for i := 0; i < 2; i++ {
		*now = now.Add(domain.PullSwipeGap)
		if _, err := u.SwipePull(g.ID, p1.ID, false); err != nil {
			t.Fatalf("skip %d: %v", i, err)
		}
	}
	*now = now.Add(domain.PullSwipeGap)
	if _, err := u.SwipePull(g.ID, p1.ID, false); err == nil {
		t.Fatal("skipped the last card")
	}
	if _, err := u.SwipePull(g.ID, p1.ID, true); err != nil {
		t.Fatal(err)
	}
	want := g.Pull.Cards[2].Points
	if _, err := u.ClosePull(g.ID); err != nil {
		t.Fatal(err)
	}
	if p1.Score != want || g.State != domain.StateRoundBoard || !g.Asked[pullRef] || g.Pull != nil {
		t.Fatalf("score=%d (want %d) state=%v", p1.Score, want, g.State)
	}
}

func TestPull_TakeFirstCardAndCannotCloseEarly(t *testing.T) {
	u, g, p1, _, now := newPullGame(t)
	if _, err := u.AcceptPull(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := u.ClosePull(g.ID); err == nil {
		t.Fatal("closed pull before a card was taken")
	}
	*now = now.Add(domain.PullSwipeGap)
	if _, err := u.SwipePull(g.ID, p1.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := u.SwipePull(g.ID, p1.ID, true); err == nil {
		t.Fatal("swiped after taking a card")
	}
	if _, err := u.ClosePull(g.ID); err != nil {
		t.Fatal(err)
	}
	if p1.Score < 100 || p1.Score > 600 {
		t.Fatalf("score = %d", p1.Score)
	}
}

func TestPull_DeclineOpensQuestion(t *testing.T) {
	u, g, p1, _, _ := newPullGame(t)
	if _, err := u.DeclinePull(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateQuestionShown || g.Pull != nil {
		t.Fatalf("state=%v, want normal question", g.State)
	}
}
