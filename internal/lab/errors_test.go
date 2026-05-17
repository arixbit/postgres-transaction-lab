package lab

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsRetryableTxError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "serialization failure", err: &pgconn.PgError{Code: "40001"}, want: true},
		{name: "deadlock detected", err: &pgconn.PgError{Code: "40P01"}, want: true},
		{name: "wrapped deadlock", err: errors.Join(errors.New("commit failed"), &pgconn.PgError{Code: "40P01"}), want: true},
		{name: "regular error", err: errors.New("boom"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRetryableTxError(tt.err); got != tt.want {
				t.Fatalf("IsRetryableTxError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRetryTx(t *testing.T) {
	t.Run("retries retryable errors", func(t *testing.T) {
		attempts := 0
		err := RetryTx(context.Background(), 3, func(context.Context) error {
			attempts++
			if attempts < 3 {
				return &pgconn.PgError{Code: "40P01"}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("RetryTx() error = %v", err)
		}
		if attempts != 3 {
			t.Fatalf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("does not retry business errors", func(t *testing.T) {
		attempts := 0
		err := RetryTx(context.Background(), 3, func(context.Context) error {
			attempts++
			return ErrInsufficientStock
		})
		if !errors.Is(err, ErrInsufficientStock) {
			t.Fatalf("RetryTx() error = %v, want insufficient stock", err)
		}
		if attempts != 1 {
			t.Fatalf("attempts = %d, want 1", attempts)
		}
	})
}
