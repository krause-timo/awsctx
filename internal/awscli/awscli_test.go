package awscli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// installFakeAWS puts an "aws" shell script with the given body first (and only) on PATH.
func installFakeAWS(t *testing.T, body string) {
	t.Helper()

	dir := t.TempDir()
	script := "#!/bin/sh\n" + body + "\n"

	if err := os.WriteFile(filepath.Join(dir, "aws"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir)
}

// captureOutput replaces os.Stdout and os.Stderr while fn runs and returns what was written to each.
func captureOutput(t *testing.T, fn func()) (stdout, stderr string) {
	t.Helper()

	realStdout, realStderr := os.Stdout, os.Stderr
	t.Cleanup(func() { os.Stdout, os.Stderr = realStdout, realStderr })

	outReader, outWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	errReader, errWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	os.Stdout, os.Stderr = outWriter, errWriter

	fn()

	os.Stdout, os.Stderr = realStdout, realStderr
	if err := outWriter.Close(); err != nil {
		t.Fatal(err)
	}

	if err := errWriter.Close(); err != nil {
		t.Fatal(err)
	}

	outBytes, _ := io.ReadAll(outReader)
	errBytes, _ := io.ReadAll(errReader)

	return string(outBytes), string(errBytes)
}

func TestRequire(t *testing.T) {
	t.Run("aws present", func(t *testing.T) {
		installFakeAWS(t, "exit 0")

		if err := Require(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("aws absent", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		if err := Require(); err == nil {
			t.Fatal("expected error when aws is not on PATH")
		}
	})
}

func TestHasValidSession(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "exit 0 is valid", body: "exit 0", want: true},
		{name: "exit 1 is invalid", body: "exit 1", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			installFakeAWS(t, test.body)

			if got := HasValidSession("dev"); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestHasValidSessionPassesProfile(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "args")
	installFakeAWS(t, `printf '%s ' "$@" > `+argsFile)

	HasValidSession("dev")

	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := strings.TrimSpace(string(args)), "sts get-caller-identity --profile dev"; got != want {
		t.Errorf("args = %q, want %q", got, want)
	}
}

func TestSSOLoginPassesProfile(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "args")
	installFakeAWS(t, `printf '%s ' "$@" > `+argsFile)

	captureOutput(t, func() {
		if err := SSOLogin("dev"); err != nil {
			t.Error(err)
		}
	})

	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := strings.TrimSpace(string(args)), "sso login --profile dev"; got != want {
		t.Errorf("args = %q, want %q", got, want)
	}
}

// Regression: stdout is captured by the shell wrapper and exported as AWS_PROFILE,
// so login output must never reach it.
func TestSSOLoginKeepsStdoutClean(t *testing.T) {
	installFakeAWS(t, `printf 'Attempting to open your default browser\n'`)

	stdout, stderr := captureOutput(t, func() {
		if err := SSOLogin("dev"); err != nil {
			t.Error(err)
		}
	})

	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}

	if !strings.Contains(stderr, "Attempting to open your default browser") {
		t.Errorf("stderr = %q, want login output", stderr)
	}
}

func TestSSOLoginFailure(t *testing.T) {
	installFakeAWS(t, "exit 1")

	captureOutput(t, func() {
		if err := SSOLogin("dev"); err == nil {
			t.Error("expected error on non-zero exit")
		}
	})
}
