package config

// The product is built on one machine and run on another, and every location it builds with no
// configuration file is a promise about the machine it expects. This test is the guard for that promise:
// with the environment's own home and search path supplied by the test, no default may name a directory
// that exists only where the author sits. It reads the defaults the product builds - not the deployment's
// runtime file, which is allowed to name anything the operator chose.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltInDefaultsCarryNoMachineIdentity(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// The env names the test controls: a deployment that sets any of these is answering the question,
	// and this test is about the answer the product gives when nothing does.
	t.Setenv("PI_CLI_PATH", "")
	t.Setenv("PI_WORKDIR", "")

	c := defaultConfig()

	if strings.ContainsAny(c.PiCLIPath, string(os.PathSeparator)) {
		t.Fatalf("the pi CLI default is %q: a default that names a location settles the question the "+
			"operating system is asked to answer at exec time", c.PiCLIPath)
	}
	if c.PiCLIPath == "" {
		t.Fatal("the pi CLI default is empty, so nothing would be run at all")
	}

	for name, got := range map[string]string{
		"working directory":     c.WorkingDir,
		"telegram project root": c.TelegramProjectRoot,
		"state file":            c.StateFile,
		"temp directory":        c.TempDir,
	} {
		if !filepath.IsAbs(got) {
			t.Fatalf("the default %s is %q: not absolute, so it would resolve against whatever directory "+
				"the daemon was started from", name, got)
		}
		rel, err := filepath.Rel(home, got)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			t.Fatalf("the default %s is %q, outside the home the environment names (%q)", name, got, home)
		}
	}

	// The author's own addresses, quoted from the source this package had until 2026-11-10: their
	// presence here is the defect, so the case fails on them by name rather than by a general rule.
	for _, forbidden := range []string{"/home/brom", "/media/brom", ".nvm/versions"} {
		for name, got := range map[string]string{
			"pi CLI": c.PiCLIPath, "working directory": c.WorkingDir, "state file": c.StateFile,
			"temp directory": c.TempDir, "telegram project root": c.TelegramProjectRoot,
		} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("the default %s is %q: it carries one machine's address (%q)", name, got, forbidden)
			}
		}
	}
}

// TestHomeDirFollowsTheEnvironment guards the root the defaults are built under: the environment's own
// HOME first, then the account the process runs as - never a directory the author happens to own.
func TestHomeDirFollowsTheEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got := homeDir(); got != home {
		t.Fatalf("homeDir() = %q, want the HOME the environment names (%q)", got, home)
	}

	t.Setenv("HOME", "")
	got := homeDir()
	if got == "" {
		t.Fatal("homeDir() is empty with no HOME: a default built on it would resolve against the working directory")
	}
	// With no HOME the only honest source left is the account the process runs as. The answer may be any
	// directory - on this machine it is the author's own, and that is the account's, not the source's -
	// so what is asserted here is the source, not the value.
	if want, err := os.UserHomeDir(); err == nil && want != "" && got != want {
		t.Fatalf("homeDir() with no HOME = %q, want the account database's answer (%q) or the root, and never a directory named in the source", got, want)
	}
}
