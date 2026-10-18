package ws

import (
	"testing"

	"sigame/internal/domain"
	"sigame/internal/repository"
	"sigame/internal/usecase"
)

// Торги вслепую: до вскрытия сумму ставки видят только сам игрок и ведущий.
func TestBuildView_HidesOtherBids(t *testing.T) {
	u := usecase.NewGameUseCase(repository.NewFilePackRepository("../../pack/example"))
	g, err := u.CreateGame("halloween", "host")
	if err != nil {
		t.Fatal(err)
	}
	p1, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "Петя", "s1")
	p2, _, _ := u.JoinGame(g.Code, domain.RolePlayer, "Вася", "s2")
	p1.Score, p2.Score = 500, 500
	if _, err := u.StartGame(g.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := u.SelectQuestion(g.ID, domain.QuestionRef{Round: 0, Theme: 2, Question: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Bid(g.ID, p1.ID, 450); err != nil {
		t.Fatal(err)
	}
	amount := func(v GameView) (int, bool) {
		for _, b := range v.Bidding.Bidders {
			if b.PlayerID == p1.ID {
				return b.Amount, b.Bid
			}
		}
		return -1, false
	}
	if a, bid := amount(BuildView(g, domain.RolePlayer, p2.ID)); a != 0 || !bid {
		t.Fatalf("other player sees amount %d (bid=%v), want hidden but marked", a, bid)
	}
	if a, _ := amount(BuildView(g, domain.RoleDisplay, "")); a != 0 {
		t.Fatalf("display sees amount %d before reveal", a)
	}
	if a, _ := amount(BuildView(g, domain.RolePlayer, p1.ID)); a != 450 {
		t.Fatalf("bidder sees %d, want own 450", a)
	}
	if a, _ := amount(BuildView(g, domain.RoleHost, g.HostID)); a != 450 {
		t.Fatalf("host sees %d, want 450", a)
	}
	// После вскрытия итог виден всем.
	if _, err := u.PassBid(g.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	v := BuildView(g, domain.RoleDisplay, "")
	if v.Auction == nil || v.Auction.WinnerID != p1.ID || v.Auction.Amount != 450 || len(v.Auction.Bids) != 2 {
		t.Fatalf("auction view = %+v", v.Auction)
	}
}
