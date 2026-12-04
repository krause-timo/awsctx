// Command awsctx is an interactive TUI for switching the active AWS SSO profile.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/krause-timo/awsctx/internal/config"
	"github.com/krause-timo/awsctx/internal/sso"
	"github.com/krause-timo/awsctx/internal/tui"
)

// main runs the program and reports any error to stderr with a non-zero exit code.
func main() {
	debug := flag.Bool("debug", false, "write a debug log to awsctx.log in the current directory")
	flag.Parse()

	if err := run(*debug); err != nil {
		fmt.Fprintln(os.Stderr, "awsctx:", err)
		os.Exit(1)
	}
}

// newLogger returns a structured logger and a matching cleanup function. With
// debug enabled it writes to awsctx.log in the current directory; otherwise it
// discards all output and the cleanup is a no-op.
func newLogger(debug bool) (*slog.Logger, func() error, error) {
	if !debug {
		return slog.New(slog.NewTextHandler(io.Discard, nil)), func() error { return nil }, nil
	}

	logFile, err := os.Create("awsctx.log")
	if err != nil {
		return nil, nil, fmt.Errorf("creating log file: %w", err)
	}

	return slog.New(slog.NewTextHandler(logFile, nil)), logFile.Close, nil
}

// run loads the AWS profiles, lets the user pick one via the TUI, and logs in to it.
func run(debug bool) error {
	logger, closeLog, err := newLogger(debug)
	if err != nil {
		return err
	}

	defer func() { _ = closeLog() }() // a failed log close must not mask the run result

	profiles, err := config.Profiles()
	if err != nil {
		logger.Error("loading aws profiles", "error", err)
		return err
	}

	if len(profiles) == 0 {
		return errors.New("no profiles found in your aws config")
	}

	chosen, err := tui.Select(profiles)
	if err != nil {
		return fmt.Errorf("launching tui: %w", err)
	}

	if chosen == nil {
		return nil // user cancelled (ctrl+c) → exit quietly, no login, no print
	}

	if sso.HasValidSession(chosen.Name) {
		logger.Info("session still valid, skipping login", "profile", chosen.Name)
	} else if err := sso.Login(chosen.Name); err != nil {
		return fmt.Errorf("log in: %w", err)
	}

	// Print the chosen profile to stdout (the TUI renders to stderr) so a shell
	// wrapper can capture it and export AWS_PROFILE in the parent shell.
	fmt.Println(chosen.Name)

	return nil
}
