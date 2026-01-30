# Go Context Examples

This repository contains a collection of Go programs demonstrating various patterns for using the `context.Context` type. The examples progress from simple cancellation to complex multi-level error propagation, providing a practical guide to context management in concurrent Go programs.

## Table of Contents

- [Overview of context.Context](#overview-of-contextcontext)
- [Programs](#programs)
  - [cancel](#cancel---basic-cancellation)
  - [timeout](#timeout---automatic-timeout-cancellation)
  - [fail](#fail---error-handling-with-context)
  - [cancel3](#cancel3---multi-level-cancellation-hierarchy)
  - [fail3](#fail3---multi-level-error-propagation)
- [Key Context Patterns](#key-context-patterns)
- [Running the Examples](#running-the-examples)

---

## Overview of context.Context

The `context.Context` type in Go provides a standardized way to:

1. **Propagate cancellation signals** across goroutine boundaries
2. **Set deadlines and timeouts** for operations
3. **Pass request-scoped values** through the call stack
4. **Manage goroutine lifecycles** in a hierarchical manner

Key functions used in these examples:

| Function | Purpose |
|----------|---------|
| `context.Background()` | Returns an empty context, typically used as the root |
| `context.WithCancel(parent)` | Returns a child context with a cancel function |
| `context.WithTimeout(parent, duration)` | Returns a context that auto-cancels after a duration |
| `ctx.Done()` | Returns a channel that closes when context is canceled |
| `ctx.Err()` | Returns the reason for cancellation (`Canceled` or `DeadlineExceeded`) |

---

## Programs

### cancel - Basic Cancellation

**Location:** `cmd/cancel/cancel.go`

**Purpose:** Demonstrates the fundamental pattern of manual context cancellation between a parent goroutine and a child worker.

#### How It Works

1. `main()` creates a cancellable context using `context.WithCancel(context.Background())`
2. A worker goroutine (`doWork`) is started with this context
3. The worker runs in a loop, checking `ctx.Done()` on each iteration
4. After 2 seconds, `main()` calls `cancel()` to signal the worker to stop
5. The worker detects the cancellation via `ctx.Done()` and exits gracefully

#### Context Usage Details

```go
// Creating a cancellable context
ctx, cancel := context.WithCancel(context.Background())
defer cancel() // Always defer cancel to release resources

// Passing context to worker
go doWork(ctx)

// Signaling cancellation
cancel()
```

The worker uses a `select` statement to check for cancellation:

```go
func doWork(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            // Context was canceled
            fmt.Println("stopped because:", ctx.Err())
            return
        default:
            // Continue working
        }
    }
}
```

#### Key Concepts

- **`defer cancel()`**: Always call cancel to release resources, even if the context wasn't explicitly canceled
- **`ctx.Done()`**: Returns a channel that is closed when the context is canceled
- **`ctx.Err()`**: Returns `context.Canceled` when canceled via `cancel()`

---

### timeout - Automatic Timeout Cancellation

**Location:** `cmd/timeout/timeout.go`

**Purpose:** Demonstrates automatic cancellation using `context.WithTimeout()`, where the context cancels itself after a specified duration.

#### How It Works

1. `main()` creates a context with a 3-second timeout
2. A worker goroutine attempts a task that takes 6 seconds (6 steps of 1 second each)
3. The context automatically cancels after 3 seconds
4. The worker detects the timeout and returns an error
5. `main()` receives notification via either the done channel or `ctx.Done()`

#### Context Usage Details

```go
// Creating a context with automatic timeout
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
```

The worker wraps the context error for better error messages:

```go
func longRunningTask(ctx context.Context) error {
    for i := 1; i <= 6; i++ {
        select {
        case <-ctx.Done():
            return fmt.Errorf("canceled: %w", ctx.Err())
        default:
            // Continue working
        }
    }
    return nil
}
```

#### Key Concepts

- **`context.WithTimeout()`**: Creates a context that automatically cancels after the specified duration
- **`ctx.Err()`**: Returns `context.DeadlineExceeded` when a timeout occurs
- **Error wrapping**: Use `fmt.Errorf("...: %w", ctx.Err())` to wrap context errors with additional information

---

### fail - Error Handling with Context

**Location:** `cmd/fail/fail.go`

**Purpose:** Demonstrates combining context-based cancellation with traditional error handling using error channels.

#### How It Works

1. `main()` creates a context with a 13-second timeout as a safety net
2. A worker goroutine runs and sends its result (or error) to an error channel
3. The worker simulates a failure at step 3 (before the timeout)
4. `main()` uses `select` to wait for either:
   - An error/success from the worker via the error channel
   - A context timeout via `ctx.Done()`

#### Context Usage Details

```go
// Context as a safety timeout
ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
defer cancel()

// Error channel for goroutine communication
errCh := make(chan error, 1)

go func() {
    errCh <- doWork(ctx)
}()

// Wait for worker result or timeout
select {
case err := <-errCh:
    // Handle worker result
case <-ctx.Done():
    // Handle timeout
}
```

The worker checks for cancellation before each step:

```go
func doWork(ctx context.Context) error {
    for i := 1; i <= 5; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }
        // Do work...
        if i == 3 {
            return errors.New("something went wrong")
        }
    }
    return nil
}
```

#### Key Concepts

- **Error channel pattern**: Use buffered channels (`make(chan error, 1)`) to receive errors from goroutines
- **Dual-channel select**: Monitor both business logic errors and context cancellation
- **Context as safety net**: The timeout ensures the program doesn't hang if a worker gets stuck

---

### cancel3 - Multi-Level Cancellation Hierarchy

**Location:** `cmd/cancel3/cancel3.go`

**Purpose:** Demonstrates cascading cancellation through a three-level goroutine hierarchy, showing how parent context cancellation propagates to all descendants.

#### How It Works

1. `main()` creates a root context and starts `firstWorker`
2. `firstWorker` creates a child context and starts `secondWorker`
3. All three levels run concurrently, each checking their respective context
4. When `main()` cancels the root context:
   - `firstWorker` detects cancellation via `ctx.Done()`
   - `firstWorker` cancels its child context
   - `secondWorker` detects cancellation and exits
5. Cancellation cascades through the entire tree

#### Context Hierarchy

```
main (rootCtx)
  └── firstWorker (rootCtx)
        └── secondWorker (childCtx derived from rootCtx)
```

#### Context Usage Details

Each level creates a child context for its children:

```go
func firstWorker(ctx context.Context) {
    // Create child context for secondWorker
    childCtx, childCancel := context.WithCancel(ctx)
    defer childCancel()

    go secondWorker(childCtx)

    for {
        select {
        case <-ctx.Done():
            // Parent was canceled, cleanup child
            childCancel()
            return
        default:
            // Continue working
        }
    }
}
```

#### Key Concepts

- **Context inheritance**: Child contexts inherit cancellation from parents
- **Explicit child cleanup**: While cancellation propagates automatically, explicitly calling `childCancel()` is good practice
- **Hierarchical goroutine management**: Each level is responsible for its immediate children
- **Defer pattern**: `defer childCancel()` ensures cleanup even if the function returns early

---

### fail3 - Multi-Level Error Propagation

**Location:** `cmd/fail3/fail3.go`

**Purpose:** Demonstrates error propagation through a three-level call hierarchy, combining context cancellation with error wrapping for detailed error traces.

#### How It Works

1. `main()` calls `level1()` with a background context
2. `level1()` spawns `level2()` as a goroutine and waits for its result
3. `level2()` creates a child context, spawns `level3()`, and waits
4. `level3()` performs work and simulates a failure
5. The error propagates up through each level, being wrapped at each step:
   - `level3` returns: `"level3: simulated failure"`
   - `level2` wraps: `"level2: level3 failed: level3: simulated failure"`
   - `level1` wraps: `"level1: level2 failed: level2: level3 failed: level3: simulated failure"`

#### Context Usage Details

Each level creates an error channel and uses select to handle both errors and context cancellation:

```go
func level2(parent context.Context) error {
    // Create child context
    ctx, cancel := context.WithCancel(parent)
    defer cancel()

    errCh := make(chan error, 1)
    go func() {
        errCh <- level3(ctx)
    }()

    select {
    case err := <-errCh:
        if err != nil {
            cancel() // Cancel child on error
            return fmt.Errorf("level2: level3 failed: %w", err)
        }
        return nil
    case <-ctx.Done():
        return fmt.Errorf("level2: context done: %w", ctx.Err())
    }
}
```

#### Error Wrapping Pattern

Using `%w` verb preserves the error chain for `errors.Is()` and `errors.As()`:

```go
return fmt.Errorf("level1: level2 failed: %w", err)
```

#### Key Concepts

- **Error wrapping with `%w`**: Preserves the original error while adding context
- **Bidirectional communication**: Errors flow up, cancellation flows down
- **Cancel on error**: When a child fails, cancel its context to stop any remaining work
- **Combined patterns**: Uses both error channels and context cancellation together

---

## Key Context Patterns

### Pattern 1: Basic Cancellation Loop

```go
for {
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        // Do work
    }
}
```

### Pattern 2: Error Channel with Context

```go
errCh := make(chan error, 1)
go func() {
    errCh <- doWork(ctx)
}()

select {
case err := <-errCh:
    // Handle result
case <-ctx.Done():
    // Handle timeout/cancellation
}
```

### Pattern 3: Child Context Creation

```go
childCtx, cancel := context.WithCancel(parentCtx)
defer cancel()
go childWorker(childCtx)
```

### Pattern 4: Error Wrapping

```go
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}
```

---

## Running the Examples

Each program can be run from the repository root:

```bash
# Basic cancellation
go run cmd/cancel/cancel.go

# Timeout example
go run cmd/timeout/timeout.go

# Error handling
go run cmd/fail/fail.go

# Multi-level cancellation
go run cmd/cancel3/cancel3.go

# Multi-level error propagation
go run cmd/fail3/fail3.go
```

---

## Summary

| Program | Context Function | Key Demonstration |
|---------|------------------|-------------------|
| cancel | `WithCancel` | Manual cancellation signaling |
| timeout | `WithTimeout` | Automatic deadline-based cancellation |
| fail | `WithTimeout` | Error channels combined with context |
| cancel3 | `WithCancel` | Hierarchical cancellation propagation |
| fail3 | `WithCancel` | Error wrapping and propagation |

These examples progress from simple to complex, building a foundation for understanding how to properly manage concurrent operations in Go using the context package.
