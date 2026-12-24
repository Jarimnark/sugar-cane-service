package settingsvc

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// DeleteAccountSteps runs DeleteAccount without opening a transaction (the
// database steps, then the avatar file cleanup), so it can be tested with fakes.
func DeleteAccountSteps(s Service, ctx context.Context, userID pgtype.UUID) error {
	impl := s.(*svc)
	photoURL, err := impl.deleteAccount(ctx, userID)
	if err != nil {
		return err
	}
	impl.deleteAvatar(ctx, userID, photoURL)
	return nil
}
