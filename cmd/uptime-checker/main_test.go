
package main

import (
	"math"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	lat := []time.Duration{10, 20, 30, 40, 50}
	for i := range lat {
		lat[i] *= time.Millisecond
	}
	if got := percentile(lat, 50); got != 30*time.Millisecond {
		t.Fatalf("p50 = %s, want 30ms", got)
	}
	if got := percentile(nil, 95); got != 0 {
		t.Fatalf("empty p95 = %s, want 0", got)
	}
}

func TestErrorBudgetConsumedPct(t *testing.T) {
	cases := []struct{ avail, slo, want float64 }{
		{100, 99.9, 0},     // perfect: no budget consumed
		{99.95, 99.9, 50},  // half the 0.1% budget
		{99.9, 99.9, 100},  // exactly at budget
		{99.0, 99.9, 1000}, // 10x over budget
	}
	for _, c := range cases {
		got := errorBudgetConsumedPct(c.avail, c.slo)
		if math.Abs(got-c.want) > 0.001 {
			t.Fatalf("errorBudgetConsumedPct(%v,%v) = %v, want %v", c.avail, c.slo, got, c.want)
		}
	}
}
