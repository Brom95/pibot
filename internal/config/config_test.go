package config

import (
	"path/filepath"
	"testing"
)

func TestDefaultConfigTelegramProjectRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TELEGRAM_PROJECT_ROOT", "")
	c := defaultConfig()
	if c.TelegramProjectRoot != home {
		t.Fatalf("TelegramProjectRoot = %q, want %q", c.TelegramProjectRoot, home)
	}
}

func TestDefaultConfigTelegramProjectRootFromEnv(t *testing.T) {
	t.Setenv("TELEGRAM_PROJECT_ROOT", "/custom/project/root")
	c := defaultConfig()
	if c.TelegramProjectRoot != "/custom/project/root" {
		t.Fatalf("TelegramProjectRoot = %q, want %q", c.TelegramProjectRoot, "/custom/project/root")
	}
}

func TestLoadPersistsTelegramProjectRoot(t *testing.T) {
	t.Setenv("PI_CONFIG_FILE", filepath.Join(t.TempDir(), "pibot.json"))
	c := &Config{TelegramProjectRoot: "/media/brom/storage/Projects"}
	if err := Save(c); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if loaded := Load(); loaded.TelegramProjectRoot != "/media/brom/storage/Projects" {
		t.Fatalf("loaded TelegramProjectRoot = %q, want /media/brom/storage/Projects", loaded.TelegramProjectRoot)
	}
}
