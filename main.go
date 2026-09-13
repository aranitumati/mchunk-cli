package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("mchunk", flag.ContinueOnError)
	maxChars := flags.Int("max-chars", 1500, "upper bound for one chunk in bytes")
	out := flags.String("out", "", "write JSONL to this file instead of stdout")
	skipHidden := flags.Bool("skip-hidden", true, "ignore dot files and directories")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *maxChars < 1 {
		return fmt.Errorf("max-chars must be positive, got %d", *maxChars)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("usage: mchunk [flags] <path>...")
	}

	files, err := collect(flags.Args(), *skipHidden)
	if err != nil {
		return err
	}

	dst := os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer f.Close()
		dst = f
	}

	w := bufio.NewWriter(dst)
	enc := json.NewEncoder(w)
	chunks := 0
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, c := range ChunkDocument(path, string(src), *maxChars) {
			if err := enc.Encode(c); err != nil {
				return err
			}
			chunks++
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "files=%d chunks=%d\n", len(files), chunks)
	return nil
}

func collect(paths []string, skipHidden bool) ([]string, error) {
	files := make([]string, 0, 16)
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, root)
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if skipHidden && path != root && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ".md") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}
