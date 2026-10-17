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

// giveScore напрямую выставляет очки игроку, чтобы тест мог сделать его
// допущенным (или нет) к аукциону без долгого прохождения обычных вопросов.
func giveScore(p *domain.Player, score int) { p.Score = score }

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

func TestStake_HighestBidderAnswers(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	giveScore(p1, 500)
	giveScore(p2, 500)

	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0} // "stake", price 300

	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if g.State != domain.StateBidding {
		t.Fatalf("State = %v, want %v", g.State, domain.StateBidding)
	}

	if _, err := u.Bid(g.ID, p1.ID, 300); err != nil {
		t.Fatalf("Bid(p1, 300) error = %v", err)
	}
	// Ставка не выше текущего максимума отклоняется.
	if _, err := u.Bid(g.ID, p2.ID, 300); err == nil {
		t.Fatalf("Bid(p2, 300) should fail, must beat current max")
	}
	if _, err := u.Bid(g.ID, p2.ID, 400); err != nil {
		t.Fatalf("Bid(p2, 400) error = %v", err)
	}
	if _, err := u.PassBid(g.ID, p1.ID); err != nil {
		t.Fatalf("PassBid(p1) error = %v", err)
	}
	// Торги не завершены, пока лидер (p2) сам не подтвердит свою ставку "пасом".
	if g.State != domain.StateBidding {
		t.Fatalf("State = %v, want %v (p2 hasn't passed yet)", g.State, domain.StateBidding)
	}
	if _, err := u.PassBid(g.ID, p2.ID); err != nil {
		t.Fatalf("PassBid(p2) error = %v", err)
	}
	if g.State != domain.StateAnswering || g.AnsweringPlayerID != p2.ID {
		t.Fatalf("after resolve: state=%v answering=%v, want %v", g.State, g.AnsweringPlayerID, p2.ID)
	}
	if g.WinningBid != 400 {
		t.Fatalf("WinningBid = %d, want 400", g.WinningBid)
	}

	if _, err := u.Judge(g.ID, true); err != nil {
		t.Fatalf("Judge() error = %v", err)
	}
	if p2.Score != 900 {
		t.Errorf("p2.Score = %d, want 900", p2.Score)
	}
	if g.CurrentPickerID != p2.ID {
		t.Errorf("CurrentPickerID = %v, want %v (winner answered correctly)", g.CurrentPickerID, p2.ID)
	}
}

func TestStake_AllPassFallsBackToPicker(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	giveScore(p1, 500)
	giveScore(p2, 500)
	picker := g.CurrentPickerID

	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0} // price 300
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}

	if _, err := u.PassBid(g.ID, p1.ID); err != nil {
		t.Fatalf("PassBid(p1) error = %v", err)
	}
	if _, err := u.PassBid(g.ID, p2.ID); err != nil {
		t.Fatalf("PassBid(p2) error = %v", err)
	}

	if g.State != domain.StateAnswering || g.AnsweringPlayerID != picker {
		t.Fatalf("after all pass: state=%v answering=%v, want picker %v", g.State, g.AnsweringPlayerID, picker)
	}
	if g.WinningBid != 300 {
		t.Fatalf("WinningBid = %d, want 300 (nominal)", g.WinningBid)
	}
}

func TestStake_IneligiblePlayerCannotBid(t *testing.T) {
	u, g, p1, _ := newTestGame(t)
	// p1.Score == 0 по умолчанию, меньше номинала 300.

	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if _, err := u.Bid(g.ID, p1.ID, 300); err == nil {
		t.Fatalf("Bid() should fail for player without enough score")
	}
}

func TestStake_WrongAnswerClosesImmediately(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	giveScore(p1, 500)
	giveScore(p2, 500)

	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if _, err := u.Bid(g.ID, p1.ID, 300); err != nil {
		t.Fatalf("Bid(p1) error = %v", err)
	}
	if _, err := u.PassBid(g.ID, p2.ID); err != nil {
		t.Fatalf("PassBid(p2) error = %v", err)
	}
	if _, err := u.PassBid(g.ID, p1.ID); err != nil {
		t.Fatalf("PassBid(p1) error = %v", err)
	}
	if g.AnsweringPlayerID != p1.ID {
		t.Fatalf("AnsweringPlayerID = %v, want %v", g.AnsweringPlayerID, p1.ID)
	}

	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatalf("Judge(false) error = %v", err)
	}
	if p1.Score != 200 { // 500 - 300
		t.Errorf("p1.Score = %d, want 200", p1.Score)
	}
	if g.State != domain.StateRoundBoard {
		t.Errorf("State = %v, want %v (no retry for stake questions)", g.State, domain.StateRoundBoard)
	}
	if !g.Asked[ref] {
		t.Errorf("stake question should be closed after a single wrong answer")
	}
}

func TestSecret_CannotAssignToPicker(t *testing.T) {
	u, g, _, _ := newTestGame(t)
	picker := g.CurrentPickerID

	ref := domain.QuestionRef{Round: 0, Theme: 3, Question: 0} // "secret", price 200
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}
	if g.State != domain.StateSecretPicking {
		t.Fatalf("State = %v, want %v", g.State, domain.StateSecretPicking)
	}

	if _, err := u.AssignSecret(g.ID, picker); err == nil {
		t.Fatalf("AssignSecret(picker) should fail: can't assign to self")
	}
}

func TestSecret_AssignAndAnswer(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	picker := g.CurrentPickerID
	other := p1
	if picker == p1.ID {
		other = p2
	}

	ref := domain.QuestionRef{Round: 0, Theme: 3, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatalf("SelectQuestion() error = %v", err)
	}

	if _, err := u.AssignSecret(g.ID, other.ID); err != nil {
		t.Fatalf("AssignSecret() error = %v", err)
	}
	if g.State != domain.StateAnswering || g.AnsweringPlayerID != other.ID {
		t.Fatalf("after assign: state=%v answering=%v, want %v", g.State, g.AnsweringPlayerID, other.ID)
	}

	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatalf("Judge(false) error = %v", err)
	}
	if other.Score != -200 {
		t.Errorf("other.Score = %d, want -200", other.Score)
	}
	if g.State != domain.StateRoundBoard {
		t.Errorf("State = %v, want %v (no retry for secret questions)", g.State, domain.StateRoundBoard)
	}
}

func TestSelectQuestion_RepeatClickIsHarmless(t *testing.T) {
	u, g, _, _ := newTestGame(t)
	ref := domain.QuestionRef{Round: 0, Theme: 0, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatal(err)
	}
	// Тот же вопрос ещё раз — не ошибка, состояние не меняется.
	if got, err := u.SelectQuestion(g.ID, ref); err != nil || got == nil || g.State != domain.StateQuestionShown {
		t.Fatalf("repeat SelectQuestion = %v, %v; state %v", got, err, g.State)
	}
	// Другой вопрос, пока открыт этот, — понятная ошибка.
	other := domain.QuestionRef{Round: 0, Theme: 1, Question: 0}
	if _, err := u.SelectQuestion(g.ID, other); err != ErrQuestionOpen {
		t.Fatalf("SelectQuestion(other) error = %v, want ErrQuestionOpen", err)
	}
	if *g.Current != ref {
		t.Fatalf("current question changed to %+v", *g.Current)
	}
}
