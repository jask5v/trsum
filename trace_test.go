package main

import (
	"math"
	"strings"
	"testing"
)

const sampleTraces = `{"route":"/checkout","method":"POST","status":200,"latency_ms":10}
{"route":"/checkout","method":"POST","status":200,"latency_ms":30}

{"route":"/health","method":"GET","status":200,"latency_ms":5}
{"route":"/checkout","method":"POST","status":500,"latency_ms":50}
`

func TestSummarizeByRoute(t *testing.T) {
	rows, err := summarize(strings.NewReader(sampleTraces), "route")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d groups, want 2", len(rows))
	}
	checkout := rows[0]
	if checkout.Group != "/checkout" || checkout.Count != 3 {
		t.Fatalf("unexpected checkout row: %+v", checkout)
	}
	if checkout.P50 != 30 || checkout.P90 != 46 || checkout.Max != 50 {
		t.Fatalf("unexpected checkout percentiles: %+v", checkout)
	}
	if math.Abs(checkout.Mean-30) > 1e-9 {
		t.Fatalf("unexpected checkout mean: %v", checkout.Mean)
	}
	if rows[1].Group != "/health" || rows[1].Count != 1 {
		t.Fatalf("unexpected health row: %+v", rows[1])
	}
}

func TestSummarizeByStatus(t *testing.T) {
	rows, err := summarize(strings.NewReader(sampleTraces), "status")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d status groups, want 2", len(rows))
	}
	if rows[0].Group != "200" || rows[0].Count != 3 {
		t.Fatalf("unexpected 200 row: %+v", rows[0])
	}
	if rows[1].Group != "500" || rows[1].Count != 1 {
		t.Fatalf("unexpected 500 row: %+v", rows[1])
	}
}

func TestPercentileInterpolation(t *testing.T) {
	cases := []struct {
		name   string
		values []float64
		p      float64
		want   float64
	}{
		{name: "median", values: []float64{10, 20, 30, 40}, p: 50, want: 25},
		{name: "p90", values: []float64{10, 20, 30, 40}, p: 90, want: 37},
		{name: "low", values: []float64{10, 20}, p: 0, want: 10},
		{name: "high", values: []float64{10, 20}, p: 100, want: 20},
		{name: "empty", values: nil, p: 50, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := percentile(tc.values, tc.p)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("percentile(%v, %v) = %v, want %v", tc.values, tc.p, got, tc.want)
			}
		})
	}
}

func TestSummarizeRejectsNegativeLatency(t *testing.T) {
	_, err := summarize(strings.NewReader(`{"route":"/x","latency_ms":-1}`), "route")
	if err == nil {
		t.Fatal("expected negative latency error")
	}
	if !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("unexpected error: %v", err)
	}
}
