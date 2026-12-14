package main

import (
	"strings"
	"testing"
)

func TestSummarizeEmptyInput(t *testing.T) {
	rows, err := summarize(strings.NewReader("\n\n"), "route")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("got %d rows, want 0", len(rows))
	}
}

func TestSummarizeMalformedLine(t *testing.T) {
	_, err := summarize(strings.NewReader(`{"route":"/a"}
not-json
`), "route")
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("unexpected error: %v", err)
	}
}
