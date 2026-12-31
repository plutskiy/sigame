package usecase

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/pack"
)

// audioGuessRef — вопрос «угадай по аудио» из примера пака (тема «Угадай по
// аудио», 100).
var audioGuessRef = domain.QuestionRef{Round: 0, Theme: 4, Question: 0}

func TestAudioGuess_CorrectAnswerRevealsVideoBeforeClosing(t *testing.T) {
	gu, g, p1, _ := newTestGame(t)
	u := gu.(*gameUseCase)

	if q := g.Question(audioGuessRef); q == nil || q.Type != pack.QuestionAudioGuess {
		t.Fatalf("pack has no audio_guess question at %+v", audioGuessRef)
	}
	g.CurrentPickerID = p1.ID
	if _, err := u.SelectQuestion(g.ID, audioGuessRef); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if g.State != domain.StateQuestionShown {
		t.Fatalf("State = %v, want question_shown", g.State)
	}

	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatalf("Buzz() error = %v", err)
	}

	if _, err := u.Judge(g.ID, true); err != nil {
		t.Fatalf("Judge() error = %v", err)
	}
	if g.State != domain.StateQuestionRevealed {
		t.Fatalf("State = %v, want question_revealed", g.State)
	}
	if g.Current == nil || *g.Current != audioGuessRef {
		t.Fatalf("Current = %v, want question to stay open for reveal", g.Current)
	}
	if p1.Score != 200 {
		t.Fatalf("Score = %d, want 200 (double points)", p1.Score)
	}

	if _, err := u.CloseQuestion(g.ID); err != nil {
		t.Fatalf("CloseQuestion() error = %v", err)
	}
	if g.State != domain.StateRoundBoard || g.Current != nil {
		t.Fatalf("state=%v current=%v, want closed back to round board", g.State, g.Current)
	}
	if !g.Asked[audioGuessRef] {
		t.Fatal("question not marked as asked after close")
	}
}

func TestAudioGuess_AllLockedOutRevealsVideoBeforeClosing(t *testing.T) {
	gu, g, p1, p2 := newTestGame(t)
	u := gu.(*gameUseCase)

	g.CurrentPickerID = p1.ID
	if _, err := u.SelectQuestion(g.ID, audioGuessRef); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}

	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatalf("Buzz(p1) error = %v", err)
	}
	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatalf("Judge(p1) error = %v", err)
	}
	if g.State != domain.StateQuestionShown {
		t.Fatalf("State = %v, want question_shown (p2 still может ответить)", g.State)
	}
	if p1.Score != -200 {
		t.Fatalf("p1.Score = %d, want -200 (double points penalty)", p1.Score)
	}

	if _, err := u.Buzz(g.ID, p2.ID); err != nil {
		t.Fatalf("Buzz(p2) error = %v", err)
	}
	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatalf("Judge(p2) error = %v", err)
	}
	if g.State != domain.StateQuestionRevealed {
		t.Fatalf("State = %v, want question_revealed once everyone locked out", g.State)
	}

	if _, err := u.CloseQuestion(g.ID); err != nil {
		t.Fatalf("CloseQuestion() error = %v", err)
	}
	if g.State != domain.StateRoundBoard {
		t.Fatalf("State = %v, want round_board after close", g.State)
	}
}

func TestAudioGuess_CloseQuestionRequiresRevealedState(t *testing.T) {
	gu, g, p1, _ := newTestGame(t)
	u := gu.(*gameUseCase)

	g.CurrentPickerID = p1.ID
	if _, err := u.SelectQuestion(g.ID, audioGuessRef); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if _, err := u.CloseQuestion(g.ID); err == nil {
		t.Fatal("CloseQuestion() before reveal expected error, got nil")
	}
}
