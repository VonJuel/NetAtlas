package scanner

import (
	"strings"
	"testing"
)

func TestParseTargets(t *testing.T) {
	for _, tc := range []struct {
		targets, excludes []string
		want              int
		fail              bool
	}{
		{[]string{"192.168.1.0/30"}, nil, 2, false},
		{[]string{"192.168.1.1-192.168.1.3"}, []string{"192.168.1.2"}, 2, false},
		{[]string{"192.168.1.1", "192.168.1.1"}, nil, 1, false},
		{[]string{"8.8.8.8"}, nil, 0, true},
		{[]string{"192.168.0.0/16"}, nil, 0, true},
		{[]string{"192.168.1.1"}, []string{"192.168.1.1"}, 0, true},
	} {
		got, err := ParseTargets(tc.targets, tc.excludes, DefaultAllowed())
		if (err != nil) != tc.fail || (!tc.fail && len(got) != tc.want) {
			t.Errorf("targets %v: got %d, err %v", tc.targets, len(got), err)
		}
	}
}

func TestTargetBoundariesAndOverlaps(t *testing.T) {
	cases := []struct {
		name    string
		targets []string
		want    []string
	}{
		{"CIDR excludes network and broadcast", []string{"192.168.1.0/30"}, []string{"192.168.1.1", "192.168.1.2"}},
		{"point to point prefix", []string{"192.168.1.4/31"}, []string{"192.168.1.4", "192.168.1.5"}},
		{"single host", []string{"192.168.1.6/32"}, []string{"192.168.1.6"}},
		{"unicode dash and overlap", []string{"192.168.1.10–192.168.1.11", "192.168.1.11"}, []string{"192.168.1.10", "192.168.1.11"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseTargets(tc.targets, nil, DefaultAllowed())
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("addresses = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i].String() != tc.want[i] {
					t.Errorf("address %d = %s, want %s", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestTargetLimitsAndAllowlist(t *testing.T) {
	if _, err := ParseTargets([]string{"192.168.0.0/20"}, nil, DefaultAllowed()); err == nil || !strings.Contains(err.Error(), "1024") {
		t.Fatalf("expected host limit, got %v", err)
	}
	if _, err := ParseTargets([]string{"2001:db8::1"}, nil, DefaultAllowed()); err == nil {
		t.Fatal("IPv6 target accepted")
	}
	if _, err := ParseTargets([]string{"203.0.113.5"}, nil, DefaultAllowed()); err == nil {
		t.Fatal("public target accepted by default")
	}
	got, err := ParseTargets([]string{"203.0.113.5"}, nil, []string{"203.0.113.0/24"})
	if err != nil || len(got) != 1 {
		t.Fatalf("custom allowlist rejected target: %v, %v", got, err)
	}
}
