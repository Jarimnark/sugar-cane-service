package settingsvc

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// DeleteAccountSteps runs DeleteAccount's steps without opening a
// transaction, so they can be tested with fakes.
func DeleteAccountSteps(s Service, ctx context.Context, userID pgtype.UUID) error {
	return s.(*svc).deleteAccount(ctx, userID)
}
