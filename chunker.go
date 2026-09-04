package main

import "strings"

// Chunk is one JSONL record: a contiguous slice of a Markdown file.
type Chunk struct {
	Path    string `json:"path"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Chars   int    `json:"chars"`
	Text    string `json:"text"`
}

type line struct {
	text  string
	start int
}

type span struct {
	start int
	end   int
}

// ChunkDocument splits src into chunks of at most maxChars bytes, opening a
// new chunk at every ATX heading.
func ChunkDocument(path, src string, maxChars int) []Chunk {
	if maxChars < 1 {
		maxChars = 1
	}
	base := make([]Chunk, 0, 8)
	start := 0
	heading := ""
	level := 0

	emit := func(end int) {
		if end <= start {
			return
		}
		raw := src[start:end]
		text := strings.Trim(raw, " \t\r\n")
		if text == "" {
			start = end
			return
		}
		lead := len(raw) - len(strings.TrimLeft(raw, " \t\r\n"))
		base = append(base, Chunk{
			Path:    path,
			Heading: heading,
			Level:   level,
			Start:   start + lead,
			End:     start + lead + len(text),
			Chars:   len(text),
			Text:    text,
		})
	}

	for _, ln := range scanLines(src) {
		if lvl, title, ok := parseHeading(ln.text); ok {
			emit(ln.start)
			start = ln.start
			heading = title
			level = lvl
		}
	}
	emit(len(src))

	out := make([]Chunk, 0, len(base))
	for _, c := range base {
		out = append(out, splitChunk(c, maxChars)...)
	}
	return out
}

// splitChunk breaks an oversized chunk on blank lines, keeping paragraphs
// whole when they already fit.
func splitChunk(c Chunk, maxChars int) []Chunk {
	if c.Chars <= maxChars {
		return []Chunk{c}
	}
	out := make([]Chunk, 0, 4)
	curStart := -1
	curEnd := 0
	for _, p := range paragraphs(c.Text) {
		if curStart >= 0 && p.end-curStart > maxChars {
			out = append(out, makeChunk(c, curStart, curEnd))
			curStart = -1
		}
		if curStart < 0 {
			curStart = p.start
		}
		curEnd = p.end
	}
	if curStart >= 0 {
		out = append(out, makeChunk(c, curStart, curEnd))
	}
	if len(out) == 0 {
		return []Chunk{c}
	}
	return out
}

func makeChunk(parent Chunk, start, end int) Chunk {
	raw := parent.Text[start:end]
	text := strings.Trim(raw, " \t\r\n")
	lead := len(raw) - len(strings.TrimLeft(raw, " \t\r\n"))
	return Chunk{
		Path:    parent.Path,
		Heading: parent.Heading,
		Level:   parent.Level,
		Start:   parent.Start + start + lead,
		End:     parent.Start + start + lead + len(text),
		Chars:   len(text),
		Text:    text,
	}
}

func paragraphs(s string) []span {
	out := make([]span, 0, 8)
	start := 0
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '\n' && s[i+1] == '\n' {
			if i > start {
				out = append(out, span{start, i})
			}
			start = i + 2
			i++
		}
	}
	if start < len(s) {
		out = append(out, span{start, len(s)})
	}
	return out
}

func scanLines(src string) []line {
	out := make([]line, 0, 64)
	start := 0
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			out = append(out, line{text: src[start:i], start: start})
			start = i + 1
		}
	}
	if start < len(src) {
		out = append(out, line{text: src[start:], start: start})
	}
	return out
}

func parseHeading(text string) (int, string, bool) {
	trimmed := strings.TrimRight(text, " \t")
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(trimmed) || trimmed[n] != ' ' {
		return 0, "", false
	}
	title := strings.TrimSpace(trimmed[n+1:])
	if title == "" {
		return 0, "", false
	}
	return n, title, true
}
