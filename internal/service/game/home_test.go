package gamesvc_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	gamesvc "github.com/Jarimnark/sugar-cane-service/internal/service/game"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type homeQuerier struct {
	sqlcgen.Querier
	games      []sqlcgen.Game
	stateCalls int
}

func (q *homeQuerier) GetHomeTrendingRecent(context.Context, int32) ([]sqlcgen.Game, error) {
	return q.games, nil
}
func (q *homeQuerier) GetHomeMostLiked(context.Context, int32) ([]sqlcgen.Game, error) {
	return q.games[:1], nil
}
func (q *homeQuerier) GetHomeNew(context.Context, int32) ([]sqlcgen.Game, error) { return nil, nil }
func (q *homeQuerier) GetViewerGameState(_ context.Context, p sqlcgen.GetViewerGameStateParams) ([]sqlcgen.GetViewerGameStateRow, error) {
	q.stateCalls++
	rows := make([]sqlcgen.GetViewerGameStateRow, 0, len(p.GameIds))
	for i, id := range p.GameIds {
		rows = append(rows, sqlcgen.GetViewerGameStateRow{GameID: id, Liked: i == 0, Saved: i == 1})
	}
	return rows, nil
}

func uuidN(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{15: n}, Valid: true} }

func TestHome_ViewerGetsLikedAndSaved(t *testing.T) {
	q := &homeQuerier{games: []sqlcgen.Game{{ID: uuidN(1), Name: "a"}, {ID: uuidN(2), Name: "b"}}}
	svc := gamesvc.New(&mockGameRepo{}, nil, q)

	resp, err := svc.Home(context.Background(), uuidN(9))
	if err != nil {
		t.Fatal(err)
	}
	if q.stateCalls != 1 {
		t.Fatalf("want one state query for all rows, got %d", q.stateCalls)
	}
	a, b := resp.Trending[0], resp.Trending[1]
	if a.Liked == nil || !*a.Liked || *a.Saved || b.Saved == nil || !*b.Saved {
		t.Fatalf("unexpected state: a=%v/%v b=%v/%v", a.Liked, a.Saved, b.Liked, b.Saved)
	}
	if m := resp.MostLiked[0]; m.Liked == nil || !*m.Liked {
		t.Fatal("the same game in another row must get the same state")
	}
}

func TestHome_GuestGetsNoState(t *testing.T) {
	q := &homeQuerier{games: []sqlcgen.Game{{ID: uuidN(1), Name: "a"}}}
	resp, err := gamesvc.New(&mockGameRepo{}, nil, q).Home(context.Background(), pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if q.stateCalls != 0 || resp.Trending[0].Liked != nil {
		t.Fatal("guests must not trigger the state query or get liked/saved")
	}
}
