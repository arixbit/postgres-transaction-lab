package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/arixbit/postgres-transaction-lab/internal/db"
	"github.com/arixbit/postgres-transaction-lab/internal/lab"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := lab.Reset(ctx, pool); err != nil {
		log.Fatal(err)
	}

	snap, err := lab.ReadSnapshot(ctx, pool, lab.ProductID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ready database_url=%s product_id=%d stock=%d orders=%d\n", db.DatabaseURL(), lab.ProductID, snap.Stock, snap.Orders)
}
