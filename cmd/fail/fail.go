package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	// Context with timeout so main won't wait forever.
	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer func() {
		cancel()
	}()

	// Error channel to receive result from goroutine.
	errCh := make(chan error, 1)

	go func() {
		errCh <- doWork(ctx)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			fmt.Println("main: worker failed:", err)
			return
		}
		fmt.Println("main: worker finished successfully")
	case <-ctx.Done():
		// If the worker is too slow or hung, we stop waiting.
		fmt.Println("main: context done:", ctx.Err())
	}
}

func doWork(ctx context.Context) error {
	fmt.Println("worker: starting")

	// Simulate some steps.
	for i := 1; i <= 5; i++ {
		// Always check for cancellation.
		select {
		case <-ctx.Done():
			fmt.Println("worker: stopped due to:", ctx.Err())
			return ctx.Err()
		default:
		}

		time.Sleep(500 * time.Millisecond)
		fmt.Println("worker: step", i)

		// Simulate a failure at step 3.
		if i == 3 {
			return errors.New("worker: something went wrong at step 3")
		}
	}

	return nil
}
