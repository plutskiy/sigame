package usecase

import "testing"

func TestSetPaused_OnlyDuringGame(t *testing.T) {
	u, g, _, _ := newTestGame(t)
	if _, err := u.SetPaused(g.ID, true); err != nil || !g.Paused {
		t.Fatalf("SetPaused(true) = %v, paused = %v", err, g.Paused)
	}
	if _, err := u.SetPaused(g.ID, false); err != nil || g.Paused {
		t.Fatalf("SetPaused(false) = %v, paused = %v", err, g.Paused)
	}

	lobby, err := u.CreateGame("halloween", "other-host")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.SetPaused(lobby.ID, true); err == nil {
		t.Fatal("pause in lobby must fail")
	}
}

func TestSetScore_HostCorrectsScore(t *testing.T) {
	u, g, p1, _ := newTestGame(t)
	if _, err := u.SetScore(g.ID, p1.ID, -250); err != nil || p1.Score != -250 {
		t.Fatalf("SetScore = %v, score = %d", err, p1.Score)
	}
	if _, err := u.SetScore(g.ID, g.HostID, 100); err == nil {
		t.Fatal("host has no score")
	}
	if _, err := u.SetScore(g.ID, p1.ID, ScoreLimit+1); err == nil {
		t.Fatal("score above limit must fail")
	}
}
