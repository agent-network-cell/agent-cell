package mobility

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRebindAndRecover(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var selected atomic.Value
	a := Network{IP: "192.168.1.10", Index: 1, Prefix: "192.168.1.0/24"}
	b := Network{IP: "192.168.2.10", Index: 2, Prefix: "192.168.2.0/24"}
	selected.Store(a)
	type event struct {
		network Network
		addr    string
	}
	started := make(chan event, 16)
	stopped := make(chan event, 16)
	var count atomic.Int32
	start := func(ctx context.Context, n Network) (Session, error) {
		// Real TCP listener, injected interface snapshots; no OS network changes.
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return Session{}, err
		}
		if count.Add(1) != 1 {
			t.Error("overlapping sessions")
		}
		e := event{n, l.Addr().String()}
		done := make(chan struct{})
		var once sync.Once
		stop := func() { once.Do(func() { l.Close(); count.Add(-1); stopped <- e; close(done) }) }
		started <- e
		return Session{Done: done, Stop: stop}, nil
	}
	finished := make(chan struct{})
	go func() {
		Run(ctx, 10*time.Millisecond, func() Network { return selected.Load().(Network) }, start)
		close(finished)
	}()
	wait := func(ch <-chan event) event {
		t.Helper()
		select {
		case e := <-ch:
			return e
		case <-time.After(2 * time.Second):
			t.Fatal("timeout")
			return event{}
		}
	}
	first := wait(started)
	if first.network != a {
		t.Fatal(first)
	}
	c, err := net.DialTimeout("tcp", first.addr, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	selected.Store(b)
	if e := wait(stopped); e != first {
		t.Fatal(e)
	}
	second := wait(started)
	if second.network != b {
		t.Fatal(second)
	}
	if c, err := net.DialTimeout("tcp", first.addr, 100*time.Millisecond); err == nil {
		c.Close()
		t.Fatal("old listener still open")
	}
	selected.Store(Network{})
	if e := wait(stopped); e != second {
		t.Fatal(e)
	}
	selected.Store(a)
	if e := wait(started); e.network != a {
		t.Fatal(e)
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown timeout")
	}
	if count.Load() != 0 {
		t.Fatal("session leaked")
	}
}

func TestRetryAndUnexpectedExit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var tries atomic.Int32
	started := make(chan chan struct{}, 4)
	exited := make(chan struct{})
	go func() {
		Run(ctx, 10*time.Millisecond, func() Network { return Network{IP: "10.0.0.1"} }, func(context.Context, Network) (Session, error) {
			if tries.Add(1) == 1 {
				return Session{}, errors.New("bind failure")
			}
			done := make(chan struct{})
			var once sync.Once
			stop := func() { once.Do(func() { close(done) }) }
			started <- done
			return Session{Done: done, Stop: func() {
				select {
				case <-done:
				default:
					stop()
				}
			}}, nil
		})
		close(exited)
	}()
	wait := func() chan struct{} {
		select {
		case d := <-started:
			return d
		case <-time.After(2 * time.Second):
			t.Fatal("retry timeout")
			return nil
		}
	}
	d := wait()
	close(d)
	wait()
	cancel()
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown timeout")
	}
	if tries.Load() < 3 {
		t.Fatal(tries.Load())
	}
}
