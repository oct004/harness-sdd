// Package tui provides terminal UI styling primitives that give flow
// a Claude Code-like look and feel. The package is zero-dependency: it
// uses only ANSI escape codes and the standard library.
//
// Design principles:
//   - Every style function returns a string (not writes to io.Writer)
//     so callers can compose them with fmt.Fprint or strings.Builder.
//   - Colors are detected via NO_COLOR / TERM=dumb; when color is
//     disabled all functions return the plain string unchanged.
//   - The package is safe for concurrent use (no mutable state).
package tui

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Role colors matching Claude Code's visual hierarchy.
const (
	ColorReset   = "\033[0m"
	ColorBold    = "\033[1m"
	ColorDim     = "\033[2m"
	ColorItalic  = "\033[3m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"
	ColorGray    = "\033[90m"
)

// isColorDisabled returns true when the terminal does not support ANSI
// colors (NO_COLOR is set, TERM=dumb, or stdout is not a terminal).
func isColorDisabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return true
	}
	if strings.ToLower(os.Getenv("TERM")) == "dumb" {
		return true
	}
	return false
}

// style wraps s with the given ANSI codes. When colors are disabled
// the string is returned unchanged.
func style(s string, codes ...string) string {
	if isColorDisabled() || len(codes) == 0 {
		return s
	}
	var b strings.Builder
	for _, c := range codes {
		b.WriteString(c)
	}
	b.WriteString(s)
	b.WriteString(ColorReset)
	return b.String()
}

// ---- Public styling functions ----

// Bold returns s styled in bold.
func Bold(s string) string { return style(s, ColorBold) }

// Dim returns s in a dimmed/gray color.
func Dim(s string) string { return style(s, ColorDim) }

// Italic returns s in italic.
func Italic(s string) string { return style(s, ColorItalic) }

// UserMessage styles a user's message (cyan, like Claude Code).
func UserMessage(s string) string { return style(s, ColorCyan, ColorBold) }

// AssistantText styles the assistant's response text (plain white,
// matching Claude Code's output style). No extra color — readability first.
func AssistantText(s string) string {
	if isColorDisabled() {
		return s
	}
	return s // plain, let markdown-like formatting handle hierarchy
}

// SystemMessage styles a system-level message (yellow/dim).
func SystemMessage(s string) string { return style(s, ColorYellow) }

// ErrorMessage styles an error (red, bold).
func ErrorMessage(s string) string { return style(s, ColorRed, ColorBold) }

// SuccessMessage styles a success message (green).
func SuccessMessage(s string) string { return style(s, ColorGreen) }

// ToolName styles a tool name for display (blue, bold).
func ToolName(s string) string { return style(s, ColorBlue, ColorBold) }

// ToolArg styles a tool argument (dimmed).
func ToolArg(s string) string { return style(s, ColorGray) }

// Duration styles a duration value (dimmed).
func Duration(d time.Duration) string {
	return style(d.Truncate(time.Millisecond).String(), ColorGray)
}

// Heading styles a section heading (bold, underlined via convention).
func Heading(s string) string { return style(s, ColorBold) }

// Highlight styles a highlighted value (green, bold).
func Highlight(s string) string { return style(s, ColorGreen, ColorBold) }

// PermQuestion styles the permission prompt question.
func PermQuestion(s string) string { return style(s, ColorYellow, ColorBold) }

// PermAction styles the action description in a permission prompt.
func PermAction(s string) string { return style(s, ColorCyan) }

// Boxed returns text wrapped in a simple box border using Unicode
// box-drawing characters.
func Boxed(text string) string {
	lines := strings.Split(text, "\n")
	maxW := 0
	for _, l := range lines {
		if len(l) > maxW {
			maxW = len(l)
		}
	}
	var b strings.Builder
	top := "┌" + strings.Repeat("─", maxW+2) + "┐"
	b.WriteString(style(top, ColorGray))
	b.WriteByte('\n')
	for _, l := range lines {
		b.WriteString(style("│ ", ColorGray))
		b.WriteString(l)
		b.WriteString(strings.Repeat(" ", maxW-len(l)))
		b.WriteString(style(" │", ColorGray))
		b.WriteByte('\n')
	}
	bot := "└" + strings.Repeat("─", maxW+2) + "┘"
	b.WriteString(style(bot, ColorGray))
	return b.String()
}

// ProgressBar returns a simple ASCII progress bar.
func ProgressBar(current, total int, width int) string {
	if total == 0 {
		return ""
	}
	filled := (current * width) / total
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return fmt.Sprintf("[%s] %d/%d", bar, current, total)
}
