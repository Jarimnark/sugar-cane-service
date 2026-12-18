package feedbackrepo

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/dbutil"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type repo struct {
	q *sqlcgen.Queries
}

func New(q *sqlcgen.Queries) Repository {
	return &repo{q: q}
}

func (r *repo) queries(ctx context.Context) *sqlcgen.Queries {
	if tx, ok := dbutil.TxFromCtx(ctx); ok {
		return r.q.WithTx(tx)
	}
	return r.q
}

func (r *repo) Insert(ctx context.Context, arg sqlcgen.InsertFeedbackParams) (pgtype.UUID, error) {
	return r.queries(ctx).InsertFeedback(ctx, arg)
}

func (r *repo) List(ctx context.Context, kind string, limit int32) ([]sqlcgen.ListFeedbackRow, error) {
	return r.queries(ctx).ListFeedback(ctx, sqlcgen.ListFeedbackParams{Kind: kind, RowLimit: limit})
}

func (r *repo) DetachUser(ctx context.Context, userID pgtype.UUID) error {
	return r.queries(ctx).DetachFeedbackFromUser(ctx, userID)
}
