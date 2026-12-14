package hopbu

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

type fakeSampler struct {
	g      GameStats
	spread int
}

func (f *fakeSampler) ListStats(context.Context, int) ([]GameStats, error) { return []GameStats{f.g}, nil }

func (f *fakeSampler) GetStats(_ context.Context, ref string) (*GameStats, error) {
	if ref != f.g.ID && ref != f.g.Slug {
		return nil, fmt.Errorf("no game %q", ref)
	}
	g := f.g
	return &g, nil
}

func (f *fakeSampler) AdjustLikes(_ context.Context, _ string, d int) error {
	f.g.LikeCount = max(f.g.LikeCount+d, 0)
	return nil
}

func (f *fakeSampler) AdjustVisits(_ context.Context, _ string, d, spread int) error {
	f.g.VisitCount = max(f.g.VisitCount+d, 0)
	f.spread = spread
	return nil
}

func callSample(t *testing.T, s Sampler, name, args string) (map[string]any, error) {
	t.Helper()
	for _, tool := range sampleTools(s) {
		if tool.Name == name {
			out, err := tool.Handler(context.Background(), json.RawMessage(args))
			if err != nil {
				return nil, err
			}
			res, _ := out.(map[string]any)
			return res, nil
		}
	}
	t.Fatalf("no tool %s", name)
	return nil, nil
}

func TestSampleTools(t *testing.T) {
	f := &fakeSampler{g: GameStats{ID: "id-1", Slug: "lumi", LikeCount: 3, VisitCount: 10}}

	res, err := callSample(t, f, "sample_adjust_likes", `{"game":"lumi","action":"add","count":40}`)
	if err != nil || res["after"].(*GameStats).LikeCount != 43 {
		t.Fatalf("add likes: %v %v", res, err)
	}
	if _, err := callSample(t, f, "sample_adjust_likes", `{"game":"lumi","action":"remove","count":100}`); err != nil || f.g.LikeCount != 0 {
		t.Fatalf("remove likes floors at 0: %d %v", f.g.LikeCount, err)
	}
	if _, err := callSample(t, f, "sample_adjust_visits", `{"game":"id-1","action":"add","count":5,"spread_hours":168}`); err != nil || f.g.VisitCount != 15 || f.spread != 168 {
		t.Fatalf("add visits: %+v %v", f.g, err)
	}

	for _, bad := range []string{
		`{"game":"lumi","action":"add","count":0}`,
		`{"game":"lumi","action":"bump","count":1}`,
		`{"action":"add","count":1}`,
		`{"game":"nope","action":"add","count":1}`,
		`{"game":"lumi","action":"add","count":1,"spread_hours":999}`,
	} {
		if _, err := callSample(t, f, "sample_adjust_visits", bad); err == nil {
			t.Errorf("want error for %s", bad)
		}
	}
	if len(Tools(Deps{})) != len(baseTools(Deps{})) {
		t.Error("sample tools must be off without a Sampler")
	}
}
