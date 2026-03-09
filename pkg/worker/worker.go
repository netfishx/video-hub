// Package worker provides a generic async batch worker.
package worker

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Handler is a callback that processes a batch of items.
type Handler[T any] func(batch []T)

// Worker collects items and processes them in batches.
type Worker[T any] struct {
	ch            chan T
	done          chan struct{}
	closed        atomic.Bool
	closeOnce     sync.Once
	handler       Handler[T]
	batchSize     int
	flushInterval time.Duration
}

// New creates a Worker. bufSize is the channel buffer capacity.
// batchSize is the max items per batch. flushInterval is the max time between flushes.
func New[T any](bufSize, batchSize int, flushInterval time.Duration, handler Handler[T]) *Worker[T] {
	return &Worker[T]{
		ch:            make(chan T, bufSize),
		done:          make(chan struct{}),
		handler:       handler,
		batchSize:     batchSize,
		flushInterval: flushInterval,
	}
}

// Submit sends an item to the worker for batch processing.
// Returns false if the worker has shut down.
func (w *Worker[T]) Submit(item T) bool {
	if w.closed.Load() {
		return false
	}
	select {
	case w.ch <- item:
		return true
	case <-w.done:
		return false
	}
}

// Done returns a channel that is closed when the worker has fully shut down.
func (w *Worker[T]) Done() <-chan struct{} { return w.done }

// Start begins the background goroutine that collects and flushes batches.
// The worker runs until ctx is cancelled, at which point it drains remaining items.
func (w *Worker[T]) Start(ctx context.Context) {
	go func() { //nolint:gosec // long-lived background worker, not request-scoped
		batch := make([]T, 0, w.batchSize)
		ticker := time.NewTicker(w.flushInterval)
		defer ticker.Stop()

		flush := func() {
			if len(batch) == 0 {
				return
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("batch handler panic", "component", "worker", "recover", r)
					}
				}()
				w.handler(batch)
			}()
			batch = make([]T, 0, w.batchSize)
		}

		for {
			select {
			case item := <-w.ch:
				batch = append(batch, item)
				if len(batch) >= w.batchSize {
					flush()
				}
			case <-ticker.C:
				flush()
			case <-ctx.Done():
				w.closed.Store(true)
				// Drain remaining items from the channel.
				for {
					select {
					case item := <-w.ch:
						batch = append(batch, item)
					default:
						flush()
						w.closeOnce.Do(func() { close(w.done) })
						return
					}
				}
			}
		}
	}()
}
