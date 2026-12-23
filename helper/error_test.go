package helper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestErrorMessage(t *testing.T) {
	notFound := errors.New("banner: not found")
	database := &pgconn.PgError{Code: "42P01", Message: `relation "banners" does not exist`}
	for _, test := range []struct {
		name string
		err  error
		want string
	}{
		{"written for the user", notFound, "banner: not found"},
		{"logged where it happened", Unexpected(errors.New("dial tcp 10.0.0.1:5432")), UnexpectedErrorMessage},
		{"logged and wrapped", fmt.Errorf("save: %w", Unexpected(errors.New("secret"))), UnexpectedErrorMessage},
		{"of the database, unmarked", database, UnexpectedErrorMessage},
		{"of the context, unmarked", context.DeadlineExceeded, UnexpectedErrorMessage},
	} {
		if got := ErrorMessage(test.err); got != test.want {
			t.Errorf("%s: %q, want %q", test.name, got, test.want)
		}
	}
	if !errors.Is(Unexpected(notFound), notFound) {
		t.Error("a marked error isn't the error inside anymore")
	}
	if Unexpected(nil) != nil {
		t.Error("no error became one")
	}
}

func TestLogErrorLogsOnce(t *testing.T) {
	NewLogger()
	previous := logger
	defer func() { logger = previous }()
	var output bytes.Buffer
	logger = slog.New(slog.NewJSONHandler(&output, nil))
	LogError(t.Context(), Unexpected(errors.New("logged before")), "Test", "ErrMarked")
	if output.Len() > 0 {
		t.Errorf("logged again: %s", output.String())
	}
	LogError(t.Context(), errors.New("name: is required"), "Test", "ErrValidate")
	if got := output.String(); !strings.Contains(got, "name: is required") || !strings.Contains(got, "TestLogErrorLogsOnce") {
		t.Errorf("logged %q, want the message and the caller", got)
	}
}
