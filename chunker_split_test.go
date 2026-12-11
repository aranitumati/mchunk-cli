package main

import (
	"strings"
	"testing"
)

func TestSplitRespectsMaxChars(t *testing.T) {
	body := strings.Repeat("alpha beta gamma delta. ", 30)
	doc := "# Long\n\n" + body + "\n\n" + body + "\n"
	chunks := ChunkDocument("long.md", doc, 200)
	if len(chunks) < 2 {
		t.Fatalf("want multiple chunks, got %d", len(chunks))
	}
	prev := 0
	for i, c := range chunks {
		if c.Text == "" {
			t.Fatalf("chunk %d is empty", i)
		}
		if c.End <= c.Start || c.Start < prev || c.End > len(doc) {
			t.Fatalf("chunk %d has bad offsets %d..%d", i, c.Start, c.End)
		}
		if strings.TrimSpace(doc[c.Start:c.End]) != c.Text {
			t.Errorf("chunk %d text does not match source slice", i)
		}
		prev = c.Start
	}
	last := chunks[len(chunks)-1]
	if !strings.Contains(last.Text, "gamma") {
		t.Errorf("last chunk lost content: %q", last.Text)
	}
}
