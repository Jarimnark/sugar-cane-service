package feedbacksvc

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

type Service interface {
	// Create stores feedback. userID is the optional session user (invalid
	// for guests); it is never taken from the request body.
	Create(ctx context.Context, userID pgtype.UUID, req feedbackdto.CreateFeedbackRequest) (*feedbackdto.CreateFeedbackResponse, error)
	// List returns feedback newest first. kind "" means every kind.
	List(ctx context.Context, kind string, limit int) ([]feedbackdto.FeedbackItem, error)
}
