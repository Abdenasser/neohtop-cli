package monitor

import "testing"

func TestWindowsCPUUsage(t *testing.T) {
	prev := cpuTimes{System: 500, User: 200, Idle: 400}
	for _, tc := range []struct {
		name    string
		current cpuTimes
		want    float32
	}{
		{"fully idle", cpuTimes{System: 600, User: 200, Idle: 500}, 0},
		{"partially busy", cpuTimes{System: 590, User: 210, Idle: 480}, 20},
		{"fully busy", cpuTimes{System: 550, User: 250, Idle: 400}, 100},
		{"no elapsed time", prev, 0},
	} {
		if got := windowsCPUUsage(prev, tc.current); got != tc.want {
			t.Errorf("%s: got %g%%, want %g%%", tc.name, got, tc.want)
		}
	}
}
