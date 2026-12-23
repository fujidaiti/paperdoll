package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"

	"github.com/fujidaiti/paperdoll/server/feature/user"
	"github.com/fujidaiti/paperdoll/server/infra"
	"github.com/fujidaiti/paperdoll/server/itest/testenv"
)

// seeder fills the DB for a flow and registers the stub rules it needs. The
// runner creates the test account before every seeder runs, and uid is its
// user ID. stubServerHostFromDevice is the stub server's host:port as the device reaches
// it, for seeders that stub a page the device itself loads.
type seeder = func(ctx context.Context, db *sql.DB, uid int, stubServerHostFromDevice string) error

var seeders = map[string]seeder{
	"newspaper_today":          seedNewspaperSuit_Today,
	"none":                     seedNone,
	"auth_existing_user":       seedAuthSuit_ExistingUser,
	"feed_bbc_news":            seedFeedSuit_BbcNews,
	"feed_nasa_candidate":      seedFeedSuit_NasaCandidate,
	"reading_list_item":        seedReadingListSuit_Item,
	"reading_list_web_clip":    seedReadingListSuit_WebClip,
	"reading_list_archived":    seedReadingListSuit_Archived,
	"reading_list_share_sheet": seedReadingListSuit_ShareSheet,
}

const (
	testAccountEmail    = "e2e-runner@example.com"
	testAccountPassword = "Police-Repurpose-Atypical-Gravel"
)

// provisionTestAccount creates the test account and returns its user ID and
// an auth token for it.
func provisionTestAccount(ctx context.Context, db *sql.DB) (int, user.Token, error) {
	token, err := provisionAccount(ctx, db, testAccountEmail, testAccountPassword)
	if err != nil {
		return 0, user.Token{}, err
	}
	svc := &user.Service{DB: db, Now: time.Now}
	uid, err := svc.VerifyAuthToken(ctx, token.Encode())
	return uid, token, err
}

func provisionAccount(
	ctx context.Context, db *sql.DB, email, password string,
) (user.Token, error) {
	addr := must(user.ParseEmail(email))
	pswd := must(user.ValidatePassword(password))
	code := must(user.NewVerificationCode())
	ticket, err := user.SignUp(
		ctx, addr, pswd, db, time.Now(),
		func() (user.VerificationCode, error) { return code, nil },
		noOpEmailSender,
	)
	if err != nil {
		return user.Token{}, err
	}

	svc := &user.Service{DB: db, Now: time.Now}
	return svc.VerifySignUpEmailAddress(ctx, ticket.Encode(), string(code), "TestDevice")
}

// stubHTTP registers a stub rule like [testenv.StubHTTP]. file is relative to
// the runner's directory, such as "testdata/bbc_news_rss.xml", and is resolved
// here because the stub server reads it relative to the working directory.
func stubHTTP(host, path, file string) {
	testenv.StubHTTP(host, path, filepath.Join(runnerDir, file))
}

// mustTimeUTC parses s into a [time.Time]. The accepted format is "yyyy-MM-dd hh:mm:ss".
func mustTimeUTC(s string) time.Time {
	t, err := time.ParseInLocation(time.DateTime, s, time.UTC)
	if err != nil {
		panic(err)
	}
	return t
}

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

// emailSenderFunc adapts a function to the infra.EmailSender interface.
type emailSenderFunc func(infra.EmailDraft) error

func (f emailSenderFunc) Send(d infra.EmailDraft) error { return f(d) }

var noOpEmailSender = emailSenderFunc(func(infra.EmailDraft) error { return nil })
