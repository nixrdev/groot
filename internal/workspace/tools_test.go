package workspace

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceRejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	w, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.resolve("../outside", true); err == nil {
		t.Fatal("accepted traversal")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.resolve("link/file", true); err == nil {
		t.Fatal("accepted symlink escape for write")
	}
	if _, err := w.resolve("link", false); err == nil {
		t.Fatal("accepted symlink escape for read")
	}
}

func TestWriteAndReadFile(t *testing.T) {
	w, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tools := w.Tools()
	if _, err := tools[2].Run(context.Background(), json.RawMessage(`{"path":"hello.txt","content":"hello"}`)); err != nil {
		t.Fatal(err)
	}
	got, err := tools[1].Run(context.Background(), json.RawMessage(`{"path":"hello.txt"}`))
	if err != nil || strings.TrimSpace(got) != "hello" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}
