package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Dispatcher interface {
	Dispatch(context.Context, int) error
}
type Worker struct {
	dispatcher Dispatcher
	interval   time.Duration
	logger     *slog.Logger
	wg         sync.WaitGroup
}

func New(dispatcher Dispatcher, interval time.Duration, logger *slog.Logger) *Worker {
	return &Worker{dispatcher: dispatcher, interval: interval, logger: logger}
}
func (w *Worker) Run(ctx context.Context) {
	w.wg.Add(1)
	defer w.wg.Done()
	timer := time.NewTicker(w.interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if err := w.dispatcher.Dispatch(ctx, 25); err != nil && ctx.Err() == nil {
				w.logger.Warn("outbox dispatch failed", "error", err)
			}
		}
	}
}
func (w *Worker) Wait() { w.wg.Wait() }
