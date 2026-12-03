package scanner

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

type Result struct {
	IP       string   `json:"ip"`
	Hostname string   `json:"hostname,omitempty"`
	Methods  []string `json:"methods"`
}

type Options struct {
	Concurrency int
	Timeout     time.Duration
	Ports       []int
}

func Probe(ctx context.Context, ip netip.Addr, options Options) (Result, bool) {
	result := Result{IP: ip.String(), Methods: []string{}}
	if ping(ctx, ip, options.Timeout) {
		result.Methods = append(result.Methods, "icmp")
	}
	if ctx.Err() != nil {
		return result, false
	}
	for _, port := range options.Ports {
		dialer := net.Dialer{Timeout: options.Timeout}
		conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), fmt.Sprint(port)))
		if conn != nil {
			_ = conn.Close()
		}
		if err == nil || errors.Is(err, syscall.ECONNREFUSED) {
			result.Methods = append(result.Methods, "tcp")
			break
		}
		if ctx.Err() != nil {
			return result, false
		}
	}
	if len(result.Methods) == 0 {
		return result, false
	}
	lookupCtx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()
	if names, err := net.DefaultResolver.LookupAddr(lookupCtx, ip.String()); err == nil && len(names) > 0 {
		result.Hostname = strings.TrimSuffix(names[0], ".")
	}
	return result, true
}

func ping(ctx context.Context, ip netip.Addr, timeout time.Duration) bool {
	probeCtx, cancel := context.WithTimeout(ctx, timeout+300*time.Millisecond)
	defer cancel()
	var args []string
	if runtime.GOOS == "windows" {
		args = []string{"-n", "1", "-w", fmt.Sprint(timeout.Milliseconds()), ip.String()}
	} else if runtime.GOOS == "darwin" {
		args = []string{"-c", "1", "-W", fmt.Sprint(timeout.Milliseconds()), ip.String()}
	} else {
		args = []string{"-c", "1", "-W", fmt.Sprint(max(1, int(timeout.Seconds()))), ip.String()}
	}
	return exec.CommandContext(probeCtx, "ping", args...).Run() == nil
}

func Run(ctx context.Context, targets []netip.Addr, options Options, onChecked func(Result, bool) error) error {
	return runWithProbe(ctx, targets, options, Probe, onChecked)
}

func runWithProbe(ctx context.Context, targets []netip.Addr, options Options, probe func(context.Context, netip.Addr, Options) (Result, bool), onChecked func(Result, bool) error) error {
	if options.Concurrency < 1 {
		return fmt.Errorf("concurrency must be positive")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan netip.Addr)
	results := make(chan struct {
		result Result
		found  bool
	}, options.Concurrency)
	for i := 0; i < options.Concurrency; i++ {
		go func() {
			for ip := range jobs {
				result, found := probe(ctx, ip, options)
				select {
				case results <- struct {
					result Result
					found  bool
				}{result, found}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, ip := range targets {
			select {
			case jobs <- ip:
			case <-ctx.Done():
				return
			}
		}
	}()
	for i := 0; i < len(targets); i++ {
		select {
		case item := <-results:
			if err := onChecked(item.result, item.found); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
