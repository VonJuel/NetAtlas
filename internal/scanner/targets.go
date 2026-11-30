package scanner

import (
	"fmt"
	"net/netip"
	"strings"
)

const MaxHosts = 1024

type interval struct{ first, last uint32 }

func ParseTargets(targets, exclusions, allowed []string) ([]netip.Addr, error) {
	if len(targets) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}
	allow, err := parseIntervals(allowed)
	if err != nil {
		return nil, fmt.Errorf("allowed ranges: %w", err)
	}
	exclude, err := parseIntervals(exclusions)
	if err != nil {
		return nil, fmt.Errorf("exclusions: %w", err)
	}
	seen := make(map[uint32]struct{})
	result := make([]netip.Addr, 0)
	for _, target := range targets {
		r, err := parseInterval(target)
		if err != nil {
			return nil, err
		}
		if uint64(r.last)-uint64(r.first)+1 > MaxHosts {
			return nil, fmt.Errorf("target %q exceeds %d addresses", target, MaxHosts)
		}
		for n := r.first; ; n++ {
			if !contains(allow, n) {
				return nil, fmt.Errorf("address %s is outside allowed ranges", fromUint(n))
			}
			if !contains(exclude, n) {
				if _, exists := seen[n]; !exists {
					seen[n] = struct{}{}
					result = append(result, fromUint(n))
					if len(result) > MaxHosts {
						return nil, fmt.Errorf("scan exceeds %d addresses", MaxHosts)
					}
				}
			}
			if n == r.last {
				break
			}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("all target addresses were excluded")
	}
	return result, nil
}

func DefaultAllowed() []string {
	return []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "169.254.0.0/16"}
}

func parseIntervals(values []string) ([]interval, error) {
	result := make([]interval, 0, len(values))
	for _, value := range values {
		r, err := parseInterval(value)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}

func parseInterval(raw string) (interval, error) {
	value := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), "–", "-"), "—", "-")
	if value == "" {
		return interval{}, fmt.Errorf("empty address or range")
	}
	if strings.Contains(value, "/") {
		prefix, err := netip.ParsePrefix(value)
		if err != nil || !prefix.Addr().Is4() {
			return interval{}, fmt.Errorf("invalid IPv4 CIDR %q", value)
		}
		prefix = prefix.Masked()
		first := toUint(prefix.Addr())
		bits := uint(32 - prefix.Bits())
		last := first | uint32((uint64(1)<<bits)-1)
		// Network and broadcast are not host addresses except in /31 and /32.
		if bits >= 2 {
			first++
			last--
		}
		return interval{first, last}, nil
	}
	parts := strings.Split(value, "-")
	if len(parts) > 2 {
		return interval{}, fmt.Errorf("invalid IPv4 range %q", value)
	}
	first, err := netip.ParseAddr(strings.TrimSpace(parts[0]))
	if err != nil || !first.Is4() {
		return interval{}, fmt.Errorf("invalid IPv4 address %q", parts[0])
	}
	last := first
	if len(parts) == 2 {
		last, err = netip.ParseAddr(strings.TrimSpace(parts[1]))
		if err != nil || !last.Is4() || toUint(last) < toUint(first) {
			return interval{}, fmt.Errorf("invalid IPv4 range %q", value)
		}
	}
	return interval{toUint(first), toUint(last)}, nil
}

func contains(ranges []interval, value uint32) bool {
	for _, r := range ranges {
		if value >= r.first && value <= r.last {
			return true
		}
	}
	return false
}

func toUint(ip netip.Addr) uint32 {
	b := ip.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

func fromUint(value uint32) netip.Addr {
	return netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
}
