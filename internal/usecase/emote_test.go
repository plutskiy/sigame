package usecase

import (
	"testing"
	"time"

	"sigame/internal/domain"
)

func TestEmote_ShownAndRateLimited(t *testing.T) {
	u, g, p1, _ := newTestGame(t)
	now := time.Date(2026, 10, 31, 20, 0, 0, 0, time.UTC)
	u.(*gameUseCase).now = func() time.Time { return now }

	got, err := u.Emote(g.ID, p1.ID, "😂")
	if err != nil || got == nil {
		t.Fatalf("Emote() = %v, %v; want game", got, err)
	}
	if p1.Emote != "😂" || p1.EmoteSeq != 1 {
		t.Fatalf("emote = %q seq %d, want 😂 seq 1", p1.Emote, p1.EmoteSeq)
	}

	// Слишком часто — отбрасывается без ошибки и без рассылки.
	now = now.Add(domain.EmoteCooldown / 2)
	if got, err := u.Emote(g.ID, p1.ID, "😱"); err != nil || got != nil {
		t.Fatalf("Emote() during cooldown = %v, %v; want nil, nil", got, err)
	}
	if p1.Emote != "😂" {
		t.Fatalf("emote changed during cooldown to %q", p1.Emote)
	}

	// После паузы та же эмоция ещё раз — новый номер, чтобы клиенты её показали снова.
	now = now.Add(domain.EmoteCooldown)
	if _, err := u.Emote(g.ID, p1.ID, "😂"); err != nil {
		t.Fatal(err)
	}
	if p1.EmoteSeq != 2 {
		t.Fatalf("seq = %d, want 2", p1.EmoteSeq)
	}
}

func TestEmote_RejectsUnknownEmoteAndHost(t *testing.T) {
	u, g, p1, _ := newTestGame(t)
	if _, err := u.Emote(g.ID, p1.ID, "<script>"); err == nil {
		t.Fatal("unknown emote accepted")
	}
	if _, err := u.Emote(g.ID, g.HostID, "😂"); err == nil {
		t.Fatal("host emote accepted")
	}
}

func TestEmote_AcceptsCustomReactions(t *testing.T) {
	u, g, p1, _ := newTestGame(t)
	u.(*gameUseCase).customEmote = func(e string) bool { return e == "r:0123456789abcdef" }
	if _, err := u.Emote(g.ID, p1.ID, "r:0123456789abcdef"); err != nil {
		t.Fatalf("Emote(custom) error = %v", err)
	}
	if !u.IsHostSession("host-session") || u.IsHostSession("session-1") || u.IsHostSession("") {
		t.Fatal("IsHostSession() mismatch")
	}
}
