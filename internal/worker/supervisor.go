package worker

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// Worker is a long-running background process.
type Worker interface {
	Name() string
	Run(ctx context.Context) error
}

// RunAll starts all workers under a shared errgroup so that if one worker
// exits with an error, the context passed to all others is cancelled.
// Restart logic is intentionally absent — that is the orchestrator's job
// (systemd, Kubernetes restartPolicy, etc.).
func RunAll(ctx context.Context, workers []Worker) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, w := range workers {
		w := w // capture loop variable before goroutine launch
		g.Go(func() error {
			return w.Run(ctx)
		})
	}
	return g.Wait()
}
