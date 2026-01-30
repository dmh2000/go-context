package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	// Root context for entire operation.
	ctx := context.Background()

	// Level 1 call (no goroutine here, but could be).
	if err := level1(ctx); err != nil {
		fmt.Println("main: got error from level1:", err)
		return
	}

	fmt.Println("main: completed successfully")
}

// level1: spawns level2 as a goroutine and waits for its error.
func level1(ctx context.Context) error {
	fmt.Println("level1: start")

	errCh := make(chan error, 1)

	go func() {
		errCh <- level2(ctx)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			// Propagate error up.
			return fmt.Errorf("level1: level2 failed: %w", err)
		}
		fmt.Println("level1: level2 finished ok")
		return nil
	case <-ctx.Done():
		// Context canceled or timed out.
		return fmt.Errorf("level1: context done: %w", ctx.Err())
	}
}

// level2: creates a child context and spawns level3.
func level2(parent context.Context) error {
	fmt.Println("level2: start")

	// Child context for level3; could add its own timeout here if desired.
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	errCh := make(chan error, 1)

	go func() {
		errCh <- level3(ctx)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			// On error from level3, we can cancel its context (if not already)
			// and propagate the error up.
			cancel()
			return fmt.Errorf("level2: level3 failed: %w", err)
		}
		fmt.Println("level2: level3 finished ok")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("level2: context done: %w", ctx.Err())
	}
}

// level3: does some work and then fails.
func level3(ctx context.Context) error {
	fmt.Println("level3: start")

	// Simulate some work steps.
	for i := 1; i <= 3; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("level3: canceled: %w", ctx.Err())
		default:
			fmt.Println("level3: working, step", i)
			time.Sleep(500 * time.Millisecond)
		}
	}

	// Simulate a failure at the bottom of the call tree.
	return errors.New("level3: simulated failure")
}
