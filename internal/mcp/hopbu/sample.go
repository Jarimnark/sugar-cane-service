package hopbu

// TEMPORARY: tools to add or remove sample likes and visits on any game so
// rankings (Most liked, Popular, Trending) can be tested with realistic
// numbers. Remove this file, its wiring in cmd/api/mcp_sample.go and
// db/queries/sample_stats.sql once sampling is done.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Jarimnark/sugar-cane-service/internal/mcp"
)

// MaxSampleCount caps one add/remove call.
const MaxSampleCount = 100000

// GameStats is one game's counters.
type GameStats struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	LikeCount   int    `json:"like_count"`
	VisitCount  int    `json:"visit_count"`
	Views7d     int    `json:"views_7d"`
	SampleViews int    `json:"sample_views,omitempty"`
}

// Sampler changes game counters directly. ref is a game id or slug.
type Sampler interface {
	ListStats(ctx context.Context, limit int) ([]GameStats, error)
	GetStats(ctx context.Context, ref string) (*GameStats, error)
	// AdjustLikes adds delta (may be negative) to like_count, floored at 0.
	AdjustLikes(ctx context.Context, gameID string, delta int) error
	// AdjustVisits adds delta to visit_count, floored at 0. When adding it
	// also records delta sample view events spread over spreadHours; when
	// removing it deletes up to -delta of the game's sample view events.
	AdjustVisits(ctx context.Context, gameID string, delta, spreadHours int) error
}

type sampleArgs struct {
	Game        string `json:"game"`
	Action      string `json:"action"`
	Count       int    `json:"count"`
	SpreadHours int    `json:"spread_hours"`
}

func sampleTools(s Sampler) []mcp.Tool {
	if s == nil {
		return nil
	}
	adjustSchema := func(extra map[string]any) map[string]any {
		props := map[string]any{
			"game": prop("string", "Game id or slug (see sample_list_game_stats). Any game, not only the account's."),
			"action": map[string]any{
				"type": "string", "enum": []string{"add", "remove"},
				"description": "add or remove.",
			},
			"count": map[string]any{
				"type": "integer", "minimum": 1, "maximum": MaxSampleCount,
				"description": "How many to add or remove. Counts never go below 0.",
			},
		}
		for k, v := range extra {
			props[k] = v
		}
		return objectSchema(props, "game", "action", "count")
	}

	return []mcp.Tool{
		{
			Name:        "sample_list_game_stats",
			Description: "TEST ONLY. List games (published first) with like_count, visit_count and views in the last 7 days.",
			InputSchema: objectSchema(map[string]any{
				"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 500, "description": "Max games (default 100)."},
			}),
			Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
				var a struct {
					Limit int `json:"limit"`
				}
				_ = json.Unmarshal(args, &a)
				if a.Limit <= 0 || a.Limit > 500 {
					a.Limit = 100
				}
				return s.ListStats(ctx, a.Limit)
			},
		},
		{
			Name: "sample_adjust_likes",
			Description: "TEST ONLY. Add or remove sample likes on a game by changing its like_count (drives Most liked). " +
				"No user like rows are created. Returns the game's counters after the change.",
			InputSchema: adjustSchema(nil),
			Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
				g, delta, a, err := parseSample(ctx, s, args)
				if err != nil {
					return nil, err
				}
				if err := s.AdjustLikes(ctx, g.ID, delta); err != nil {
					return nil, err
				}
				return sampleResult(ctx, s, g, a)
			},
		},
		{
			Name: "sample_adjust_visits",
			Description: "TEST ONLY. Add or remove sample visits on a game. Changes visit_count (drives Popular) and, " +
				"when adding, records that many view events so 7-day Trending moves too; removing deletes the sample view events. " +
				"Returns the game's counters after the change.",
			InputSchema: adjustSchema(map[string]any{
				"spread_hours": map[string]any{
					"type": "integer", "minimum": 0, "maximum": 720,
					"description": "When adding: spread the view events at random over the last N hours (default 0 = now). Use 168+ to put some outside the 7-day Trending window.",
				},
			}),
			Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
				g, delta, a, err := parseSample(ctx, s, args)
				if err != nil {
					return nil, err
				}
				if a.SpreadHours < 0 || a.SpreadHours > 720 {
					return nil, errors.New("spread_hours must be 0-720")
				}
				if err := s.AdjustVisits(ctx, g.ID, delta, a.SpreadHours); err != nil {
					return nil, err
				}
				return sampleResult(ctx, s, g, a)
			},
		},
	}
}

func parseSample(ctx context.Context, s Sampler, raw json.RawMessage) (*GameStats, int, sampleArgs, error) {
	var a sampleArgs
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, 0, a, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.Game == "" {
		return nil, 0, a, errors.New("game is required")
	}
	if a.Count < 1 || a.Count > MaxSampleCount {
		return nil, 0, a, fmt.Errorf("count must be 1-%d", MaxSampleCount)
	}
	delta := a.Count
	switch a.Action {
	case "add":
	case "remove":
		delta = -a.Count
	default:
		return nil, 0, a, errors.New("action must be add or remove")
	}
	g, err := s.GetStats(ctx, a.Game)
	if err != nil {
		return nil, 0, a, err
	}
	return g, delta, a, nil
}

func sampleResult(ctx context.Context, s Sampler, before *GameStats, a sampleArgs) (any, error) {
	after, err := s.GetStats(ctx, before.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"action": a.Action, "count": a.Count, "before": before, "after": after}, nil
}
