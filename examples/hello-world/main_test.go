package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binPath is the hello-world binary built for the tests
var binPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hello-world-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	binPath = filepath.Join(dir, "hello-world")
	build := exec.Command("go", "build", "-ldflags", "-X main.Version=0.0.0-test", "-o", binPath, ".")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.RemoveAll(dir)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// runResult holds the output and exit code of a binary run
type runResult struct {
	stdout string
	stderr string
	code   int
}

// output returns stdout and stderr combined
func (r runResult) output() string {
	return r.stdout + r.stderr
}

// run executes the binary with args and extra env vars
func run(t *testing.T, env []string, args ...string) runResult {
	t.Helper()

	cmd := exec.Command(binPath, args...)
	cmd.Env = append(cleanEnv(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	code := 0
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("running %v: %v", args, err)
		}
		code = exitErr.ExitCode()
	}

	return runResult{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

// cleanEnv returns the environment without settings that change the output
func cleanEnv() []string {
	env := []string{}
	for _, kv := range os.Environ() {
		name := strings.SplitN(kv, "=", 2)[0]
		switch {
		case name == "NO_COLOR", name == "FORCE_COLOR", name == "DEBUG", name == "PORT":
			continue
		case strings.HasPrefix(name, "HELLO_WORLD_"):
			continue
		}
		env = append(env, kv)
	}
	return env
}

func TestCLIExitsZero(t *testing.T) {
	cases := [][]string{
		{"--version"},
		{"version"},
		{"--help"},
		{"server", "--help"},
		{"help", "server"},
	}

	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			r := run(t, nil, args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0\n%s", r.code, r.output())
			}
			if r.stdout == "" {
				t.Fatalf("stdout is empty")
			}
		})
	}
}

func TestCLIVersion(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"version"}} {
		r := run(t, nil, args...)
		if !strings.Contains(r.stdout, "0.0.0-test") {
			t.Fatalf("%v stdout = %q, want it to contain the version", args, r.stdout)
		}
	}
}

func TestCLIHelpListsCommands(t *testing.T) {
	r := run(t, nil, "--help")
	for _, name := range []string{"server", "version"} {
		if !strings.Contains(r.stdout, name) {
			t.Errorf("--help does not list %q\n%s", name, r.stdout)
		}
	}
}

func TestCLIServerHelpListsFlags(t *testing.T) {
	r := run(t, nil, "server", "--help")
	for _, flag := range []string{"--no-color", "-q, --quiet", "-d, --debug", "--no-input", "--no-pager"} {
		if !strings.Contains(r.stdout, flag) {
			t.Errorf("server --help does not list %q\n%s", flag, r.stdout)
		}
	}
}

func TestCLIServerAcceptsFlags(t *testing.T) {
	r := run(t, []string{"PORT=notanumber"}, "server", "--quiet", "--debug", "--no-color", "--no-input", "--no-pager")
	if r.code != 1 {
		t.Fatalf("exit code = %d, want 1\n%s", r.code, r.output())
	}
	if !strings.Contains(r.stderr, "invalid syntax") {
		t.Fatalf("stderr = %q, want the PORT parse error", r.stderr)
	}
}

func TestCLIUsageErrors(t *testing.T) {
	cases := []struct {
		args []string
		code int
		want string
	}{
		{args: []string{"server", "--nonexistent-flag"}, code: 2, want: "unknown flag"},
		{args: []string{}, code: 2, want: "USAGE"},
		{args: []string{"nonexistent-command"}, code: 127, want: "Unknown command"},
	}

	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			r := run(t, nil, tc.args...)
			if r.code != tc.code {
				t.Fatalf("exit code = %d, want %d\n%s", r.code, tc.code, r.output())
			}
			if !strings.Contains(r.output(), tc.want) {
				t.Fatalf("output = %q, want it to contain %q", r.output(), tc.want)
			}
		})
	}
}

func TestCLIColor(t *testing.T) {
	cases := []struct {
		name   string
		env    []string
		args   []string
		global bool
		color  bool
	}{
		{name: "FORCE_COLOR", env: []string{"FORCE_COLOR=1"}, color: true},
		{name: "--no-color", env: []string{"FORCE_COLOR=1"}, args: []string{"--no-color"}, color: false},
		{name: "global --no-color", env: []string{"FORCE_COLOR=1"}, args: []string{"--no-color"}, global: true, color: false},
		{name: "NO_COLOR", env: []string{"FORCE_COLOR=1", "NO_COLOR=1"}, color: false},
		{name: "HELLO_WORLD_NO_COLOR", env: []string{"FORCE_COLOR=1", "HELLO_WORLD_NO_COLOR=1"}, color: false},
		{name: "not a terminal", color: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"server"}, tc.args...)
			if tc.global {
				args = append(tc.args, "server")
			}
			r := run(t, append([]string{"PORT=notanumber"}, tc.env...), args...)
			if r.code != 1 {
				t.Fatalf("exit code = %d, want 1\n%s", r.code, r.output())
			}
			if got := strings.Contains(r.output(), "\x1b["); got != tc.color {
				t.Fatalf("colored = %v, want %v\n%q", got, tc.color, r.output())
			}
		})
	}
}
