// Package mobility supervises one replaceable LAN session independently of local services.
package mobility

import (
	"context"
	"time"
)

// Network identifies a selected interface and address. Prefix changes are significant.
type Network struct {
	IP     string
	Index  int
	Prefix string
}

// Session must close Done after all resources are released. Stop must be idempotent.
type Session struct {
	Done <-chan struct{}
	Stop func()
}

// Run polls for changes, retries failed starts, and stops the previous session
// before starting another. A long wall-clock gap triggers a fresh session after sleep.
// A missing network is represented by an empty IP. The caller owns the local service.
func Run(ctx context.Context, interval time.Duration, selectNetwork func() Network, start func(context.Context, Network) (Session, error)) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var active Session
	var current Network
	stop := func() {
		if active.Stop != nil {
			active.Stop()
			<-active.Done
		}
		active = Session{}
		current = Network{}
	}
	defer stop()
	last := time.Now().UnixNano()
	reconcile := func(force bool) {
		next := selectNetwork()
		if active.Stop != nil && (force || next != current) {
			stop()
		}
		if ctx.Err() != nil || next.IP == "" || active.Stop != nil {
			return
		}
		session, err := start(ctx, next)
		if err != nil {
			return
		}
		active, current = session, next
	}
	reconcile(false)
	for {
		select {
		case <-ctx.Done():
			return
		case <-active.Done:
			stop()
			// Retry at the next tick to avoid spinning if a listener repeatedly fails.
		case <-ticker.C:
			now := time.Now().UnixNano()
			gap := time.Duration(now - last)
			last = now
			reconcile(gap > 3*interval || gap < 0)
		}
	}
}
