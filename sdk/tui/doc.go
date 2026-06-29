// Package tui provides Claude Code-style terminal UI primitives.
//
// The package is zero-dependency: ANSI escape codes + stdlib only.
// Every public function returns a styled string the caller writes
// to stdout/stderr. Colors are automatically disabled when NO_COLOR
// is set or TERM=dumb.
//
// Key concepts:
//   - style.go: color constants and styling functions for roles,
//     statuses, and emphasis.
//   - render.go: higher-level renderers for events (tool calls,
//     permissions, agent lifecycle, plan steps).
//   - spinner.go: braille frame spinner for "thinking..." states.
package tui
