package pi

// The agent program is named, not located, so two facts about starting it are only knowable from the
// environment the process was given: which executable a bare `pi` resolves to, and whether the node a
// `.js` bundle needs is there at all. Both cases are built by the test itself - it writes a directory,
// puts an executable in it, and names that directory as the search path. No production clock, no
// installed node, no install of pi: what is under test is the resolution, not the programs.

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureLog points the standard logger at a buffer for the duration of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	sink := &bytes.Buffer{}
	old := log.Writer()
	log.SetOutput(sink)
	t.Cleanup(func() { log.SetOutput(old) })
	return sink
}

// writeFakeExecutable lands an executable file in dir under the given name and returns its path.
func writeFakeExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

// TestResolvedPiExecutableIsNamed covers the two answers the journal owes about the agent CLI: the
// executable it resolved, when the search path carries one, and the search path it looked through, when
// the search path carries none. The second case is the usual one behind «agent will not start» on this
// machine, because a systemd user unit inherits a PATH nobody typed.
func TestResolvedPiExecutableIsNamed(t *testing.T) {
	dir := t.TempDir()
	want := writeFakeExecutable(t, dir, "pi")

	t.Setenv("PATH", dir)
	sink := captureLog(t)
	got := LogResolvedCLI("")
	line := sink.String()
	if got != want {
		t.Fatalf("LogResolvedCLI(\"\") = %q, want the executable the test directory carries (%q)", got, want)
	}
	if !strings.Contains(line, want) {
		t.Fatalf("the journal did not name the resolved executable.\nhave: %s\nwant a line containing %q", line, want)
	}
	if strings.Contains(line, "PATH=") {
		t.Fatalf("a successful resolution should not quote the search path; it did:\n%s", line)
	}

	// The configured value travels into the line: a reader comparing two processes has to see which
	// name was asked about, not only what it came to.
	if !strings.Contains(line, DefaultCLIName) {
		t.Fatalf("the journal did not name the configured CLI %q:\n%s", DefaultCLIName, line)
	}

	missing := filepath.Join(t.TempDir(), "nothing-here")
	t.Setenv("PATH", missing)
	sink = captureLog(t)
	if got := LogResolvedCLI("pi"); got != "" {
		t.Fatalf("LogResolvedCLI with nothing on the path = %q, want the empty answer", got)
	}
	line = sink.String()
	if !strings.Contains(line, missing) || !strings.Contains(line, "PATH=") {
		t.Fatalf("a failed resolution must quote the search path it looked through.\nhave: %s\nwant it to name %q", line, missing)
	}
}

// TestJSBundleIsRunByTheNodeFromTheEnvironment holds the two halves of the bundle path: the node the
// environment names runs it, and a search path carrying no node is refused by name - not answered by an
// address of one machine compiled into another machine's product.
func TestJSBundleIsRunByTheNodeFromTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	node := writeFakeExecutable(t, dir, "node")
	bundle := filepath.Join(t.TempDir(), "cli.js")
	if err := os.WriteFile(bundle, []byte("// bundle\n"), 0o644); err != nil {
		t.Fatalf("write bundle: %v", err)
	}

	t.Setenv("PATH", dir)
	cmd, err := piCommand(context.Background(), bundle, nil, t.TempDir())
	if err != nil {
		t.Fatalf("a .js bundle with node on the path failed: %v", err)
	}
	if cmd.Args[0] != node {
		t.Fatalf("argv[0] = %q, want the node the environment named (%q)", cmd.Args[0], node)
	}
	if cmd.Args[1] != bundle || cmd.Args[2] != "--mode" || cmd.Args[3] != "rpc" {
		t.Fatalf("argv = %v, want [node <bundle> --mode rpc]", cmd.Args)
	}

	t.Setenv("PATH", filepath.Join(t.TempDir(), "no-node-here"))
	if _, err := piCommand(context.Background(), bundle, nil, t.TempDir()); err == nil {
		t.Fatal("a .js bundle with no node on the search path was accepted; it has to name the program it needs")
	} else if !strings.Contains(err.Error(), "node") {
		t.Fatalf("the refusal did not name node: %v", err)
	} else if !strings.Contains(err.Error(), "PATH=") {
		t.Fatalf("the refusal did not quote the search path it searched: %v", err)
	}
}
