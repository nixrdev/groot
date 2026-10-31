package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"groot/internal/llm"
	"groot/internal/tools"
)

const maxOutput = 64 << 10

type Workspace struct{ Root string }

func New(root string) (Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Workspace{}, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return Workspace{}, err
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return Workspace{}, fmt.Errorf("workspace root is not a directory: %s", root)
	}
	return Workspace{Root: real}, nil
}

func (w Workspace) Tools() []tools.Tool {
	return []tools.Tool{
		tool{w, "list_files", "List files in a workspace directory. Use a relative path, or . for the root.", `{"type":"object","properties":{"path":{"type":"string"}},"required":["path"],"additionalProperties":false}`, false, w.listFiles},
		tool{w, "read_file", "Read a UTF-8 text file in the workspace.", `{"type":"object","properties":{"path":{"type":"string"}},"required":["path"],"additionalProperties":false}`, false, w.readFile},
		tool{w, "write_file", "Create or replace a UTF-8 text file in the workspace. Its parent directory must exist.", `{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`, true, w.writeFile},
		tool{w, "run_command", "Run a shell command from the workspace root. Use for searches, builds, and tests; the user must approve it.", `{"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}`, true, w.runCommand},
	}
}

type tool struct {
	workspace                 Workspace
	name, description, schema string
	approval                  bool
	run                       func(context.Context, json.RawMessage) (string, error)
}

func (t tool) Spec() llm.ToolSpec {
	return llm.ToolSpec{Name: t.name, Description: t.description, Parameters: json.RawMessage(t.schema)}
}
func (t tool) RequiresApproval() bool { return t.approval }
func (t tool) Run(ctx context.Context, args json.RawMessage) (string, error) {
	return t.run(ctx, args)
}

func decode(args json.RawMessage, target any) error {
	dec := json.NewDecoder(strings.NewReader(string(args)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("invalid tool arguments: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("invalid tool arguments: trailing data")
	}
	return nil
}

func (w Workspace) resolve(path string, forWrite bool) (string, error) {
	if path == "" || filepath.IsAbs(path) {
		return "", errors.New("path must be relative to the workspace")
	}
	joined := filepath.Join(w.Root, path)
	if !within(w.Root, joined) {
		return "", errors.New("path escapes the workspace")
	}
	if forWrite {
		parent, err := filepath.EvalSymlinks(filepath.Dir(joined))
		if err != nil {
			return "", err
		}
		if !within(w.Root, parent) {
			return "", errors.New("path escapes the workspace through a symlink")
		}
		joined = filepath.Join(parent, filepath.Base(joined))
		if info, err := os.Lstat(joined); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("refusing to overwrite a symlink")
		} else if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		return joined, nil
	}
	real, err := filepath.EvalSymlinks(joined)
	if err != nil {
		return "", err
	}
	if !within(w.Root, real) {
		return "", errors.New("path escapes the workspace through a symlink")
	}
	return real, nil
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func (w Workspace) listFiles(_ context.Context, args json.RawMessage) (string, error) {
	var in struct {
		Path string `json:"path"`
	}
	if err := decode(args, &in); err != nil {
		return "", err
	}
	path, err := w.resolve(in.Path, false)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		lines = append(lines, name)
		if len(lines) >= 500 {
			lines = append(lines, "... (truncated)")
			break
		}
	}
	return strings.Join(lines, "\n"), nil
}

func (w Workspace) readFile(_ context.Context, args json.RawMessage) (string, error) {
	var in struct {
		Path string `json:"path"`
	}
	if err := decode(args, &in); err != nil {
		return "", err
	}
	path, err := w.resolve(in.Path, false)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxOutput+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxOutput {
		return string(data[:maxOutput]) + "\n... (truncated)", nil
	}
	return string(data), nil
}

func (w Workspace) writeFile(_ context.Context, args json.RawMessage) (string, error) {
	var in struct{ Path, Content string }
	if err := decode(args, &in); err != nil {
		return "", err
	}
	if len(in.Content) > 1<<20 {
		return "", errors.New("content exceeds 1 MiB")
	}
	path, err := w.resolve(in.Path, true)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(in.Content), 0644); err != nil {
		return "", err
	}
	return "wrote " + in.Path, nil
}

func (w Workspace) runCommand(ctx context.Context, args json.RawMessage) (string, error) {
	var in struct {
		Command string `json:"command"`
	}
	if err := decode(args, &in); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Command) == "" {
		return "", errors.New("command is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", in.Command)
	cmd.Dir = w.Root
	output := &limitedOutput{}
	cmd.Stdout, cmd.Stderr = output, output
	err := cmd.Run()
	result := output.String()
	if err != nil {
		return result, fmt.Errorf("command failed: %w\n%s", err, result)
	}
	return result, nil
}

type limitedOutput struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	truncated bool
}

func (o *limitedOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := len(p)
	remaining := maxOutput - o.buf.Len()
	if remaining > 0 {
		if remaining > len(p) {
			remaining = len(p)
		}
		_, _ = o.buf.Write(p[:remaining])
	}
	if remaining < n {
		o.truncated = true
	}
	return n, nil
}

func (o *limitedOutput) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.truncated {
		return o.buf.String() + "\n... (truncated)"
	}
	return o.buf.String()
}
