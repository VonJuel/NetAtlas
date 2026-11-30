package scanner

import "testing"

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
