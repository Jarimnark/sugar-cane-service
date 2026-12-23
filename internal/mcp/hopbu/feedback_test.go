package hopbu

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

type fakeFeedback struct {
	kind  string
	limit int
	items []feedbackdto.FeedbackItem
}

func (f *fakeFeedback) List(_ context.Context, kind string, limit int) ([]feedbackdto.FeedbackItem, error) {
	f.kind, f.limit = kind, limit
	return f.items, nil
}

func TestListFeedback(t *testing.T) {
	f := &fakeFeedback{items: []feedbackdto.FeedbackItem{{
		ID: "f1", Kind: "listing", Message: "list Tide", Contact: "line: @tide", Page: "/game/tide",
		FromMember: true, CreatedAt: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC),
	}}}
	d := Deps{Feedback: f}

	out, err := call(t, d, "list_feedback", `{}`)
	if err != nil {
		t.Fatal(err)
	}
	if f.kind != "" || f.limit != defaultFeedbackLimit {
		t.Errorf("defaults: kind=%q limit=%d", f.kind, f.limit)
	}
	b, _ := json.Marshal(out)
	for _, want := range []string{`"id":"f1"`, `"kind":"listing"`, `"contact":"line: @tide"`, `"page":"/game/tide"`, `"from_member":true`, `"created_at":"2026-12-18T09:00:00Z"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("output %s lacks %s", b, want)
		}
	}
	if strings.Contains(string(b), "email") || strings.Contains(string(b), "user_id") {
		t.Errorf("output must not identify the sender: %s", b)
	}

	if _, err := call(t, d, "list_feedback", `{"kind":"idea","limit":500}`); err != nil || f.kind != "idea" || f.limit != maxFeedbackLimit {
		t.Errorf("kind/limit: %q %d %v", f.kind, f.limit, err)
	}
	if _, err := call(t, d, "list_feedback", `{"limit":7}`); err != nil || f.limit != 7 {
		t.Errorf("limit 7: %d %v", f.limit, err)
	}
	if _, err := call(t, d, "list_feedback", `{"kind":"bug"}`); err == nil {
		t.Error("want error for unknown kind")
	}

	for _, tl := range Tools(Deps{}) {
		if tl.Name == "list_feedback" {
			t.Error("list_feedback must be off without a Feedback reader")
		}
	}
}
