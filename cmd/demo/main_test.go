package main

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestRunCancellation(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan struct{})
		go func() {
			run(ctx)
			close(done)
		}()

		synctest.Wait()
		select {
		case <-done:
			t.Fatal("run() returned before cancellation")
		default:
		}

		cancel()
		synctest.Wait()
		<-done
	})
}
