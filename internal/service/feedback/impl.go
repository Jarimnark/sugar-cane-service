package feedbacksvc

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	feedbackrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/feedback"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

// Limits, counted in characters (runes) after trimming spaces.
const (
	MaxMessageChars = 1000
	MaxContactChars = 200
	MaxPageChars    = 300

	DefaultListLimit = 50
	MaxListLimit     = 200
)

type svc struct {
	feedback feedbackrepo.Repository
}

func New(feedback feedbackrepo.Repository) Service {
	return &svc{feedback: feedback}
}

func (s *svc) Create(ctx context.Context, userID pgtype.UUID, req feedbackdto.CreateFeedbackRequest) (*feedbackdto.CreateFeedbackResponse, error) {
	arg, err := clean(req)
	if err != nil {
		return nil, err
	}
	arg.UserID = userID

	id, err := s.feedback.Insert(ctx, arg)
	if err != nil {
		return nil, fmt.Errorf("Create insert: %w", err)
	}
	return &feedbackdto.CreateFeedbackResponse{ID: uuidString(id)}, nil
}

// clean validates and normalises a request into insert params.
func clean(req feedbackdto.CreateFeedbackRequest) (sqlcgen.InsertFeedbackParams, error) {
	kind := strings.TrimSpace(req.Kind)
	if kind != feedbackdto.KindIdea && kind != feedbackdto.KindListing {
		return sqlcgen.InsertFeedbackParams{}, domain.Invalid("kind must be idea or listing", []string{"kind"}, nil)
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		return sqlcgen.InsertFeedbackParams{}, domain.Invalid("message is required", []string{"message"}, nil).WithKind("required")
	}
	if utf8.RuneCountInString(message) > MaxMessageChars {
		return sqlcgen.InsertFeedbackParams{}, domain.Invalid(fmt.Sprintf("message is longer than %d characters", MaxMessageChars), []string{"message"}, nil).WithKind("too_long")
	}

	contact := strings.TrimSpace(req.Contact)
	if utf8.RuneCountInString(contact) > MaxContactChars {
		return sqlcgen.InsertFeedbackParams{}, domain.Invalid(fmt.Sprintf("contact is longer than %d characters", MaxContactChars), []string{"contact"}, nil).WithKind("too_long")
	}
	// The team has to reply to a listing request, so it needs a contact.
	if kind == feedbackdto.KindListing && contact == "" {
		return sqlcgen.InsertFeedbackParams{}, domain.Invalid("contact is required for a listing request", []string{"contact"}, nil).WithKind("required")
	}

	// page is context only (where the form was opened); never fail on it.
	page := strings.TrimSpace(req.Page)
	if !strings.HasPrefix(page, "/") || utf8.RuneCountInString(page) > MaxPageChars {
		page = ""
	}

	return sqlcgen.InsertFeedbackParams{Kind: kind, Message: message, Contact: contact, Page: page}, nil
}

func (s *svc) List(ctx context.Context, kind string, limit int) ([]feedbackdto.FeedbackItem, error) {
	switch kind {
	case "", feedbackdto.KindIdea, feedbackdto.KindListing:
	default:
		return nil, domain.Invalid("kind must be idea or listing", []string{"kind"}, nil)
	}
	if limit <= 0 {
		limit = DefaultListLimit
	}
	if limit > MaxListLimit {
		limit = MaxListLimit
	}

	rows, err := s.feedback.List(ctx, kind, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("List: %w", err)
	}
	out := make([]feedbackdto.FeedbackItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, feedbackdto.FeedbackItem{
			ID:         uuidString(r.ID),
			Kind:       r.Kind,
			Message:    r.Message,
			Contact:    r.Contact,
			Page:       r.Page,
			FromMember: r.FromMember,
			CreatedAt:  r.CreatedAt.Time,
		})
	}
	return out, nil
}

func uuidString(id pgtype.UUID) string {
	v, _ := id.Value()
	s, _ := v.(string)
	return s
}
