package usecase

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/repository"
)

func newTestGame(t *testing.T) (GameUseCase, *domain.Game, *domain.Player, *domain.Player) {
	t.Helper()

	u := NewGameUseCase(repository.NewFilePackRepository("../pack/example"))

	g, err := u.CreateGame("halloween", "host-session")
	if err != nil {
		t.Fatalf("CreateGame() error = %v", err)
	}

	p1, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Петя", "session-1")
	if err != nil {
		t.Fatalf("JoinGame(p1) error = %v", err)
	}
	p2, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Вася", "session-2")
	if err != nil {
		t.Fatalf("JoinGame(p2) error = %v", err)
	}

	if _, err := u.StartGame(g.ID); err != nil {
		t.Fatalf("StartGame() error = %v", err)
	}

	return u, g, p1, p2
}

func TestGameFlow_CorrectAnswer(t *testing.T) {
	u, g, p1, _ := newTestGame(t)

	ref := domain.QuestionRef{Round: 0, Theme: 0, Question: 0} // price 100

	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if g.State != domain.StateQuestionShown {
		t.Fatalf("State = %v, want %v", g.State, domain.StateQuestionShown)
	}

	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatalf("Buzz() error = %v", err)
	}
	if g.State != domain.StateAnswering || g.AnsweringPlayerID != p1.ID {
		t.Fatalf("after Buzz: state=%v answering=%v", g.State, g.AnsweringPlayerID)
	}

	if _, err := u.Judge(g.ID, true); err != nil {
		t.Fatalf("Judge() error = %v", err)
	}

	if p1.Score != 100 {
		t.Errorf("p1.Score = %d, want 100", p1.Score)
	}
	if g.State != domain.StateRoundBoard {
		t.Errorf("State = %v, want %v", g.State, domain.StateRoundBoard)
	}
	if !g.Asked[ref] {
		t.Errorf("question %+v should be marked as asked", ref)
	}
}

func TestGameFlow_WrongThenCorrect(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)

	ref := domain.QuestionRef{Round: 0, Theme: 0, Question: 0} // price 100
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}

	// p1 жмёт первым и отвечает неправильно.
	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatalf("Buzz(p1) error = %v", err)
	}
	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatalf("Judge(false) error = %v", err)
	}
	if p1.Score != -100 {
		t.Errorf("p1.Score = %d, want -100", p1.Score)
	}
	if g.State != domain.StateQuestionShown {
		t.Fatalf("State = %v, want %v (question stays open)", g.State, domain.StateQuestionShown)
	}

	// p1 больше не может жать кнопку по этому вопросу.
	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatalf("Buzz(p1 again) error = %v", err)
	}
	if g.State != domain.StateQuestionShown {
		t.Errorf("locked-out player's buzz should be ignored, state = %v", g.State)
	}

	// p2 жмёт и отвечает правильно.
	if _, err := u.Buzz(g.ID, p2.ID); err != nil {
		t.Fatalf("Buzz(p2) error = %v", err)
	}
	if g.AnsweringPlayerID != p2.ID {
		t.Fatalf("AnsweringPlayerID = %v, want %v", g.AnsweringPlayerID, p2.ID)
	}
	if _, err := u.Judge(g.ID, true); err != nil {
		t.Fatalf("Judge(true) error = %v", err)
	}
	if p2.Score != 100 {
		t.Errorf("p2.Score = %d, want 100", p2.Score)
	}
	if g.State != domain.StateRoundBoard {
		t.Errorf("State = %v, want %v", g.State, domain.StateRoundBoard)
	}
}
