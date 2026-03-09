package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorker_BatchSize(t *testing.T) {
	var (
		mu       sync.Mutex
		batches  [][]int
		received = make(chan struct{}, 1)
	)

	w := New[int](64, 3, 10*time.Second, func(batch []int) {
		mu.Lock()
		batches = append(batches, append([]int(nil), batch...))
		mu.Unlock()
		select {
		case received <- struct{}{}:
		default:
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.Start(ctx)

	w.Submit(1)
	w.Submit(2)
	w.Submit(3) // triggers batch

	select {
	case <-received:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for batch")
	}

	mu.Lock()
	require.Len(t, batches, 1)
	assert.Equal(t, []int{1, 2, 3}, batches[0])
	mu.Unlock()

	cancel()
	<-w.Done()
}

func TestWorker_FlushInterval(t *testing.T) {
	var (
		mu       sync.Mutex
		batches  [][]int
		received = make(chan struct{}, 1)
	)

	w := New[int](64, 100, 100*time.Millisecond, func(batch []int) {
		mu.Lock()
		batches = append(batches, append([]int(nil), batch...))
		mu.Unlock()
		select {
		case received <- struct{}{}:
		default:
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.Start(ctx)

	w.Submit(10)
	w.Submit(20)

	select {
	case <-received:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for flush")
	}

	mu.Lock()
	require.Len(t, batches, 1)
	assert.Equal(t, []int{10, 20}, batches[0])
	mu.Unlock()

	cancel()
	<-w.Done()
}

func TestWorker_GracefulShutdown(t *testing.T) {
	var (
		mu      sync.Mutex
		batches [][]string
	)

	w := New[string](64, 100, 10*time.Second, func(batch []string) {
		mu.Lock()
		batches = append(batches, append([]string(nil), batch...))
		mu.Unlock()
	})

	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx)

	w.Submit("a")
	w.Submit("b")

	// Allow items to enter the channel
	time.Sleep(50 * time.Millisecond)

	cancel()
	<-w.Done()

	mu.Lock()
	defer mu.Unlock()

	// All items should have been flushed on shutdown
	var all []string
	for _, b := range batches {
		all = append(all, b...)
	}
	assert.ElementsMatch(t, []string{"a", "b"}, all)
}

func TestWorker_SubmitAfterDone(t *testing.T) {
	w := New[int](8, 2, time.Second, func(_ []int) {})

	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx)

	cancel()
	<-w.Done()

	ok := w.Submit(1)
	assert.False(t, ok, "Submit should return false after shutdown")
}
