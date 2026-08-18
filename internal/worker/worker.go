// Package worker hosts background tasks that operate on the service layer
// outside of an HTTP request lifecycle, e.g. auto-closing expired records.
package worker

import (
	"context"
	"log"
	"time"

	"campus-lost-found/internal/model"
	"campus-lost-found/internal/service"
)

// Expiry is a background task that periodically closes OPEN items older than
// the configured threshold. It is safe to run concurrently with HTTP handlers.
type Expiry struct {
	svc       *service.Service
	threshold time.Duration
	interval  time.Duration
	actor     model.Actor
	stop      chan struct{}
	done      chan struct{}
}

// NewExpiry constructs a stoppable expiry task.
func NewExpiry(svc *service.Service, threshold, interval time.Duration) *Expiry {
	return &Expiry{
		svc:       svc,
		threshold: threshold,
		interval:  interval,
		actor:     model.Actor{ID: "system", Name: "system-worker", Role: model.RoleAdmin},
		stop:      make(chan struct{}),
		done:      make(chan struct{}),
	}
}

// Start launches the ticker loop in a goroutine.
func (e *Expiry) Start() {
	go e.run()
}

func (e *Expiry) run() {
	defer close(e.done)
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	e.tick()
	for {
		select {
		case <-ticker.C:
			e.tick()
		case <-e.stop:
			return
		}
	}
}

func (e *Expiry) tick() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	n, err := e.svc.CloseExpired(ctx, e.threshold, e.actor)
	if err != nil {
		log.Printf("worker: expiry sweep failed: %v", err)
		return
	}
	if n > 0 {
		log.Printf("worker: expiry sweep closed %d item(s)", n)
	}
}

// Stop signals the loop and waits for it to finish.
func (e *Expiry) Stop() {
	select {
	case <-e.done:
		return
	default:
	}
	close(e.stop)
	<-e.done
}
