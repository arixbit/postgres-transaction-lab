package lab

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type participantResult struct {
	name string
	err  error
}

// DeadlockResult is the observable output from the deadlock experiment.
type DeadlockResult struct {
	FirstError    string
	SecondError   string
	Deadlocks     int
	Retryable     int
	Duration      time.Duration
	FinalSnapshot Snapshot
}

// RunDeadlockExperiment locks two rows in opposite order to force a deadlock.
func RunDeadlockExperiment(ctx context.Context, pool *pgxpool.Pool) (*DeadlockResult, error) {
	if err := ResetStock(ctx, pool, 10); err != nil {
		return nil, err
	}

	start := time.Now()
	ready := make(chan string, 2)
	proceed := make(chan struct{})
	results := make(chan participantResult, 2)

	go func() {
		err := lockTwoProducts(ctx, pool, "tx-a", ProductID, SecondProductID, ready, proceed)
		results <- participantResult{name: "tx-a", err: err}
	}()
	go func() {
		err := lockTwoProducts(ctx, pool, "tx-b", SecondProductID, ProductID, ready, proceed)
		results <- participantResult{name: "tx-b", err: err}
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-ready:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	close(proceed)

	result := &DeadlockResult{}
	for i := 0; i < 2; i++ {
		select {
		case r := <-results:
			label := formatParticipantError(r)
			if i == 0 {
				result.FirstError = label
			} else {
				result.SecondError = label
			}
			if IsPgCode(r.err, "40P01") {
				result.Deadlocks++
			}
			if IsRetryableTxError(r.err) {
				result.Retryable++
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	result.Duration = time.Since(start)

	snap, err := ReadSnapshot(ctx, pool, ProductID)
	if err != nil {
		return nil, err
	}
	result.FinalSnapshot = snap
	return result, nil
}

func lockTwoProducts(ctx context.Context, pool *pgxpool.Pool, name string, firstID, secondID int64, ready chan<- string, proceed <-chan struct{}) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockProduct(ctx, tx, firstID); err != nil {
		return err
	}

	select {
	case ready <- name:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case <-proceed:
	case <-ctx.Done():
		return ctx.Err()
	}

	if err := lockProduct(ctx, tx, secondID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO tx_lab_orders (product_id, qty, mode, client_id)
VALUES ($1, 1, 'deadlock', $2);
`, firstID, name); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func lockProduct(ctx context.Context, tx pgx.Tx, productID int64) error {
	var id int64
	return tx.QueryRow(ctx, `
SELECT id FROM tx_lab_products
WHERE id = $1
FOR UPDATE;
`, productID).Scan(&id)
}

func formatParticipantError(r participantResult) string {
	if r.err == nil {
		return fmt.Sprintf("%s: committed", r.name)
	}
	if IsPgCode(r.err, "40P01") {
		return fmt.Sprintf("%s: deadlock detected (SQLSTATE 40P01)", r.name)
	}
	if IsPgCode(r.err, "40001") {
		return fmt.Sprintf("%s: serialization failure (SQLSTATE 40001)", r.name)
	}
	return fmt.Sprintf("%s: %v", r.name, r.err)
}
