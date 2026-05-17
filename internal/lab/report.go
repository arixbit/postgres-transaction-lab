package lab

import (
	"fmt"
	"io"
)

// PrintExperimentResult writes a compact report for one deduction experiment.
func PrintExperimentResult(w io.Writer, r *ExperimentResult) {
	fmt.Fprintf(w, "mode=%s concurrency=%d initial_stock=%d\n", r.Name, r.Concurrency, r.InitialStock)
	fmt.Fprintf(w, "success=%d insufficient=%d retryable_tx_errors=%d other_errors=%d\n", r.Success, r.Insufficient, r.Retryable, r.OtherErrors)
	fmt.Fprintf(w, "final_stock=%d orders=%d elapsed=%s\n", r.FinalStock, r.Orders, r.Elapsed)
	if r.Orders > r.InitialStock {
		fmt.Fprintf(w, "warning=accepted orders exceed initial stock\n")
	}
}

// PrintDeadlockResult writes a compact report for the deadlock experiment.
func PrintDeadlockResult(w io.Writer, r *DeadlockResult) {
	fmt.Fprintf(w, "participant_1=%s\n", r.FirstError)
	fmt.Fprintf(w, "participant_2=%s\n", r.SecondError)
	fmt.Fprintf(w, "deadlocks=%d retryable_tx_errors=%d elapsed=%s\n", r.Deadlocks, r.Retryable, r.Duration)
	fmt.Fprintf(w, "product_1_stock=%d product_1_orders=%d\n", r.FinalSnapshot.Stock, r.FinalSnapshot.Orders)
}
