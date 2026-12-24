package savedgamerepo

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type Repository interface {
	Add(ctx context.Context, userID, gameID pgtype.UUID) error
	Remove(ctx context.Context, userID, gameID pgtype.UUID) error
	ListPage(ctx context.Context, userID pgtype.UUID, limit, offset int32) ([]sqlcgen.ListSavedGamesPageRow, error)
}
