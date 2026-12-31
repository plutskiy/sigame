package usecase

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/pack"
)

// allRef — вопрос для всех из примера пака («Проклятые сокровища», 200).
var allRef = domain.QuestionRef{Round: 0, Theme: 2, Question: 1}

func TestAll_WriteRevealJudgeClose(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	if q := g.Question(allRef); q == nil || q.Type != pack.QuestionAll {
		t.Fatalf("pack has no all-question at %+v", allRef)
	}
	if _, err := u.SelectQuestion(g.ID, allRef); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateAllWriting || len(g.All.Order) != 2 {
		t.Fatalf("state=%v order=%v", g.State, g.All)
	}
	// Порядок открытия — как карточки: по имени (Вася, Петя).
	if g.All.Order[0] != p2.ID {
		t.Fatalf("order = %v, want Вася first", g.All.Order)
	}

	if _, err := u.SubmitAnswer(g.ID, p1.ID, "   "); err == nil {
		t.Fatal("empty answer accepted")
	}
	if _, err := u.SubmitAnswer(g.ID, p1.ID, "репа"); err != nil {
		t.Fatal(err)
	}
	// Ответ можно поправить, пока пишут остальные.
	if _, err := u.SubmitAnswer(g.ID, p1.ID, "тыква"); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateAllWriting {
		t.Fatal("moved to reveal before everyone answered")
	}
	if _, err := u.SubmitAnswer(g.ID, p2.ID, "кабачок"); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateAllReveal {
		t.Fatalf("state = %v, want reveal after all answered", g.State)
	}
	if _, err := u.SubmitAnswer(g.ID, p2.ID, "тыква"); err == nil {
		t.Fatal("answer changed after reveal started")
	}

	if _, err := u.JudgeAnswer(g.ID, true); err == nil {
		t.Fatal("judged before any answer was revealed")
	}
	if _, err := u.RevealNext(g.ID); err != nil { // Вася
		t.Fatal(err)
	}
	if _, err := u.RevealNext(g.ID); err == nil {
		t.Fatal("revealed the next answer before judging the open one")
	}
	if _, err := u.JudgeAnswer(g.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := u.CloseAll(g.ID); err == nil {
		t.Fatal("closed with unjudged answers")
	}
	if _, err := u.RevealNext(g.ID); err != nil { // Петя
		t.Fatal(err)
	}
	if _, err := u.JudgeAnswer(g.ID, true); err != nil {
		t.Fatal(err)
	}
	if p1.Score != 200 || p2.Score != 0 {
		t.Fatalf("scores = %d/%d, want 200/0", p1.Score, p2.Score)
	}
	if _, err := u.CloseAll(g.ID); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateRoundBoard || !g.Asked[allRef] || g.All != nil {
		t.Fatalf("state=%v asked=%v", g.State, g.Asked[allRef])
	}
}

func TestAll_HostCanRevealEarlyAndOfflineIsNotAwaited(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	if _, err := u.SelectQuestion(g.ID, allRef); err != nil {
		t.Fatal(err)
	}
	if _, err := u.SubmitAnswer(g.ID, p1.ID, "тыква"); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Disconnect(g.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	if g.State != domain.StateAllReveal {
		t.Fatalf("state = %v, want reveal once the only other player left", g.State)
	}

	u2, g2, _, _ := newTestGame(t)
	if _, err := u2.SelectQuestion(g2.ID, allRef); err != nil {
		t.Fatal(err)
	}
	if _, err := u2.StartReveal(g2.ID); err != nil {
		t.Fatal(err)
	}
	if g2.State != domain.StateAllReveal {
		t.Fatalf("state = %v after host StartReveal", g2.State)
	}
}
