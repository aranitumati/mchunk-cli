# mchunk-cli

Chunk Markdown files by heading and emit one JSON object per line, with byte offsets into the source file.

## Quick start

go build -o mchunk .
./mchunk docs/ --max-chars 1500

files=3 chunks=7

Each chunk goes to stdout as JSONL:

{"path":"docs/guide.md","heading":"Install","level":2,"start":0,"end":184,"chars":184,"text":"## Install\n\n..."}
{"path":"docs/guide.md","heading":"Usage","level":2,"start":185,"end":402,"chars":217,"text":"## Usage\n\n..."}

Pass `--out chunks.jsonl` when a downstream job wants a file instead.

## How it works

1. Every path argument is resolved; directories are walked for `*.md`, sorted by name.
2. A line starting with one to six `#` characters plus a space opens a new section.
3. A section longer than `--max-chars` is split again on blank lines, so paragraph boundaries survive.
4. `start` and `end` are byte offsets into the original file, so a chunk can be cut back out of the source.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--max-chars` | `1500` | Upper bound for one chunk, measured in bytes |
| `--out` | stdout | File to write JSONL into |
| `--skip-hidden` | `true` | Ignore dot files and dot directories while walking |

Exit codes: `0` on success, `1` on a bad flag, an unreadable path, or a write failure.

## Output fields

| Field | Type | Notes |
| --- | --- | --- |
| `path` | string | Path exactly as it was walked |
| `heading` | string | Nearest heading above the chunk |
| `level` | int | Heading depth, `0` before the first heading |
| `start`, `end` | int | Byte offsets into the source file |
| `chars` | int | Byte length of `text` |
| `text` | string | Trimmed chunk body, heading included |

## Project layout

main.go          flag parsing, directory walk, JSONL encoding
chunker.go       heading detection, offset tracking, paragraph splitting
chunker_test.go  unit tests for splits and offsets

## Development

go vet ./...
go test ./...

## Limitations

A single paragraph larger than `--max-chars` is emitted whole, so the limit is a target rather than a hard ceiling. Setext headings are treated as plain text, and each file is read fully into memory before chunking.

## License

MIT, see LICENSE.
