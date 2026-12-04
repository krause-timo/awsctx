package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFilePathUsesEnvVariable(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "custom-config")
	writeFile(t, configFile)
	t.Setenv("AWS_CONFIG_FILE", configFile)

	got, err := filePath()
	if err != nil {
		t.Fatal(err)
	}

	if got != configFile {
		t.Errorf("got %q, want %q", got, configFile)
	}
}

func TestFilePathFallsBackToHomeDirectory(t *testing.T) {
	home := t.TempDir()
	want := filepath.Join(home, ".aws", "config")
	writeFile(t, want)
	t.Setenv("AWS_CONFIG_FILE", "")
	t.Setenv("HOME", home)

	got, err := filePath()
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFilePathMissingFile(t *testing.T) {
	t.Run("env path", func(t *testing.T) {
		t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "missing"))

		if _, err := filePath(); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("default path", func(t *testing.T) {
		t.Setenv("AWS_CONFIG_FILE", "")
		t.Setenv("HOME", t.TempDir())

		if _, err := filePath(); err == nil {
			t.Fatal("expected error")
		}
	})
}
