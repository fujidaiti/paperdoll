package main

import (
	"context"
	"database/sql"
)

// seedNone seeds nothing, so the only account is the test account. Used by
// flows that need no other data, such as sign-up and sign-out.
func seedNone(context.Context, *sql.DB, int) error {
	return nil
}

// seedAuthSuit_ExistingUser adds a second account, alice@example.com, for the
// sign-in flow to sign in with.
func seedAuthSuit_ExistingUser(ctx context.Context, db *sql.DB, _ int) error {
	_, err := provisionAccount(ctx, db, "alice@example.com", "Police-Repurpose-Atypical-Gravel")
	return err
}
