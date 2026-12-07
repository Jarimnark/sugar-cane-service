package likerepo

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type Repository interface {
	Like(ctx context.Context, userID, gameID pgtype.UUID) (changed bool, err error)
	Unlike(ctx context.Context, userID, gameID pgtype.UUID) (changed bool, err error)
	IncrementLikeCount(ctx context.Context, gameID pgtype.UUID) error
	DecrementLikeCount(ctx context.Context, gameID pgtype.UUID) error
}
