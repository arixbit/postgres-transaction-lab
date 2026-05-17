package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/arixbit/postgres-transaction-lab/internal/db"
	"github.com/arixbit/postgres-transaction-lab/internal/lab"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := lab.Reset(ctx, pool); err != nil {
		log.Fatal(err)
	}

	result, err := lab.RunDeductExperiment(ctx, pool, "for_update", lab.ForUpdateDeduct, 50, 10)
	if err != nil {
		log.Fatal(err)
	}
	lab.PrintExperimentResult(os.Stdout, result)
}
