package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilesizeFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	c := &FilesizeCmd{Out: &buf}
	if err := c.Run(nil, []string{f}); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}
	if got := strings.TrimSpace(buf.String()); got != "5 B" {
		t.Fatalf("expected %q, got %q", "5 B", got)
	}
}

func TestFilesizeDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.bin"), make([]byte, 1024), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "b.bin"), make([]byte, 1024), 0644); err != nil {
		t.Fatal(err)
	}

	size, err := pathSize(dir)
	if err != nil {
		t.Fatalf("pathSize() returned error: %v", err)
	}
	if size != 2048 {
		t.Fatalf("expected 2048, got %d", size)
	}
}

func TestFilesizeMultiplePaths(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, make([]byte, 10), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, make([]byte, 2048), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	c := &FilesizeCmd{Out: &buf}
	if err := c.Run(nil, []string{a, b}); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), buf.String())
	}
	if !strings.HasPrefix(lines[0], "10 B\t") || !strings.HasPrefix(lines[1], "2.0 KB\t") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}

func TestFilesizeMissingPath(t *testing.T) {
	c := &FilesizeCmd{}
	if err := c.Run(nil, []string{filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("expected error for missing path, got nil")
	}
}
