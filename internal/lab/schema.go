package lab

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// ProductID is the main product used by deduction experiments.
	ProductID int64 = 1

	// SecondProductID is used to create a two-row deadlock scenario.
	SecondProductID int64 = 2
)

// Snapshot is the observable result after one experiment run.
type Snapshot struct {
	Stock  int32
	Orders int32
}

// Reset recreates the isolated lab tables and seeds two products.
func Reset(ctx context.Context, pool *pgxpool.Pool) error {
	statements := []string{
		`DROP TABLE IF EXISTS tx_lab_orders`,
		`DROP TABLE IF EXISTS tx_lab_products`,
		`CREATE TABLE tx_lab_products (
    id         BIGINT PRIMARY KEY,
    name       TEXT NOT NULL,
    stock      INTEGER NOT NULL CHECK (stock >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`,
		`CREATE TABLE tx_lab_orders (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES tx_lab_products(id),
    qty        INTEGER NOT NULL CHECK (qty > 0),
    mode       TEXT NOT NULL,
    client_id  TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (mode, client_id)
)`,
		`INSERT INTO tx_lab_products (id, name, stock)
VALUES
    (1, 'keyboard', 10),
    (2, 'mouse', 10)`,
	}

	for _, stmt := range statements {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("reset schema: %w", err)
		}
	}
	return nil
}

// ResetStock clears orders and sets both products to the same stock value.
func ResetStock(ctx context.Context, pool *pgxpool.Pool, stock int32) error {
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE tx_lab_orders RESTART IDENTITY`); err != nil {
		return fmt.Errorf("truncate orders: %w", err)
	}
	if _, err := pool.Exec(ctx, `
UPDATE tx_lab_products SET stock = $1, updated_at = now()
`, stock); err != nil {
		return fmt.Errorf("reset stock: %w", err)
	}
	return nil
}

// ReadSnapshot reads current stock and the number of accepted orders.
func ReadSnapshot(ctx context.Context, pool *pgxpool.Pool, productID int64) (Snapshot, error) {
	var snap Snapshot
	if err := pool.QueryRow(ctx, `
SELECT stock FROM tx_lab_products WHERE id = $1;
`, productID).Scan(&snap.Stock); err != nil {
		return snap, err
	}
	if err := pool.QueryRow(ctx, `
SELECT COUNT(*)::int FROM tx_lab_orders WHERE product_id = $1;
`, productID).Scan(&snap.Orders); err != nil {
		return snap, err
	}
	return snap, nil
}
