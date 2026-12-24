package userrepo

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
)

type Repository interface {
	Create(ctx context.Context, params sqlcgen.CreateUserParams) (sqlcgen.User, error)
	GetByID(ctx context.Context, id pgtype.UUID) (sqlcgen.User, error)
	GetByEmail(ctx context.Context, email string) (sqlcgen.User, error)
	UpdateProfile(ctx context.Context, params sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error)
	UpdatePhoto(ctx context.Context, params sqlcgen.UpdateUserPhotoParams) (sqlcgen.User, error)
	VerifyEmail(ctx context.Context, id pgtype.UUID) error
	// Anonymize soft-deletes the user and replaces their personal data
	// (email, name, bio, photo, password) with placeholders.
	Anonymize(ctx context.Context, id pgtype.UUID, displayName string) error
}
