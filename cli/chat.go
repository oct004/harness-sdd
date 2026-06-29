// Package cli — chat.go implements the `flow chat` subcommand. It
// runs an interactive REPL: each line read from stdin is forwarded
// to the runtime as a separate goal, with Claude Code-style terminal
// rendering (styled prompt, colored events, streaming typewriter).
package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/oct004/flow/sdk/events"
	"github.com/oct004/flow/sdk/hooks"
	"github.com/oct004/flow/sdk/permissions"
	"github.com/oct004/flow/sdk/runtime"
	"github.com/oct004/flow/sdk/tui"
	"github.com/oct004/flow/sdk/tools/registry"
)

// chatFlags holds the flag values parsed by cobra.
type chatFlags struct {
	prompt        string
	systemPrompt  string
	model         string
	maxIterations int
}

// NewChatCmd constructs the `flow chat` subcommand.
func NewChatCmd() *cobra.Command {
	f := chatFlags{}
	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Interactive REPL with the flow agent",
		Long: "Reads lines from stdin, sends each as a separate " +
			"goal to the agent, prints streamed text to stdout and " +
			"tool events to stderr. Ctrl+D (EOF) exits cleanly.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runChat(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), f)
		},
	}
	cmd.Flags().StringVarP(&f.prompt, "prompt", "p", "> ", "REPL prompt")
	cmd.Flags().StringVar(&f.systemPrompt, "system", "", "optional system prompt")
	cmd.Flags().StringVar(&f.model, "model", "", "model identifier (provider default when empty)")
	cmd.Flags().IntVar(&f.maxIterations, "max-iterations", runtime.DefaultMaxIterations, "maximum iterations per goal")
	return cmd
}

// runChat contains the body of NewChatCmd's RunE.
func runChat(ctx context.Context, stdout, stderr io.Writer, f chatFlags) error {
	logger := LoggerFromContext(ctx)
	if logger == nil {
		logger = slog.Default()
	}

	reg, _ := registry.NewToolRegistry(), error(nil)
	bus := events.NewBus()
	defer bus.Close()

	agent := runtime.NewAgent(logger)
	reader := bufio.NewScanner(os.Stdin)

	// Welcome banner (Claude Code style).
	fmt.Fprintln(stderr, tui.SystemMessage("flow chat — type a goal or Ctrl+D to exit"))
	fmt.Fprintln(stderr, tui.Dim("──────────────────────────────────────────────"))

	for {
		fmt.Fprint(stdout, tui.RenderChatPrompt(f.prompt))
		if !reader.Scan() {
			if err := reader.Err(); err != nil && err != io.EOF {
				fmt.Fprintf(stderr, "chat: read stdin: %v\n", err)
			}
			fmt.Fprintln(stderr)
			return nil
		}
		line := reader.Text()
		if line == "" {
			continue
		}
		// Echo user input in cyan.
		fmt.Fprintln(stderr, tui.RenderChatEcho(line))

		if err := runChatTurn(ctx, agent, bus, reg, line, f, stdout, stderr); err != nil {
			if isCancelled(err) {
				return nil
			}
			fmt.Fprintf(stderr, "\n%s\n", tui.ErrorMessage(fmt.Sprintf("chat: %v", err)))
		}
	}
}

// runChatTurn runs the agent once for a single REPL line.
func runChatTurn(
	ctx context.Context,
	agent *runtime.Agent,
	bus *events.Bus,
	reg *registry.ToolRegistry,
	goal string,
	f chatFlags,
	stdout, stderr io.Writer,
) error {
	req := runtime.RunRequest{
		Goal:          goal,
		Provider:      nil,
		Tools:         reg,
		Permissions:   permissions.NewRules(),
		Hooks:         hooks.NewRegistry(),
		Bus:           bus,
		MaxIterations: f.maxIterations,
		SystemPrompt:  f.systemPrompt,
		Model:         f.model,
	}

	started := time.Now()
	outCh, textCh, errCh := agent.Run(ctx, req)

	go drainRunEvents(stderr, outCh)
	for d := range textCh {
		fmt.Fprint(stdout, tui.RenderStreamChunk(d))
	}
	if err := <-errCh; err != nil {
		if isCancelled(err) {
			return err
		}
		reason, _ := classifyExit(err)
		fmt.Fprintf(stderr, "\n%s %s\n", tui.Dim(reason), tui.Duration(time.Since(started)))
	} else {
		fmt.Fprintf(stderr, "\n%s %s\n", tui.SuccessMessage("goal_met"), tui.Duration(time.Since(started)))
	}
	return nil
}
