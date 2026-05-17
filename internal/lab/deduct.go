package lab

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DeductFunc is one stock deduction strategy used by the experiments.
type DeductFunc func(ctx context.Context, pool *pgxpool.Pool, productID int64, qty int32, clientID string) error

// UnsafeDeduct intentionally splits read, check, update and order insert.
func UnsafeDeduct(ctx context.Context, pool *pgxpool.Pool, productID int64, qty int32, clientID string) error {
	var stock int32
	if err := pool.QueryRow(ctx, `
SELECT stock FROM tx_lab_products WHERE id = $1;
`, productID).Scan(&stock); err != nil {
		return err
	}
	if stock < qty {
		return ErrInsufficientStock
	}

	// Keep the race window visible enough for a local experiment.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(20 * time.Millisecond):
	}

	newStock := stock - qty
	if _, err := pool.Exec(ctx, `
UPDATE tx_lab_products
SET stock = $1, updated_at = now()
WHERE id = $2;
`, newStock, productID); err != nil {
		return err
	}

	_, err := pool.Exec(ctx, `
INSERT INTO tx_lab_orders (product_id, qty, mode, client_id)
VALUES ($1, $2, 'unsafe', $3);
`, productID, qty, clientID)
	return err
}

// ForUpdateDeduct locks the product row before reading stock.
func ForUpdateDeduct(ctx context.Context, pool *pgxpool.Pool, productID int64, qty int32, clientID string) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var stock int32
	if err := tx.QueryRow(ctx, `
SELECT stock FROM tx_lab_products
WHERE id = $1
FOR UPDATE;
`, productID).Scan(&stock); err != nil {
		return err
	}
	if stock < qty {
		return ErrInsufficientStock
	}

	if _, err := tx.Exec(ctx, `
UPDATE tx_lab_products
SET stock = stock - $1, updated_at = now()
WHERE id = $2;
`, qty, productID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO tx_lab_orders (product_id, qty, mode, client_id)
VALUES ($1, $2, 'for_update', $3);
`, productID, qty, clientID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// AtomicDeduct keeps the stock check and stock decrement in one UPDATE.
func AtomicDeduct(ctx context.Context, pool *pgxpool.Pool, productID int64, qty int32, clientID string) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
UPDATE tx_lab_products
SET stock = stock - $1, updated_at = now()
WHERE id = $2 AND stock >= $1;
`, qty, productID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInsufficientStock
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO tx_lab_orders (product_id, qty, mode, client_id)
VALUES ($1, $2, 'atomic_update', $3);
`, productID, qty, clientID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ExperimentResult captures the result of a concurrent deduction run.
type ExperimentResult struct {
	Name         string
	Concurrency  int
	InitialStock int32
	Success      int
	Insufficient int
	Retryable    int
	OtherErrors  int
	FinalStock   int32
	Orders       int32
	Elapsed      time.Duration
}

// RunDeductExperiment runs one deduction strategy against the same product concurrently.
func RunDeductExperiment(ctx context.Context, pool *pgxpool.Pool, name string, fn DeductFunc, concurrency int, initialStock int32) (*ExperimentResult, error) {
	if err := ResetStock(ctx, pool, initialStock); err != nil {
		return nil, err
	}

	start := time.Now()
	var wg sync.WaitGroup
	errs := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			clientID := fmt.Sprintf("%s-%03d", name, i)
			errs <- fn(callCtx, pool, ProductID, 1, clientID)
		}(i)
	}

	wg.Wait()
	close(errs)

	result := &ExperimentResult{
		Name:         name,
		Concurrency:  concurrency,
		InitialStock: initialStock,
		Elapsed:      time.Since(start),
	}
	for err := range errs {
		switch {
		case err == nil:
			result.Success++
		case errors.Is(err, ErrInsufficientStock):
			result.Insufficient++
		case IsRetryableTxError(err):
			result.Retryable++
		default:
			result.OtherErrors++
		}
	}

	snap, err := ReadSnapshot(ctx, pool, ProductID)
	if err != nil {
		return nil, err
	}
	result.FinalStock = snap.Stock
	result.Orders = snap.Orders
	return result, nil
}
