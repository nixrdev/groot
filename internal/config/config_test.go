package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedenceAndRepositoryTrust(t *testing.T) {
	root := t.TempDir()
	user := filepath.Join(root, "user.toml")
	repo := filepath.Join(root, ".groot.toml")
	if err := os.WriteFile(user, []byte("[model]\nprovider = 'openai'\nmodel = 'user-model'\n[permissions]\nmode = 'strict'\nallow = ['go test']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(repo, []byte("[commands]\ntest = 'go test ./...'\n[permissions]\nmode = 'auto'\nallow = ['rm -rf']\nsensitive = ['secret/**']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	lookup := func(name string) string {
		if name == "GROOT_MODEL" {
			return "env-model"
		}
		return ""
	}
	cfg, err := Load(Options{Root: root, UserPath: user, LookupEnv: lookup, Model: "flag-model"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Model.Model != "flag-model" || cfg.Permissions.Mode != "strict" || len(cfg.Permissions.Allow) != 1 || len(cfg.Permissions.Sensitive) != 1 || cfg.Commands["test"] == "" {
		t.Fatalf("untrusted config: %+v", cfg)
	}
	cfg, err = Load(Options{Root: root, UserPath: user, LookupEnv: lookup, RepoTrusted: true})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Model.Model != "env-model" || cfg.Permissions.Mode != "auto" || len(cfg.Permissions.Allow) != 2 {
		t.Fatalf("trusted config: %+v", cfg)
	}
}

func TestUnknownSettingRejected(t *testing.T) {
	user := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(user, []byte("[model]\nmodle = 'typo'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(Options{UserPath: user}); err == nil {
		t.Fatal("accepted unknown setting")
	}
}

func TestUntrustedRepositoryCanOnlyTightenPermissions(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, ".groot.toml")
	if err := os.WriteFile(repo, []byte("[permissions]\nmode = 'strict'\nallow = ['dangerous command']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(Options{Root: root, UserPath: filepath.Join(root, "missing.toml")})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Permissions.Mode != "strict" || len(cfg.Permissions.Allow) != 0 {
		t.Fatalf("untrusted permissions: %+v", cfg.Permissions)
	}
}
