package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Context that will be canceled automatically after 1 second.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel() // Always call cancel to release resources.

	done := make(chan struct{})

	go func() {
		defer close(done)
		if err := longRunningTask(ctx); err != nil {
			fmt.Println("worker:", err)
			return
		}
		fmt.Println("worker: finished successfully")
	}()

	// Wait for either the worker to finish or the timeout to fire.
	select {
	case <-done:
		fmt.Println("main: worker returned")
	case <-ctx.Done():
		fmt.Println("main: timeout:", ctx.Err()) // context deadline exceeded
	}
}

func longRunningTask(ctx context.Context) error {
	fmt.Println("worker: starting long task")

	// Simulate a task that would normally take 3 seconds.
	for i := 1; i <= 6; i++ {
		// Check for cancellation every 500ms.
		select {
		case <-ctx.Done():
			// Timeout or parent cancellation happened.
			return fmt.Errorf("canceled: %w", ctx.Err())
		default:
			time.Sleep(1000 * time.Millisecond)
			fmt.Println("worker: step", i)
		}
	}

	return nil
}
