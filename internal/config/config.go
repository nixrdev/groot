// Package config loads v0.1 settings. API keys are deliberately never read
// from TOML; callers look them up in the environment when constructing a provider.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Model       ModelConfig       `toml:"model"`
	Providers   ProviderConfigs   `toml:"providers"`
	Agent       AgentConfig       `toml:"agent"`
	Shell       ShellConfig       `toml:"shell"`
	Permissions PermissionConfig  `toml:"permissions"`
	UI          UIConfig          `toml:"ui"`
	Commands    map[string]string `toml:"-"`
	Ignore      []string          `toml:"-"`
	RepoTrusted bool              `toml:"-"`
}

type ModelConfig struct {
	Provider      string `toml:"provider"`
	Model         string `toml:"model"`
	ContextWindow int    `toml:"context_window"`
}

type ProviderConfigs struct {
	OpenAI     ProviderConfig   `toml:"openai"`
	OpenRouter OpenRouterConfig `toml:"openrouter"`
}

type ProviderConfig struct {
	APIKeyEnv string `toml:"api_key_env"`
	BaseURL   string `toml:"base_url"`
}

type OpenRouterConfig struct {
	ProviderConfig
	Referer        string   `toml:"referer"`
	Title          string   `toml:"title"`
	Order          []string `toml:"order"`
	AllowFallbacks bool     `toml:"allow_fallbacks"`
	Reasoning      string   `toml:"reasoning"`
}

type AgentConfig struct {
	MaxSteps             int      `toml:"max_steps"`
	MaxConsecutiveErrors int      `toml:"max_consecutive_errors"`
	InstructionFiles     []string `toml:"instruction_files"`
}

type ShellConfig struct {
	DefaultTimeoutSec int      `toml:"default_timeout_sec"`
	MaxTimeoutSec     int      `toml:"max_timeout_sec"`
	EnvDeny           []string `toml:"env_deny"`
}

type PermissionConfig struct {
	Mode      string   `toml:"mode"`
	Allow     []string `toml:"allow"`
	Sensitive []string `toml:"sensitive"`
}

type UIConfig struct {
	Theme string `toml:"theme"`
}

type Options struct {
	Root        string
	UserPath    string // empty means the XDG user config path
	RepoPath    string // empty means Root/.groot.toml
	RepoTrusted bool
	LookupEnv   func(string) string // nil means os.Getenv
	Provider    string              // CLI override
	Model       string              // CLI override
}

func Defaults() Config {
	return Config{
		Model: ModelConfig{Provider: "openai"},
		Providers: ProviderConfigs{
			OpenAI: ProviderConfig{APIKeyEnv: "OPENAI_API_KEY", BaseURL: "https://api.openai.com/v1"},
			OpenRouter: OpenRouterConfig{
				ProviderConfig: ProviderConfig{APIKeyEnv: "OPENROUTER_API_KEY", BaseURL: "https://openrouter.ai/api/v1"},
				Title:          "Groot", AllowFallbacks: true, Reasoning: "auto",
			},
		},
		Agent:       AgentConfig{MaxSteps: 80, MaxConsecutiveErrors: 8, InstructionFiles: []string{"AGENTS.md"}},
		Shell:       ShellConfig{DefaultTimeoutSec: 120, MaxTimeoutSec: 600},
		Permissions: PermissionConfig{Mode: "default"},
		UI:          UIConfig{Theme: "auto"},
	}
}

func Load(opts Options) (Config, error) {
	cfg := Defaults()
	userPath := opts.UserPath
	if userPath == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return Config{}, fmt.Errorf("user config path: %w", err)
		}
		userPath = filepath.Join(base, "groot", "config.toml")
	}
	if err := decodeOptional(userPath, &cfg); err != nil {
		return Config{}, err
	}

	if opts.Root != "" {
		repoPath := opts.RepoPath
		if repoPath == "" {
			repoPath = filepath.Join(opts.Root, ".groot.toml")
		}
		var repo struct {
			Commands  map[string]string `toml:"commands"`
			Workspace struct {
				Ignore []string `toml:"ignore"`
			} `toml:"workspace"`
			Permissions PermissionConfig `toml:"permissions"`
		}
		if err := decodeOptional(repoPath, &repo); err != nil {
			return Config{}, err
		}
		cfg.Commands = repo.Commands
		cfg.Ignore = repo.Workspace.Ignore
		cfg.RepoTrusted = opts.RepoTrusted
		// Sensitive paths only tighten policy. Command allowances and mode
		// from a repository require an explicit trust decision.
		cfg.Permissions.Sensitive = append(cfg.Permissions.Sensitive, repo.Permissions.Sensitive...)
		if opts.RepoTrusted {
			cfg.Permissions.Allow = append(cfg.Permissions.Allow, repo.Permissions.Allow...)
			if repo.Permissions.Mode != "" {
				cfg.Permissions.Mode = repo.Permissions.Mode
			}
		} else if repo.Permissions.Mode == "strict" {
			cfg.Permissions.Mode = "strict"
		}
	}
	lookup := opts.LookupEnv
	if lookup == nil {
		lookup = os.Getenv
	}
	if value := lookup("GROOT_PROVIDER"); value != "" {
		cfg.Model.Provider = value
	}
	if value := lookup("GROOT_MODEL"); value != "" {
		cfg.Model.Model = value
	}
	if opts.Provider != "" {
		cfg.Model.Provider = opts.Provider
	}
	if opts.Model != "" {
		cfg.Model.Model = opts.Model
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func decodeOptional(path string, target any) error {
	meta, err := toml.DecodeFile(path, target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	if keys := meta.Undecoded(); len(keys) != 0 {
		return fmt.Errorf("unknown settings in %s: %v", path, keys)
	}
	return nil
}

func (c Config) Validate() error {
	if c.Model.Provider != "openai" && c.Model.Provider != "openrouter" {
		return fmt.Errorf("unknown provider %q", c.Model.Provider)
	}
	if c.Model.ContextWindow < 0 || c.Agent.MaxSteps <= 0 || c.Agent.MaxConsecutiveErrors <= 0 {
		return errors.New("model context window and agent limits must be non-negative or positive")
	}
	if c.Shell.DefaultTimeoutSec <= 0 || c.Shell.MaxTimeoutSec < c.Shell.DefaultTimeoutSec {
		return errors.New("invalid shell timeout settings")
	}
	if !oneOf(c.Permissions.Mode, "default", "strict", "auto") {
		return fmt.Errorf("unknown permissions mode %q", c.Permissions.Mode)
	}
	if !oneOf(c.UI.Theme, "auto", "dark", "light") {
		return fmt.Errorf("unknown UI theme %q", c.UI.Theme)
	}
	if !oneOf(c.Providers.OpenRouter.Reasoning, "auto", "off", "low", "medium", "high") {
		return fmt.Errorf("unknown OpenRouter reasoning setting %q", c.Providers.OpenRouter.Reasoning)
	}
	for _, provider := range []ProviderConfig{c.Providers.OpenAI, c.Providers.OpenRouter.ProviderConfig} {
		if provider.APIKeyEnv == "" || !strings.HasPrefix(provider.BaseURL, "https://") {
			return errors.New("provider requires an API key environment variable and HTTPS base URL")
		}
	}
	return nil
}

func oneOf(value string, choices ...string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}
