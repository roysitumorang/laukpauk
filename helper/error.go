package helper

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"runtime"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// UnexpectedErrorMessage is what the apps get instead of an error that isn't meant for them
const UnexpectedErrorMessage = "something went wrong, please try again"

// unexpectedError is an error that was logged where it happened and isn't meant for the apps
type unexpectedError struct {
	error
}

func (q unexpectedError) Unwrap() error {
	return q.error
}

// Unexpected marks an error that Log or Capture just logged: the layers above return it as it is, LogError doesn't log
// it again, and ErrorMessage hides it from the apps. errors.Is and errors.As still see the error inside.
func Unexpected(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[unexpectedError](err); ok {
		return err
	}
	return unexpectedError{err}
}

// ErrorMessage is what an app is told about err: its text when it was written for the user, such as "banner: not
// found", else UnexpectedErrorMessage
func ErrorMessage(err error) string {
	if isUnexpected(err) {
		return UnexpectedErrorMessage
	}
	return err.Error()
}

// isUnexpected also knows the errors of the database, the network and the disk that nobody marked
func isUnexpected(err error) bool {
	if _, ok := errors.AsType[unexpectedError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*pgconn.PgError](err); ok {
		return true
	}
	if _, ok := errors.AsType[net.Error](err); ok {
		return true
	}
	if _, ok := errors.AsType[*fs.PathError](err); ok {
		return true
	}
	return errors.Is(err, pgx.ErrNoRows) ||
		errors.Is(err, pgx.ErrTxClosed) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded)
}

// LogError logs err as Log does, unless it was logged where it happened (Unexpected). It is for the layer that ends an
// error: a controller, a job or a command.
func LogError(ctx context.Context, err error, context, scope string) {
	// Capture doesn't log pgx.ErrNoRows
	if _, ok := errors.AsType[unexpectedError](err); ok && !errors.Is(err, pgx.ErrNoRows) {
		return
	}
	entries := logContext("context", context, "scope", scope)
	var name string
	pc, file, line, _ := runtime.Caller(1)
	if fn := runtime.FuncForPC(pc); fn != nil {
		name = fn.Name()
	}
	logger.ErrorContext(ctx, err.Error(), append(
		entries,
		slog.String("func", name),
		slog.String("file", Sprintf("%s:%d", file, line)),
		slog.Int("line", line),
	)...)
}
