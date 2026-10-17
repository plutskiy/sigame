package usecase

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/repository"
)

// answer открывает обычный вопрос ref, игрок p жмёт кнопку, ведущий судит.
func answer(t *testing.T, u GameUseCase, g *domain.Game, ref domain.QuestionRef, p *domain.Player, correct bool) {
	t.Helper()
	if g.State != domain.StateQuestionShown {
		if _, err := u.SelectQuestion(g.ID, ref); err != nil {
			t.Fatalf("SelectQuestion(%+v) error = %v", ref, err)
		}
	}
	if _, err := u.Buzz(g.ID, p.ID); err != nil {
		t.Fatalf("Buzz() error = %v", err)
	}
	if _, err := u.Judge(g.ID, correct); err != nil {
		t.Fatalf("Judge() error = %v", err)
	}
}

func TestStreak_GrowsOnConsecutiveCorrectAnswers(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)

	answer(t, u, g, domain.QuestionRef{Round: 0, Theme: 0, Question: 0}, p1, true)
	answer(t, u, g, domain.QuestionRef{Round: 0, Theme: 0, Question: 1}, p1, true)
	if p1.Streak != 2 || p2.Streak != 0 {
		t.Fatalf("streaks = %d/%d, want 2/0", p1.Streak, p2.Streak)
	}

	// Вопрос берёт другой игрок — серия первого обрывается.
	answer(t, u, g, domain.QuestionRef{Round: 0, Theme: 1, Question: 0}, p2, true)
	if p1.Streak != 0 || p2.Streak != 1 {
		t.Fatalf("streaks = %d/%d, want 0/1", p1.Streak, p2.Streak)
	}
}

func TestStreak_ResetsOnWrongAnswer(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)

	answer(t, u, g, domain.QuestionRef{Round: 0, Theme: 0, Question: 0}, p1, true)
	// Ошибся — серия сгорает, даже если потом вопрос никто не взял.
	answer(t, u, g, domain.QuestionRef{Round: 0, Theme: 0, Question: 1}, p1, false)
	if p1.Streak != 0 {
		t.Fatalf("p1.Streak = %d, want 0", p1.Streak)
	}
	answer(t, u, g, domain.QuestionRef{}, p2, true) // тот же вопрос, ещё открыт
	if p2.Streak != 1 {
		t.Fatalf("p2.Streak = %d, want 1", p2.Streak)
	}
}

func TestStake_NoPlayersClosesQuestionInsteadOfPanicking(t *testing.T) {
	u := NewGameUseCase(repository.NewFilePackRepository("../pack/example"))
	g, err := u.CreateGame("halloween", "host-session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.StartGame(g.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := u.SelectQuestion(g.ID, domain.QuestionRef{Round: 0, Theme: 2, Question: 0}); err != nil {
		t.Fatalf("SelectQuestion(stake) error = %v", err)
	}
	if g.State != domain.StateRoundBoard || g.AnsweringPlayerID != "" {
		t.Fatalf("state=%v answering=%q, want round board and nobody answering", g.State, g.AnsweringPlayerID)
	}
}
