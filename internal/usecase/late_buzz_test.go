package usecase

import (
	"testing"
	"time"

	"sigame/internal/domain"
)

func TestBuzz_LatePressIsRemembered(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	now := time.Unix(1000, 0)
	u.(*gameUseCase).now = func() time.Time { return now }

	if _, err := u.SelectQuestion(g.ID, domain.QuestionRef{}); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	now = now.Add(300 * time.Millisecond)
	if _, err := u.Buzz(g.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	if g.AnsweringPlayerID != p1.ID {
		t.Fatalf("answering = %s, want %s", g.AnsweringPlayerID, p1.ID)
	}
	if g.Buzz == nil || !g.Buzz.Late[p2.ID] || g.Buzz.Late[p1.ID] {
		t.Fatalf("late = %+v, want only p2", g.Buzz)
	}

	// Ведущий оценил — подсветка опоздавших гаснет.
	if _, err := u.Judge(g.ID, false); err != nil {
		t.Fatal(err)
	}
	if g.Buzz != nil {
		t.Fatalf("Buzz = %+v after judge, want nil", g.Buzz)
	}
}

func TestBuzz_TooLatePressIsIgnored(t *testing.T) {
	u, g, p1, p2 := newTestGame(t)
	now := time.Unix(1000, 0)
	u.(*gameUseCase).now = func() time.Time { return now }

	if _, err := u.SelectQuestion(g.ID, domain.QuestionRef{}); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Buzz(g.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	now = now.Add(domain.BuzzLateWindow + time.Millisecond)
	if _, err := u.Buzz(g.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	if g.Buzz.Late[p2.ID] {
		t.Fatal("press after the window must not count as late")
	}
}
