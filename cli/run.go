// Package cli — run.go implements the `flow run` subcommand. It
// builds a runtime.Agent from the loaded config, invokes Run with
// the user-supplied goal, and renders streaming text + tool events
// in a Claude Code-like terminal UI.
package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/oct004/flow/sdk/events"
	"github.com/oct004/flow/sdk/hooks"
	"github.com/oct004/flow/sdk/permissions"
	"github.com/oct004/flow/sdk/runtime"
	"github.com/oct004/flow/sdk/tui"
	"github.com/oct004/flow/sdk/tools/registry"
)

// runFlags holds the flag values parsed by cobra.
type runFlags struct {
	goal          string
	maxIterations int
	systemPrompt  string
	model         string
}

// NewRunCmd constructs the `flow run --goal "..."` subcommand.
func NewRunCmd() *cobra.Command {
	f := runFlags{}
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run a single goal through the agent and exit",
		Long: "Runs the agent loop once with the supplied goal and " +
			"exits when the LLM emits end_turn, max_iterations is " +
			"reached, or the user cancels.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runRun(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), f)
		},
	}
	cmd.Flags().StringVarP(&f.goal, "goal", "g", "", "goal text to send to the agent (required)")
	cmd.Flags().IntVar(&f.maxIterations, "max-iterations", runtime.DefaultMaxIterations, "maximum number of agent loop iterations")
	cmd.Flags().StringVar(&f.systemPrompt, "system", "", "optional system prompt")
	cmd.Flags().StringVar(&f.model, "model", "", "model identifier (provider default when empty)")
	_ = cmd.MarkFlagRequired("goal")
	return cmd
}

// runRun contains the body of NewRunCmd's RunE so tests can call it
// without going through cobra.
func runRun(ctx context.Context, stdout, stderr io.Writer, f runFlags) error {
	if f.goal == "" {
		return fmt.Errorf("run: --goal is required")
	}
	logger := LoggerFromContext(ctx)
	if logger == nil {
		logger = slog.Default()
	}

	reg, _ := registry.NewToolRegistry(), error(nil)
	bus := events.NewBus()
	defer bus.Close()

	req := runtime.RunRequest{
		Goal:          f.goal,
		Provider:      nil,
		Tools:         reg,
		Permissions:   permissions.NewRules(),
		Hooks:         hooks.NewRegistry(),
		Bus:           bus,
		MaxIterations: f.maxIterations,
		SystemPrompt:  f.systemPrompt,
		Model:         f.model,
	}

	// Claude Code-style start line: ◆ goal text
	fmt.Fprintln(stderr, tui.RenderAgentStart(f.goal, f.model))
	started := time.Now()

	agent := runtime.NewAgent(logger)
	outCh, textCh, errCh := agent.Run(ctx, req)

	// Drain tool events → styled stderr.
	go drainRunEvents(stderr, outCh)

	// Stream text chunks → stdout (typewriter effect).
	for d := range textCh {
		fmt.Fprint(stdout, tui.RenderStreamChunk(d))
	}

	err := <-errCh
	reason, exitCode := classifyExit(err)
	fmt.Fprintf(stderr, "\n%s\n", tui.RenderAgentFinished(reason, time.Since(started)))
	return exitCode
}

// drainRunEvents consumes events and writes styled tool lines to
// stderr. Returns when outCh closes.
func drainRunEvents(stderr io.Writer, ch <-chan events.Event) {
	for ev := range ch {
		switch e := ev.(type) {
		case events.ToolStarted:
			fmt.Fprintf(stderr, "%s\n", tui.RenderToolCall(e.Name, nil))
		case events.ToolFinished:
			fmt.Fprintf(stderr, "%s\n", tui.RenderToolResult(e.Name, e.Status, 0))
		case events.LLMStarted:
			fmt.Fprint(stderr, tui.RenderThinking())
		case events.LLMFinished:
			// Clear the thinking line.
			fmt.Fprint(stderr, "\r\033[K")
		}
	}
}

// classifyExit maps the runtime's terminal error to the reason
// string and the cobra-compatible exit code.
func classifyExit(err error) (string, error) {
	if err == nil {
		return "goal_met", nil
	}
	if isCancelled(err) {
		return "cancelled", exitWithCode(130, err)
	}
	if isMaxIterations(err) {
		return "max_iterations", exitWithCode(1, err)
	}
	return "error", exitWithCode(1, err)
}
