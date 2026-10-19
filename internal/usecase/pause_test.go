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
