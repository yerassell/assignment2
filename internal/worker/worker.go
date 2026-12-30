package worker

import (
	"context"
	"log"
	"time"
)

type Stats interface {
	Requests() int64
	Keys() int
}

type Worker struct {
	stats    Stats
	interval time.Duration
	done     chan struct{}
}

func New(stats Stats, interval time.Duration) *Worker {
	return &Worker{stats: stats, interval: interval, done: make(chan struct{})}
}

func (w *Worker) Start(ctx context.Context) { go w.run(ctx) }

func (w *Worker) run(ctx context.Context) {
	defer close(w.done)
	t := time.NewTicker(w.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("worker: stopping")
			return
		case <-t.C:
			log.Printf("worker: requests=%d keys=%d", w.stats.Requests(), w.stats.Keys())
		}
	}
}

func (w *Worker) Done() <-chan struct{} { return w.done }
