package usecase

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/repository"
)

func newLobby(t *testing.T) (GameUseCase, *domain.Game) {
	t.Helper()
	u := NewGameUseCase(repository.NewFilePackRepository("../pack/example"))
	g, err := u.CreateGame("halloween", "host-session")
	if err != nil {
		t.Fatalf("CreateGame() error = %v", err)
	}
	return u, g
}

func playersOf(g *domain.Game) int { return len(g.Players) - 1 } // минус ведущий

func TestJoinGame_SameSessionReturnsSamePlayer(t *testing.T) {
	u, g := newLobby(t)

	p1, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Петя", "phone")
	if err != nil {
		t.Fatalf("JoinGame() error = %v", err)
	}
	p1.Score = 300
	_, _ = u.Disconnect(g.ID, p1.ID)

	// Перезагрузка страницы 300 раз с одного телефона — всё тот же игрок.
	for i := 0; i < 300; i++ {
		p, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Петя", "phone")
		if err != nil {
			t.Fatalf("rejoin #%d error = %v", i, err)
		}
		if p.ID != p1.ID {
			t.Fatalf("rejoin #%d created a new player", i)
		}
	}
	if n := playersOf(g); n != 1 {
		t.Fatalf("players = %d, want 1", n)
	}
	if !p1.Connected || p1.Score != 300 {
		t.Errorf("after rejoin: connected=%v score=%d, want true 300", p1.Connected, p1.Score)
	}

	// Пустое имя при повторном входе не затирает старое, новое — заменяет.
	if p, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "  ", "phone"); p.Name != "Петя" {
		t.Errorf("name after empty rejoin = %q", p.Name)
	}
	if p, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "Пётр", "phone"); p.Name != "Пётр" {
		t.Errorf("name after rename = %q", p.Name)
	}

	if _, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Вася", "laptop"); err != nil {
		t.Fatalf("another device: %v", err)
	}
	if n := playersOf(g); n != 2 {
		t.Fatalf("players = %d, want 2", n)
	}
}

func TestJoinGame_PlayerValidation(t *testing.T) {
	u, g := newLobby(t)

	if _, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Петя", ""); err != ErrNoSession {
		t.Errorf("no session: err = %v, want ErrNoSession", err)
	}
	if _, _, err := u.JoinGame(g.Code, domain.RolePlayer, "   ", "phone"); err != ErrEmptyName {
		t.Errorf("empty name: err = %v, want ErrEmptyName", err)
	}
	if _, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Ведущий", "host-session"); err != ErrHostAsPlayer {
		t.Errorf("host as player: err = %v, want ErrHostAsPlayer", err)
	}
	p, _, err := u.JoinGame(g.Code, domain.RolePlayer, "ОченьДлинноеИмяКотороеНеПомещаетсяВКарточку", "phone")
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(p.Name)); n != MaxNameLength {
		t.Errorf("name length = %d, want %d", n, MaxNameLength)
	}
}

func TestJoinGame_HostOnlyFromOwnSession(t *testing.T) {
	u, g := newLobby(t)

	if _, _, err := u.JoinGame(g.Code, domain.RoleHost, "", "stranger"); err != ErrNotHost {
		t.Errorf("stranger as host: err = %v, want ErrNotHost", err)
	}
	host, _, err := u.JoinGame(g.Code, domain.RoleHost, "", "host-session")
	if err != nil || host.ID != g.HostID {
		t.Errorf("host rejoin: host=%v err=%v", host, err)
	}
	if _, err := u.CreateGame("halloween", ""); err != ErrNoSession {
		t.Errorf("CreateGame without session: err = %v, want ErrNoSession", err)
	}
}

func TestSetAvatar_UpdatesPlayersOfSession(t *testing.T) {
	u, g := newLobby(t)
	p1, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "Петя", "phone")
	p2, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "Вася", "laptop")

	changed := u.SetAvatar("phone", "/avatars/abc.jpg")
	if len(changed) != 1 || changed[0] != g {
		t.Fatalf("changed games = %v, want [g]", changed)
	}
	if p1.AvatarURL != "/avatars/abc.jpg" || p2.AvatarURL != "" {
		t.Errorf("avatars: p1=%q p2=%q", p1.AvatarURL, p2.AvatarURL)
	}
	if got := u.SetAvatar("host-session", "/avatars/x.jpg"); len(got) != 0 {
		t.Errorf("host must not get an avatar, changed = %v", got)
	}
}

func TestJoinGame_EmptyCodeJoinsCurrentGame(t *testing.T) {
	u := NewGameUseCase(repository.NewFilePackRepository("../pack/example"))

	if _, _, err := u.JoinGame("", domain.RolePlayer, "Петя", "phone"); err != ErrNoGame {
		t.Fatalf("before any game: err = %v, want ErrNoGame", err)
	}

	first, _ := u.CreateGame("halloween", "host-session")
	second, _ := u.CreateGame("halloween", "host-session")

	_, g, err := u.JoinGame("", domain.RolePlayer, "Петя", "phone")
	if err != nil {
		t.Fatalf("JoinGame(\"\") error = %v", err)
	}
	if g != second || g == first {
		t.Errorf("joined game %s, want the latest one %s", g.ID, second.ID)
	}
	if _, g, err := u.JoinGame("", domain.RoleHost, "", "host-session"); err != nil || g != second {
		t.Errorf("host rejoin without code: g=%v err=%v", g, err)
	}
}

func TestJoinGame_PlayerColorsDistinctAndStable(t *testing.T) {
	u, g := newLobby(t)
	seen := map[int]bool{}
	var first *domain.Player
	for i, sess := range []string{"a", "b", "c", "d", "e", "f"} {
		p, _, err := u.JoinGame(g.Code, domain.RolePlayer, "Игрок", sess)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = p
		}
		if seen[p.Color] {
			t.Fatalf("player %d got a repeated color %d", i, p.Color)
		}
		seen[p.Color] = true
	}
	if again, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "", "a"); again.Color != first.Color {
		t.Errorf("rejoin changed color: %d -> %d", first.Color, again.Color)
	}
}
