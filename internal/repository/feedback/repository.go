package feedbackrepo

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type Repository interface {
	Insert(ctx context.Context, arg sqlcgen.InsertFeedbackParams) (pgtype.UUID, error)
	List(ctx context.Context, kind string, limit int32) ([]sqlcgen.ListFeedbackRow, error)
	DetachUser(ctx context.Context, userID pgtype.UUID) error
}
