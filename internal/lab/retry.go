package lab

import (
	"context"
	"fmt"
	"time"
)

// RetryTx reruns fn when PostgreSQL reports a retryable transaction error.
func RetryTx(ctx context.Context, maxAttempts int, fn func(context.Context) error) error {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := fn(ctx)
		if err == nil {
			return nil
		}
		if !IsRetryableTxError(err) {
			return err
		}

		lastErr = err
		if attempt == maxAttempts {
			break
		}

		timer := time.NewTimer(retryBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return fmt.Errorf("transaction failed after %d attempts: %w", maxAttempts, lastErr)
}

func retryBackoff(attempt int) time.Duration {
	delay := time.Duration(attempt*attempt) * 20 * time.Millisecond
	if delay > 500*time.Millisecond {
		return 500 * time.Millisecond
	}
	return delay
}
