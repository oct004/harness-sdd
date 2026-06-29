// Package cli implements the flow command-line interface. root.go
// contains the top-level `flow` cobra command, the `--version` short
// circuit, and the PersistentPreRun that wires config + logger. This
// file implements R2 (version) and R5 (logger wiring) in
// specs/cli_skeleton/requirements.md.
package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/oct004/flow/sdk/config"
	"github.com/oct004/flow/sdk/logging"
)

// Build-time variables injected via -ldflags '-X'. Defaults match the
// "no -ldflags" developer build; the Makefile target `build` overrides
// them with real values.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// RootOptions captures the dependencies NewRootCmd needs. Tests use
// it to inject a custom config path or logger without touching
// process state.
type RootOptions struct {
	// CWD is the working directory used by config.Load. Empty falls
	// back to os.Getwd.
	CWD string

	// LogWriter is where the logger writes. Empty defaults to
	// os.Stderr.
	LogWriter io.Writer

	// LogLevel is the minimum log level. Zero defaults to Info.
	LogLevel slog.Level
}

// NewRootCmd constructs the top-level `flow` cobra command. It is
// exported so future subcommands can register themselves with the
// returned tree, and so tests can drive the CLI without touching
// os.Args.
func NewRootCmd(opts RootOptions) *cobra.Command {
	logWriter := opts.LogWriter
	if logWriter == nil {
		logWriter = os.Stderr
	}
	logLevel := opts.LogLevel
	if logLevel == 0 {
		logLevel = slog.LevelInfo
	}

	rootCmd := &cobra.Command{
		Use:   "flow",
		Short: "flow is an AI Agent Runtime for the terminal",
		Long: "flow is a Go SDK + CLI for running autonomous coding " +
			"agents from the terminal. It is opinionated about " +
			"workflows (SDD, TDD, Clean Architecture, Design Patterns) " +
			"and ships with multi-provider LLM support.",
		// Silence cobra's auto --version output; we render our own
		// three-line format in RunE.
		Version:             "",
		SilenceUsage:        true,
		SilenceErrors:       true,
		PersistentPreRunE:   func(cmd *cobra.Command, _ []string) error {
			return initRuntime(cmd, opts.CWD, logWriter, logLevel)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if v, _ := cmd.Flags().GetBool("version"); v {
				printVersion(cmd.OutOrStdout())
				return nil
			}
			return cmd.Help()
		},
	}

	rootCmd.Flags().BoolP("version", "V", false, "print version, commit and build_date, then exit")
	rootCmd.SetVersionTemplate("")

	rootCmd.AddCommand(NewDoctorCmd())
	rootCmd.AddCommand(NewRunCmd())
	rootCmd.AddCommand(NewExecCmd())
	rootCmd.AddCommand(NewChatCmd())
	rootCmd.AddCommand(NewMemoryCmd())
	rootCmd.AddCommand(NewPlanCmd(nil))   // nil → build from context
	rootCmd.AddCommand(NewUpdateCmd())

	return rootCmd
}

// initRuntime loads config and attaches a logger to the command's
// context so subcommands can pull it via cmd.Context(). Any failure
// here is fatal: better to refuse to start than to run with a
// half-initialised environment.
func initRuntime(cmd *cobra.Command, cwd string, w io.Writer, level slog.Level) error {
	cfg, err := config.Load(cmd.Context(), config.LoadOptions{
		CWD:         cwd,
		ProjectFile: filepath.Join(cwdOr(cwd), config.DefaultFileName),
		Env:         os.Getenv,
	})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "flow: cannot load config: %v\n", err)
		return err
	}

	logger := logging.New(level, w).With(
		slog.String("component", "cli"),
		slog.String("cwd", cwdOr(cwd)),
	)
		cmd.SetContext(withConfig(withLogger(cmd.Context(), logger), cfg))

		// Background update check (like Claude Code).
		InitUpdateChecker(cmd.ErrOrStderr())
	return nil
}

// printVersion writes the three-line version block to w in the format
// required by R2.
func printVersion(w io.Writer) {
	fmt.Fprintf(w, "version: %s\n", Version)
	fmt.Fprintf(w, "commit: %s\n", Commit)
	fmt.Fprintf(w, "build_date: %s\n", BuildDate)
}

// Execute is the package-level entry point used by cmd/flow/main.go.
// It wires os.Args into a fresh root command and returns cobra's
// exit code semantics.
func Execute() error {
	rootCmd := NewRootCmd(RootOptions{})
	// Set os.Args manually so cobra stops trying to mutate them.
	rootCmd.SetArgs(os.Args[1:])
	return rootCmd.Execute()
}

func cwdOr(cwd string) string {
	if cwd != "" {
		return cwd
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}