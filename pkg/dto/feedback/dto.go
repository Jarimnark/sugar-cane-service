package feedbackdto

import "time"

const (
	KindIdea    = "idea"
	KindListing = "listing"
)

// CreateFeedbackRequest is the body of POST /feedback. The sender is taken
// from the optional session, never from the body.
type CreateFeedbackRequest struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Contact string `json:"contact"`
	Page    string `json:"page"`
}

type CreateFeedbackResponse struct {
	ID string `json:"id"`
}

// FeedbackItem is one stored feedback entry, for the team (MCP list_feedback).
// It says whether a logged-in user sent it but never who.
type FeedbackItem struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Message    string    `json:"message"`
	Contact    string    `json:"contact"`
	Page       string    `json:"page"`
	FromMember bool      `json:"from_member"`
	CreatedAt  time.Time `json:"created_at"`
}
