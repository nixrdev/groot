package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"groot/internal/agent"
	"groot/internal/llm"
	"groot/internal/openai"
	"groot/internal/workspace"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "groot:", err)
		os.Exit(1)
	}
}

func run() error {
	root := flag.String("root", ".", "workspace directory")
	model := flag.String("model", os.Getenv("GROOT_MODEL"), "model ID (or GROOT_MODEL)")
	baseURL := flag.String("base-url", "https://api.openai.com/v1", "Responses API base URL")
	maxSteps := flag.Int("max-steps", 12, "maximum model turns")
	yes := flag.Bool("yes", false, "approve file writes and shell commands without prompting")
	flag.Parse()
	task := strings.TrimSpace(strings.Join(flag.Args(), " "))
	if task == "" {
		return fmt.Errorf("provide a task: groot [flags] 'inspect this project'")
	}
	if *model == "" {
		return fmt.Errorf("set --model or GROOT_MODEL")
	}
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		return fmt.Errorf("set OPENAI_API_KEY")
	}
	w, err := workspace.New(*root)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(os.Stdin)
	runner := agent.Runner{
		Model: openai.Client{APIKey: key, Model: *model, BaseURL: *baseURL},
		Tools: w.Tools(), MaxSteps: *maxSteps,
		Approve: func(call llm.ToolCall) bool {
			if *yes {
				return true
			}
			formatted := string(call.Arguments)
			var pretty bytes.Buffer
			if json.Indent(&pretty, call.Arguments, "", "  ") == nil {
				formatted = pretty.String()
			}
			fmt.Fprintf(os.Stderr, "\nApprove %s in %s?\n%s\n[y/N]: ", call.Name, w.Root, formatted)
			answer, _ := reader.ReadString('\n')
			return strings.EqualFold(strings.TrimSpace(answer), "y") || strings.EqualFold(strings.TrimSpace(answer), "yes")
		},
		Event: func(event string) {
			if len(event) > 1500 {
				event = event[:1500] + "..."
			}
			fmt.Fprintln(os.Stderr, event)
		},
	}
	fmt.Fprintf(os.Stderr, "Workspace: %s\n", filepath.Clean(w.Root))
	answer, err := runner.Run(context.Background(), task)
	if err != nil {
		return err
	}
	fmt.Println(answer)
	return nil
}
