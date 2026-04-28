package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"text/tabwriter"
)

type record struct {
	Route     string  `json:"route"`
	Method    string  `json:"method"`
	Status    int     `json:"status"`
	LatencyMS float64 `json:"latency_ms"`
}

type summary struct {
	Group string  `json:"group"`
	Count int     `json:"count"`
	P50   float64 `json:"p50_ms"`
	P90   float64 `json:"p90_ms"`
	P99   float64 `json:"p99_ms"`
	Max   float64 `json:"max_ms"`
	Mean  float64 `json:"mean_ms"`
}

func summarize(r io.Reader, group string) ([]summary, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	values := make(map[string][]float64)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if rec.LatencyMS < 0 {
			return nil, fmt.Errorf("line %d: latency_ms must be non-negative", lineNo)
		}
		key := groupKey(rec, group)
		values[key] = append(values[key], rec.LatencyMS)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan traces: %w", err)
	}
	out := make([]summary, 0, len(values))
	for key, latencies := range values {
		sort.Float64s(latencies)
		out = append(out, summary{
			Group: key,
			Count: len(latencies),
			P50:   percentile(latencies, 50),
			P90:   percentile(latencies, 90),
			P99:   percentile(latencies, 99),
			Max:   latencies[len(latencies)-1],
			Mean:  mean(latencies),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Group < out[j].Group })
	return out, nil
}

func groupKey(rec record, group string) string {
	switch group {
	case "method":
		if rec.Method == "" {
			return "unknown"
		}
		return rec.Method
	case "status":
		if rec.Status == 0 {
			return "unknown"
		}
		return fmt.Sprintf("%d", rec.Status)
	default:
		if rec.Route == "" {
			return "unknown"
		}
		return rec.Route
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	pos := (p / 100) * float64(len(sorted)-1)
	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))
	if lower == upper {
		return sorted[lower]
	}
	weight := pos - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func writeTable(w io.Writer, rows []summary) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "GROUP\tCOUNT\tP50\tP90\tP99\tMAX\tMEAN"); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n", row.Group, row.Count, row.P50, row.P90, row.P99, row.Max, row.Mean); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func writeJSON(w io.Writer, rows []summary) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rows)
}
