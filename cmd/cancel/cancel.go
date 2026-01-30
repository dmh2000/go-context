package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a root context with cancellation.
	ctx, cancel := context.WithCancel(context.Background())

	// Always ensure you call cancel to release resources.
	defer cancel()

	// Start some work that listens for cancellation.
	go doWork(ctx)

	// Let the work run for a bit.
	time.Sleep(2 * time.Second)

	fmt.Println("main: asking work to stop")
	// Signal cancellation to all children of ctx.
	cancel()

	// Give goroutine time to print its message.
	time.Sleep(5000 * time.Millisecond)
}

func doWork(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// ctx.Done() is closed when the context is cancelled or times out.
			fmt.Println("doWork: stopped because:", ctx.Err())
			return
		default:
			fmt.Println("doWork: working...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}
