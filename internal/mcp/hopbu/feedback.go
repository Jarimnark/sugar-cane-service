package hopbu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Jarimnark/sugar-cane-service/internal/mcp"
	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

// Feedback reads what visitors sent through the site's feedback form.
// feedbacksvc.Service satisfies it.
type Feedback interface {
	// List returns feedback newest first; kind "" means every kind,
	// limit <= 0 means the default and is capped at the maximum.
	List(ctx context.Context, kind string, limit int) ([]feedbackdto.FeedbackItem, error)
}

const (
	defaultFeedbackLimit = 50
	maxFeedbackLimit     = 200
)

// feedbackTools returns the read-only feedback tools, or none without a reader.
func feedbackTools(f Feedback) []mcp.Tool {
	if f == nil {
		return nil
	}
	return []mcp.Tool{
		{
			Name: "list_feedback",
			Description: "Read-only. List feedback sent through the site's feedback form, newest first: " +
				"id, kind (idea = suggestion, listing = request to list a game), message, contact, page (site path it was sent from), " +
				"created_at, and from_member (true when a logged-in user sent it; who it was is not shown).",
			InputSchema: objectSchema(map[string]any{
				"kind": map[string]any{
					"type": "string", "enum": []string{feedbackdto.KindIdea, feedbackdto.KindListing},
					"description": "Only this kind. Omit for both.",
				},
				"limit": map[string]any{
					"type": "integer", "minimum": 1, "maximum": maxFeedbackLimit,
					"description": fmt.Sprintf("Max entries (default %d, max %d).", defaultFeedbackLimit, maxFeedbackLimit),
				},
			}),
			Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
				var a struct {
					Kind  string `json:"kind"`
					Limit int    `json:"limit"`
				}
				if len(args) > 0 {
					if err := json.Unmarshal(args, &a); err != nil {
						return nil, fmt.Errorf("invalid arguments: %w", err)
					}
				}
				switch a.Kind {
				case "", feedbackdto.KindIdea, feedbackdto.KindListing:
				default:
					return nil, errors.New("kind must be idea or listing")
				}
				if a.Limit <= 0 {
					a.Limit = defaultFeedbackLimit
				}
				if a.Limit > maxFeedbackLimit {
					a.Limit = maxFeedbackLimit
				}
				return f.List(ctx, a.Kind, a.Limit)
			},
		},
	}
}
