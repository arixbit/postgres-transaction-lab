package lab

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrInsufficientStock means the product does not have enough stock to deduct.
var ErrInsufficientStock = errors.New("insufficient stock")

// IsPgCode reports whether err carries the given PostgreSQL SQLSTATE.
func IsPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

// IsRetryableTxError reports whether the transaction can usually be retried.
func IsRetryableTxError(err error) bool {
	return IsPgCode(err, "40001") || IsPgCode(err, "40P01")
}
