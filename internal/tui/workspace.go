package tui

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type workspace struct {
	Dir    string
	Name   string
	InGit  bool
	Branch string
	Dirty  int
}

func inspectWorkspace() workspace {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	w := workspace{Dir: dir, Name: filepath.Base(dir)}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	root, err := gitOutput(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil || root == "" {
		return w
	}
	w.InGit = true
	w.Dir = root
	w.Name = filepath.Base(root)
	w.Branch, _ = gitOutput(ctx, root, "rev-parse", "--abbrev-ref", "HEAD")
	if w.Branch == "" || w.Branch == "HEAD" {
		w.Branch, _ = gitOutput(ctx, root, "rev-parse", "--short", "HEAD")
	}
	if w.Branch == "" {
		w.Branch = "no commits"
	}
	if status, _ := gitOutput(ctx, root, "status", "--porcelain"); status != "" {
		w.Dirty = len(strings.Split(status, "\n"))
	}
	return w
}

type change struct {
	Code    string // porcelain XY code, trimmed
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

func (c change) Untracked() bool { return c.Code == "??" }

func listChanges(dir string) ([]change, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	status, err := gitOutput(ctx, dir, "-c", "core.quotepath=off", "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	counts := map[string][2]int{}
	binary := map[string]bool{}
	if numstat, err := gitOutput(ctx, dir, "-c", "core.quotepath=off", "diff", "--numstat", "HEAD"); err == nil {
		for _, ln := range splitLines(numstat) {
			f := strings.SplitN(ln, "\t", 3)
			if len(f) != 3 {
				continue
			}
			if f[0] == "-" {
				binary[f[2]] = true
				continue
			}
			a, _ := strconv.Atoi(f[0])
			d, _ := strconv.Atoi(f[1])
			counts[f[2]] = [2]int{a, d}
		}
	}

	var files []change
	for _, ln := range splitLines(status) {
		if len(ln) < 4 {
			continue
		}
		path := ln[3:]
		if i := strings.Index(path, " -> "); i >= 0 {
			path = path[i+4:]
		}
		c := change{Code: strings.TrimSpace(ln[:2]), Path: path}
		if n, ok := counts[path]; ok {
			c.Added, c.Deleted = n[0], n[1]
		}
		c.Binary = binary[path]
		if c.Untracked() {
			c.Added, c.Binary = countLines(filepath.Join(dir, path))
		}
		files = append(files, c)
	}
	return files, nil
}

func countLines(path string) (int, bool) {
	info, err := os.Stat(path)
	if err != nil || info.Size() > 4<<20 {
		return 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return 0, true
	}
	n := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n, false
}

const maxDiffLines = 5000

func loadDiff(dir string, c change) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var out string
	var err error
	if c.Untracked() {
		out, err = gitOutput(ctx, dir, "diff", "--no-index", "--", os.DevNull, c.Path)
	} else {
		out, err = gitOutput(ctx, dir, "diff", "HEAD", "--", c.Path)
		if err != nil {
			out, err = gitOutput(ctx, dir, "diff", "--cached", "--", c.Path)
		}
	}
	if err != nil {
		return nil, err
	}
	lines := splitLines(strings.ReplaceAll(out, "\t", "    "))
	if len(lines) > maxDiffLines {
		lines = append(lines[:maxDiffLines], "… diff truncated")
	}
	return lines, nil
}

// gitOutput returns stdout even when git exits 1 with output, which is how
// `git diff --no-index` reports that the files differ.
func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || len(out) == 0 {
			return "", err
		}
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func tildePath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + p[len(home):]
	}
	return p
}
