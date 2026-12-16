package main

import (
	"context"
	"database/sql"
)

// seedNone seeds nothing, so the only account is the test account. Used by
// flows that need no other data, such as sign-up and sign-out.
func seedNone(context.Context, *sql.DB, int, string) error {
	return nil
}

// seedAuthSuit_ExistingUser inserts a single account so sign-in and
// taken-email scenarios have something to authenticate against.
func seedAuthSuit_ExistingUser(ctx context.Context, db *sql.DB, _ int, _ string) error {
	_, err := provisionAccount(ctx, db, "alice@example.com", "Police-Repurpose-Atypical-Gravel")
	return err
}
