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

func TestStake_SealedBidsHighestAnswers(t *testing.T) {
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

	// Ставка ниже номинала или больше очков — нельзя.
	if _, err := u.Bid(g.ID, p1.ID, 200); err == nil {
		t.Fatal("bid below the price accepted")
	}
	if _, err := u.Bid(g.ID, p1.ID, 600); err == nil {
		t.Fatal("bid above the score accepted")
	}
	if _, err := u.Bid(g.ID, p1.ID, 450); err != nil {
		t.Fatalf("Bid(p1, 450) error = %v", err)
	}
	// Один ход на игрока: ни второй ставки, ни паса после ставки.
	if _, err := u.Bid(g.ID, p1.ID, 500); err == nil {
		t.Fatal("second bid accepted")
	}
	if _, err := u.PassBid(g.ID, p1.ID); err == nil {
		t.Fatal("pass after a bid accepted")
	}
	// Ставка меньше чужой — можно: торги вслепую, перебивать не нужно.
	if g.State != domain.StateBidding {
		t.Fatalf("resolved before everyone moved: %v", g.State)
	}
	if _, err := u.Bid(g.ID, p2.ID, 400); err != nil {
		t.Fatalf("Bid(p2, 400) error = %v", err)
	}
	if g.State != domain.StateAnswering || g.AnsweringPlayerID != p1.ID || g.WinningBid != 450 {
		t.Fatalf("after reveal: state=%v answering=%v bid=%d, want p1 for 450", g.State, g.AnsweringPlayerID, g.WinningBid)
	}
	if a := g.Auction; a == nil || a.WinnerID != p1.ID || a.Amount != 450 || a.Bids[p2.ID] != 400 {
		t.Fatalf("auction = %+v", g.Auction)
	}

	if _, err := u.Judge(g.ID, true); err != nil {
		t.Fatalf("Judge() error = %v", err)
	}
	if p1.Score != 950 {
		t.Errorf("p1.Score = %d, want 950", p1.Score)
	}
	if g.Auction != nil {
		t.Errorf("auction result kept after the question closed")
	}
}

func TestStake_TieGoesToEarlierBid(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	giveScore(p1, 500)
	giveScore(p2, 500)
	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Bid(g.ID, p2.ID, 400); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Bid(g.ID, p1.ID, 400); err != nil {
		t.Fatal(err)
	}
	if g.AnsweringPlayerID != p2.ID {
		t.Fatalf("tie went to %v, want the earlier bidder p2", g.AnsweringPlayerID)
	}
}

func TestStake_DisconnectedBidderAndHostClose(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	giveScore(p1, 500)
	giveScore(p2, 500)
	ref := domain.QuestionRef{Round: 0, Theme: 2, Question: 0}
	if _, err := u.SelectQuestion(g.ID, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Bid(g.ID, p1.ID, 350); err != nil {
		t.Fatal(err)
	}
	// p2 закрыл вкладку — его не ждём.
	if _, err := u.Disconnect(g.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateAnswering || g.AnsweringPlayerID != p1.ID {
		t.Fatalf("state=%v answering=%v after disconnect", g.State, g.AnsweringPlayerID)
	}

	// Ведущий может вскрыть ставки, не дожидаясь задумавшихся.
	u2, g2, q1, q2 := newTestGame(t)
	giveScore(q1, 500)
	giveScore(q2, 500) // q2 ещё думает
	if _, err := u2.SelectQuestion(g2.ID, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := u2.Bid(g2.ID, q1.ID, 500); err != nil {
		t.Fatal(err)
	}
	if _, err := u2.CloseBidding(g2.ID); err != nil {
		t.Fatal(err)
	}
	if g2.AnsweringPlayerID != q1.ID || g2.WinningBid != 500 {
		t.Fatalf("after host close: answering=%v bid=%d", g2.AnsweringPlayerID, g2.WinningBid)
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
