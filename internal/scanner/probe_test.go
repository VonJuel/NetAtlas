package scanner

import (
	"context"
	"errors"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunBoundsConcurrencyAndCountsResults(t *testing.T) {
	targets, err := ParseTargets([]string{"192.168.1.0/27"}, nil, DefaultAllowed())
	if err != nil {
		t.Fatal(err)
	}
	var active, peak atomic.Int32
	checked := 0
	probe := func(_ context.Context, ip netip.Addr, _ Options) (Result, bool) {
		current := active.Add(1)
		for {
			previous := peak.Load()
			if current <= previous || peak.CompareAndSwap(previous, current) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		return Result{IP: ip.String()}, true
	}
	err = runWithProbe(context.Background(), targets, Options{Concurrency: 4}, probe, func(result Result, found bool) error {
		if !found || result.IP == "" {
			t.Errorf("invalid result: %+v, found %v", result, found)
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked != len(targets) {
		t.Fatalf("checked %d of %d", checked, len(targets))
	}
	if peak.Load() < 2 || peak.Load() > 4 {
		t.Fatalf("peak concurrency %d", peak.Load())
	}
}

func TestRunCancellationAndCallbackFailure(t *testing.T) {
	targets := []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := runWithProbe(ctx, targets, Options{Concurrency: 1}, func(_ context.Context, _ netip.Addr, _ Options) (Result, bool) {
		called = true
		return Result{}, false
	}, func(Result, bool) error { called = true; return nil })
	if !errors.Is(err, context.Canceled) || called {
		t.Fatalf("cancelled run: err=%v called=%v", err, called)
	}

	want := errors.New("storage failed")
	err = runWithProbe(context.Background(), targets, Options{Concurrency: 1}, func(_ context.Context, _ netip.Addr, _ Options) (Result, bool) {
		return Result{IP: "127.0.0.1"}, true
	}, func(Result, bool) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("callback error = %v", err)
	}
}
