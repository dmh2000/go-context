package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Root context for the whole program.
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	fmt.Println("main: starting firstWorker")

	// Start first level goroutine.
	go firstWorker(rootCtx)

	// Let everything run for a bit.
	time.Sleep(2 * time.Second)

	// Now main decides to stop firstWorker (and therefore its children).
	fmt.Println("main: canceling root context")
	rootCancel()

	// Give goroutines time to print their messages before main exits.
	time.Sleep(1 * time.Second)
	fmt.Println("main: exiting")
}

func firstWorker(ctx context.Context) {
	fmt.Println("firstWorker: started")

	// Create a child context for secondWorker.
	childCtx, childCancel := context.WithCancel(ctx)
	defer childCancel() // Ensure the child is canceled when firstWorker returns.

	// Start second level goroutine.
	go secondWorker(childCtx)

	// Simulate work in firstWorker.
	for {
		select {
		case <-ctx.Done():
			fmt.Println("firstWorker: noticed parent cancellation:", ctx.Err())
			// Explicitly cancel the child context (secondWorker) as part of cleanup.
			childCancel()
			fmt.Println("firstWorker: canceled child context and exiting")
			return
		default:
			fmt.Println("firstWorker: working...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func secondWorker(ctx context.Context) {
	fmt.Println("secondWorker: started")
	defer fmt.Println("secondWorker: exiting")

	for {
		select {
		case <-ctx.Done():
			fmt.Println("secondWorker: context canceled:", ctx.Err())
			return
		default:
			fmt.Println("secondWorker: working...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}
