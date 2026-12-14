package main

// TEMPORARY: DB adapter for the MCP sampling tools (internal/mcp/hopbu/sample.go).
// Remove together with those tools.

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jarimnark/sugar-cane-service/internal/mcp/hopbu"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type mcpSampler struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func (m mcpSampler) ListStats(ctx context.Context, limit int) ([]hopbu.GameStats, error) {
	rows, err := m.q.SampleListGameStats(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("list game stats: %w", err)
	}
	out := make([]hopbu.GameStats, 0, len(rows))
	for _, r := range rows {
		out = append(out, hopbu.GameStats{
			ID: uuidString(r.ID), Slug: r.Slug, Name: r.Name, Status: r.Status,
			LikeCount: int(r.LikeCount), VisitCount: int(r.VisitCount), Views7d: int(r.Views7d),
		})
	}
	return out, nil
}

func (m mcpSampler) GetStats(ctx context.Context, ref string) (*hopbu.GameStats, error) {
	r, err := m.q.SampleGetGameStats(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("no game with id or slug %q", ref)
	}
	if err != nil {
		return nil, fmt.Errorf("get game stats: %w", err)
	}
	return &hopbu.GameStats{
		ID: uuidString(r.ID), Slug: r.Slug, Name: r.Name, Status: r.Status,
		LikeCount: int(r.LikeCount), VisitCount: int(r.VisitCount),
		Views7d: int(r.Views7d), SampleViews: int(r.SampleViews),
	}, nil
}

func (m mcpSampler) AdjustLikes(ctx context.Context, gameID string, delta int) error {
	id, err := parseUUID(gameID)
	if err != nil {
		return err
	}
	return m.q.SampleAdjustLikeCount(ctx, sqlcgen.SampleAdjustLikeCountParams{ID: id, Delta: int32(delta)})
}

func (m mcpSampler) AdjustVisits(ctx context.Context, gameID string, delta, spreadHours int) error {
	id, err := parseUUID(gameID)
	if err != nil {
		return err
	}
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	q := m.q.WithTx(tx)

	if err := q.SampleAdjustVisitCount(ctx, sqlcgen.SampleAdjustVisitCountParams{ID: id, Delta: int32(delta)}); err != nil {
		return fmt.Errorf("adjust visit_count: %w", err)
	}
	if delta > 0 {
		_, err = q.SampleInsertViewEvents(ctx, sqlcgen.SampleInsertViewEventsParams{
			GameID: id, SpreadHours: int32(spreadHours), N: int32(delta)})
	} else {
		_, err = q.SampleDeleteViewEvents(ctx, sqlcgen.SampleDeleteViewEventsParams{GameID: id, N: int32(-delta)})
	}
	if err != nil {
		return fmt.Errorf("sample view events: %w", err)
	}
	return tx.Commit(ctx)
}

func parseUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		return id, fmt.Errorf("invalid game id %q", s)
	}
	return id, nil
}

func uuidString(id pgtype.UUID) string {
	v, _ := id.Value()
	s, _ := v.(string)
	return s
}
