package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceExistingFileAndLongPath(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 4; i++ {
		root = filepath.Join(root, strings.Repeat("d", 65))
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "ticket.md")
	for _, want := range []string{"first ticket", "replacement ticket"} {
		tmp, err := os.CreateTemp(root, "ticket-*")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tmp.WriteString(want); err != nil {
			t.Fatal(err)
		}
		if err := tmp.Sync(); err != nil {
			t.Fatal(err)
		}
		if err := tmp.Close(); err != nil {
			t.Fatal(err)
		}
		if err := Replace(tmp.Name(), target); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(target); err != nil || string(got) != want {
			t.Fatalf("target = %q, err = %v, want %q", got, err, want)
		}
		if _, err := os.Stat(tmp.Name()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("temporary source still exists or stat failed: %v", err)
		}
	}
	if err := Replace(filepath.Join(root, "missing.tmp"), target); err == nil {
		t.Fatal("expected failure replacing from missing source")
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "replacement ticket" {
		t.Fatalf("failed replacement changed target: %q, %v", got, err)
	}
}
