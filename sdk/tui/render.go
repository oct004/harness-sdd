package tui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// RenderToolCall formats a tool invocation start like Claude Code:
//
//	[tool] name {"arg": "value"} ...
func RenderToolCall(name string, args json.RawMessage) string {
	argsSummary := summarizeArgs(args, 60)
	return fmt.Sprintf("%s %s %s",
		style("⏺", ColorBlue),
		ToolName(name),
		ToolArg(argsSummary),
	)
}

// RenderToolResult formats a completed tool call:
//
//	[tool] name ✓ (234ms)
func RenderToolResult(name string, status string, dur time.Duration) string {
	icon := "✓"
	color := ColorGreen
	if status == "error" {
		icon = "✗"
		color = ColorRed
	}
	return fmt.Sprintf("%s %s %s %s",
		style(icon, color),
		ToolName(name),
		style(status, ColorGray),
		Duration(dur),
	)
}

// RenderThinking shows the "thinking..." indicator used while waiting
// for the LLM. Callers should call this before streaming begins.
func RenderThinking() string {
	return style("  thinking...", ColorDim)
}

// RenderStreamChunk returns a single chunk of streamed text. Callers
// concatenate these directly to stdout for a typewriter effect.
func RenderStreamChunk(delta string) string {
	if isColorDisabled() {
		return delta
	}
	return delta
}

// RenderPermission formats a permission prompt like Claude Code:
//
//	▸ Tool "write" wants to write to ./foo.txt
//	  Allow? (y/n/diff)
func RenderPermission(toolName string, args json.RawMessage, path string) string {
	var b strings.Builder
	b.WriteString(style("▸ ", ColorYellow))
	b.WriteString(fmt.Sprintf("Tool %s wants to run", ToolName(toolName)))
	b.WriteByte('\n')
	if path != "" {
		b.WriteString(fmt.Sprintf("  path: %s\n", Highlight(path)))
	}
	summary := summarizeArgs(args, 80)
	if summary != "{}" {
		b.WriteString(fmt.Sprintf("  args: %s\n", ToolArg(summary)))
	}
	b.WriteString(fmt.Sprintf("  %s", PermQuestion("Allow? (y = yes / n = no / d = diff)")))
	return b.String()
}

// RenderAgentStart formats the start of an agent run.
func RenderAgentStart(goal string, model string) string {
	var b strings.Builder
	b.WriteString(style("◆ ", ColorCyan))
	b.WriteString(Bold(goal))
	b.WriteByte('\n')
	if model != "" {
		b.WriteString(style(fmt.Sprintf("  model: %s", model), ColorGray))
	}
	return b.String()
}

// RenderAgentFinished formats the end of an agent run.
func RenderAgentFinished(reason string, dur time.Duration) string {
	icon := "✓"
	if reason != "goal_met" {
		icon = "✗"
	}
	return fmt.Sprintf("%s %s %s",
		style(icon, ColorCyan),
		style(reason, ColorDim),
		Duration(dur),
	)
}

// RenderChatPrompt formats the REPL prompt.
func RenderChatPrompt(prompt string) string {
	return style(prompt, ColorCyan, ColorBold)
}

// RenderChatEcho formats the user's input line in chat mode.
func RenderChatEcho(line string) string {
	return style(line, ColorCyan)
}

// RenderPlanStep formats a workflow plan step with its status.
func RenderPlanStep(step int, total int, name string, status string) string {
	icon := "○"
	color := ColorGray
	switch status {
	case "running":
		icon = "●"
		color = ColorCyan
	case "done":
		icon = "✓"
		color = ColorGreen
	case "error":
		icon = "✗"
		color = ColorRed
	}
	return fmt.Sprintf("  %s %s %s",
		style(fmt.Sprintf("[%d/%d]", step, total), ColorGray),
		style(icon, color),
		Bold(name),
	)
}

// RenderPlanSummary formats the plan workflow completion summary.
func RenderPlanSummary(feature string, files int, dur time.Duration) string {
	return fmt.Sprintf("%s plan: %s → %d files %s",
		style("✓", ColorGreen),
		Highlight(feature),
		files,
		Duration(dur),
	)
}

// ---- helpers ----

// summarizeArgs produces a compact JSON summary suitable for display.
// Long strings and nested objects are truncated to keep tool call
// lines readable.
func summarizeArgs(raw json.RawMessage, maxLen int) string {
	if len(raw) == 0 {
		return "{}"
	}
	// Try as a flat map first for readable rendering.
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		s := string(raw)
		if len(s) > maxLen {
			return s[:maxLen-3] + "..."
		}
		return s
	}
	parts := make([]string, 0, len(m))
	for k, v := range m {
		s := summarizeValue(v.((any)), 20)
		parts = append(parts, fmt.Sprintf("%s=%s", k, s))
	}
	out := strings.Join(parts, " ")
	if len(out) > maxLen {
		out = out[:maxLen-3] + "..."
	}
	return out
}

// summarizeValue returns a compact string for a JSON value.
func summarizeValue(v any, maxLen int) string {
	switch val := v.(type) {
	case string:
		if len(val) > maxLen {
			return fmt.Sprintf("%q", val[:maxLen-3]+"...")
		}
		return fmt.Sprintf("%q", val)
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%.1f", val)
	case bool:
		return fmt.Sprintf("%v", val)
	default:
		return "…"
	}
}
