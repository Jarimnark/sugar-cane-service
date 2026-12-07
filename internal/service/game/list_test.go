package gamesvc_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	gamesvc "github.com/Jarimnark/sugar-cane-service/internal/service/game"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

type listQuerier struct {
	homeQuerier
	got  sqlcgen.ListGamesFilteredParams
	rows []sqlcgen.ListGamesFilteredRow
}

func (q *listQuerier) ListGamesFiltered(_ context.Context, p sqlcgen.ListGamesFilteredParams) ([]sqlcgen.ListGamesFilteredRow, error) {
	q.got = p
	return q.rows, nil
}

func TestList_NormalisesFiltersAndReturnsTotal(t *testing.T) {
	q := &listQuerier{rows: []sqlcgen.ListGamesFilteredRow{
		{Game: sqlcgen.Game{ID: uuidN(1), Name: "a"}, Total: 42},
		{Game: sqlcgen.Game{ID: uuidN(2), Name: "b"}, Total: 42},
	}}
	resp, err := gamesvc.New(&mockGameRepo{}, nil, q).List(context.Background(), gamedto.ListRequest{
		Genres: []string{" Puzzle ", "puzzle", "", "action"},
		Q:      "100%_off",
		Page:   3,
		Limit:  10,
		Sort:   "bogus",
	}, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 42 || len(resp.Items) != 2 {
		t.Fatalf("total/items = %d/%d", resp.Total, len(resp.Items))
	}
	p := q.got
	if len(p.Genres) != 2 || p.Genres[0] != "puzzle" || p.Genres[1] != "action" {
		t.Fatalf("genres not cleaned: %q", p.Genres)
	}
	if p.Platforms == nil || len(p.Platforms) != 0 {
		t.Fatal("empty filters must be empty arrays, not nil")
	}
	if p.Q != `100\%\_off` {
		t.Fatalf("q not LIKE-escaped: %q", p.Q)
	}
	if p.RowOffset != 20 || p.RowLimit != 10 || p.Sort != "popular" {
		t.Fatalf("paging/sort = %d/%d/%s", p.RowOffset, p.RowLimit, p.Sort)
	}
}

func TestList_EmptyResultHasZeroTotal(t *testing.T) {
	resp, err := gamesvc.New(&mockGameRepo{}, nil, &listQuerier{}).List(context.Background(), gamedto.ListRequest{}, uuidN(9))
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 0 || resp.Items == nil {
		t.Fatalf("want total 0 and an empty (non-nil) list, got %d %v", resp.Total, resp.Items)
	}
}
