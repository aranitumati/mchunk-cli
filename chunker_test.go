package main

import (
	"strings"
	"testing"
)

const sampleDoc = "# Title\n\nIntro paragraph.\n\n## Usage\n\nRun the tool.\n\n```sh\nmchunk docs/\n```\n\n## Notes\n\nLast words.\n"

func TestHeadingSplits(t *testing.T) {
	chunks := ChunkDocument("doc.md", sampleDoc, 1500)
	if len(chunks) != 3 {
		t.Fatalf("want 3 chunks, got %d", len(chunks))
	}
	want := []struct {
		heading string
		level   int
	}{
		{"Title", 1},
		{"Usage", 2},
		{"Notes", 2},
	}
	for i, w := range want {
		if chunks[i].Heading != w.heading || chunks[i].Level != w.level {
			t.Errorf("chunk %d: got %q/%d, want %q/%d", i, chunks[i].Heading, chunks[i].Level, w.heading, w.level)
		}
		if chunks[i].Path != "doc.md" {
			t.Errorf("chunk %d: path = %q", i, chunks[i].Path)
		}
	}
}

func TestOffsetsMatchSource(t *testing.T) {
	chunks := ChunkDocument("doc.md", sampleDoc, 1500)
	prev := 0
	for _, c := range chunks {
		if c.Start < prev {
			t.Fatalf("offsets not monotonic: %d after %d", c.Start, prev)
		}
		if c.Start >= c.End || c.End > len(sampleDoc) {
			t.Fatalf("offset out of range: %d..%d", c.Start, c.End)
		}
		if got := strings.TrimSpace(sampleDoc[c.Start:c.End]); got != c.Text {
			t.Errorf("slice %d..%d = %q, chunk text %q", c.Start, c.End, got, c.Text)
		}
		if c.Chars != len(c.Text) {
			t.Errorf("chars = %d, text length = %d", c.Chars, len(c.Text))
		}
		prev = c.Start
	}
}

func TestMaxCharsSplitsParagraphs(t *testing.T) {
	doc := "# A\n\n" + strings.Repeat("word ", 40) + "\n\n" + strings.Repeat("more ", 40) + "\n"
	chunks := ChunkDocument("big.md", doc, 120)
	if len(chunks) < 2 {
		t.Fatalf("want at least 2 chunks, got %d", len(chunks))
	}
	for i, c := range chunks {
		if c.Text == "" {
			t.Fatalf("chunk %d is empty", i)
		}
	}
}

func TestParseHeading(t *testing.T) {
	cases := []struct {
		line  string
		level int
		title string
		ok    bool
	}{
		{"## Usage", 2, "Usage", true},
		{"#nospace", 0, "", false},
		{"####### seven", 0, "", false},
		{"plain text", 0, "", false},
	}
	for _, c := range cases {
		level, title, ok := parseHeading(c.line)
		if ok != c.ok || level != c.level || title != c.title {
			t.Errorf("parseHeading(%q) = %d, %q, %v", c.line, level, title, ok)
		}
	}
}
