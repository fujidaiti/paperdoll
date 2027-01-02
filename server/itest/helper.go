package itest

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/fujidaiti/paperdoll/server/feature/user"
	"github.com/fujidaiti/paperdoll/server/infra"
	"github.com/fujidaiti/paperdoll/server/testenv"
)

// isDistinct checks if all comparable elements in v are uniqueue.
func isDistinct[T comparable](v []T) bool {
	seen := make(map[T]struct{}, len(v))
	for _, x := range v {
		if _, exists := seen[x]; exists {
			return false
		}
		seen[x] = struct{}{}
	}
	return true
}

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

// mustTimeUTC parses s into a [time.Time]. The accepted format is "yyyy-MM-dd hh:mm:ss".
func mustTimeUTC(s string) time.Time {
	t, err := time.ParseInLocation(time.DateTime, s, time.UTC)
	if err != nil {
		panic(err)
	}
	return t
}

// tearDownOnCleanup resets the test environment when t completes, and marks t as
// failed if the reset fails.
func tearDownOnCleanup(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		t.Helper()
		if err := testenv.TearDown(); err != nil {
			t.Errorf("failed to reset the test environment: %v", err)
		}
	})
}

func scanRowOrFatal(t *testing.T, query string, args []any, dest ...any) {
	t.Helper()
	err := testenv.DB().QueryRowContext(t.Context(), query, args...).Scan(dest...)
	if err != nil {
		t.Fatalf("failed to scan a row: %v\nquery: %s", err, query)
	}
}

func scanValOrFatal[T any](t *testing.T, query string, args ...any) T {
	t.Helper()
	var val T
	scanRowOrFatal(t, query, args, &val)
	return val
}

func scanRowsOrFatal[T any](t *testing.T, query string, args []any, scan func(*sql.Rows, *T) error) []T {
	t.Helper()
	rows, err := testenv.DB().QueryContext(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("failed to scan rows: %v\nquery: %s", err, query)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("failed to close DB: %v", err)
		}
	}()
	var dests []T
	for rows.Next() {
		dest := new(T)
		if err := scan(rows, dest); err != nil {
			t.Fatalf("failed to scan a row: %v\nquery: %s", err, query)
		}
		dests = append(dests, *dest)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("failed to scan rows: %v\nquery: %s", err, query)
	}
	return dests
}

func execOrFatal(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := testenv.DB().ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("failed to exec: %v\nquery: %s", err, query)
	}
}

// provisionTestAccount creates a usable test account at the given time and
// returns the new user ID along with the auth token issued for device.
func provisionTestAccount(
	t *testing.T, email, password, device string, createdAt time.Time,
) (user.UserID, user.Token) {
	t.Helper()

	code := must(user.NewVerificationCode())
	ticket := must(user.SignUp(
		t.Context(),
		must(user.ParseEmail(email)),
		must(user.ValidatePassword(password)),
		testenv.DB(),
		createdAt.Add(-time.Minute),
		func() (user.VerificationCode, error) { return user.VerificationCode(code), nil },
		noOpEmailSender,
	))

	s := user.Service{
		DB:  testenv.DB(),
		Now: func() time.Time { return createdAt },
	}
	token := must(s.VerifySignUpEmailAddress(t.Context(), ticket.Encode(), string(code), device))
	// TODO(#119): Stop using strings.ToLower when CannonicalEmail is refactored to be a named type.
	// SignUp stores the canonicalized (lower-cased) address.
	uid := scanValOrFatal[user.UserID](t,
		`SELECT id FROM users WHERE email = $1`, strings.ToLower(email))
	return uid, token
}

// provisionDefaultTestAccount creates a test account at the given time with a
// fixed email address and password, and returns the new user ID. Use it when
// the email address and password do not matter for the test. Note that it can
// only be called once per test, since the address is always the same.
func provisionDefaultTestAccount(t *testing.T, createdAt time.Time) user.UserID {
	t.Helper()
	uid, _ := provisionTestAccount(t, "test-account@example.com", "test#password$1234", "Pixel9a/Android", createdAt)
	return uid
}

// emailSenderFunc adapts a function to the infra.EmailSender interface.
type emailSenderFunc func(infra.EmailDraft) error

func (f emailSenderFunc) Send(d infra.EmailDraft) error { return f(d) }

var noOpEmailSender = emailSenderFunc(func(infra.EmailDraft) error { return nil })
