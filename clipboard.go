package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// copyTimeoutMsg clears the notice after 2s; the ID stops a stale
// timer from clearing a newer copy.
type copyTimeoutMsg struct {
	id int
}

// copyResultMsg reports a copy attempt's outcome line.
type copyResultMsg struct {
	id     int
	notice string
}

// copyCmd copies with the native tool when available, else OSC52.
func copyCmd(id int, body string) tea.Cmd {
	if tool := clipboardTool(); tool != nil {
		return func() tea.Msg {
			if err := runClipboardTool(tool, body); err != nil {
				return copyResultMsg{id: id, notice: "copy failed: " + err.Error()}
			}
			return copyResultMsg{id: id, notice: "✓ Copied to clipboard"}
		}
	}
	// OSC52 fallback, e.g. over SSH. It has no acknowledgement, so
	// the notice cannot confirm success.
	return tea.Batch(
		tea.SetClipboard(body),
		func() tea.Msg {
			return copyResultMsg{id: id, notice: "✓ Sent via OSC52 (if supported)"}
		},
	)
}

// clipboardTool returns the native copy argv, or nil. wl-copy serves
// Wayland sessions, xclip serves X11.
func clipboardTool() []string {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if _, err := exec.LookPath("wl-copy"); err == nil {
			return []string{"wl-copy"}
		}
	}
	if os.Getenv("DISPLAY") != "" {
		if _, err := exec.LookPath("xclip"); err == nil {
			return []string{"xclip", "-selection", "clipboard"}
		}
	}
	return nil
}

// runClipboardTool pipes body into the tool; the timeout kills a hung
// tool so the notice cannot stall.
func runClipboardTool(tool []string, body string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool[0], tool[1:]...)
	cmd.Stdin = strings.NewReader(body)
	return cmd.Run()
}
