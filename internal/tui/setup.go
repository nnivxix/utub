package tui

import (
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/nnivxix/utub/internal/binmgr"
	"github.com/nnivxix/utub/internal/platform"
)

// setupPoll is how often the setup screen re-checks PATH, so the user can
// install in another terminal tab and watch this one move on by itself.
const setupPoll = 2 * time.Second

// setupModel is the first-run gate: utub is a wrapper around yt-dlp and
// ffmpeg, so without them nothing works. Instead of failing on the first link,
// it says exactly what to install and continues the moment it is done.
type setupModel struct {
	set    binmgr.Set
	needJS bool // no deno/node/bun on PATH; recommended, skippable
}

// setupCheckMsg carries a fresh scan of the required binaries.
type setupCheckMsg struct {
	set    binmgr.Set
	needJS bool
}

// setupTickMsg asks for another scan.
type setupTickMsg struct{}

func newSetup(set binmgr.Set, needJS bool) setupModel { return setupModel{set: set, needJS: needJS} }

// ready means nothing is left to install, so the screen moves on by itself.
func (m setupModel) ready() bool { return m.set.Ready() == nil && !m.needJS }

// canSkip means only the recommended JS runtime is missing: enter continues.
func (m setupModel) canSkip() bool { return m.set.Ready() == nil && m.needJS }

func setupTick() tea.Cmd {
	return tea.Tick(setupPoll, func(time.Time) tea.Msg { return setupTickMsg{} })
}

func (m setupModel) View() string {
	var b strings.Builder

	b.WriteString(styleHeading.Render("One-time setup"))
	b.WriteString("\n")
	b.WriteString(styleMuted.Render("utub downloads with yt-dlp and merges with ffmpeg. Install them, and this screen continues by itself."))
	b.WriteString("\n\n")

	for _, tool := range []binmgr.Tool{m.set.YTDLP, m.set.FFmpeg} {
		b.WriteString(toolBlock(tool))
	}

	if hint := platform.NeedsPackageManager(); hint != "" {
		b.WriteString(styleNotice.Render("  " + hint))
		b.WriteString("\n\n")
	}

	if m.needJS {
		mark := styleDanger.Render("✗")
		b.WriteString("  " + mark + " deno " + styleMuted.Render("  a JavaScript runtime — YouTube needs one to unlock formats:"))
		b.WriteString("\n")
		b.WriteString("    " + styleKey.Render(platform.InstallCommand("deno")))
		b.WriteString("\n\n")
	}

	if m.canSkip() {
		b.WriteString(styleMuted.Render("Waiting for it to appear on PATH — or press enter to continue without it (some videos may fail)."))
		return b.String()
	}
	b.WriteString(styleMuted.Render("Waiting for them to appear on PATH…"))
	return b.String()
}

// toolBlock renders one tool as a ✓ line, or a ✗ line followed by the command
// that fixes it.
func toolBlock(tool binmgr.Tool) string {
	if tool.Available() {
		return "  " + styleGood.Render("✓") + " " + tool.Name + styleMuted.Render("  "+tool.Version) + "\n\n"
	}

	var b strings.Builder
	switch {
	case errors.Is(tool.Err, binmgr.ErrTooOld):
		b.WriteString("  " + styleDanger.Render("✗") + " " + tool.Name + styleMuted.Render("  too old ("+tool.Version+") — update it:") + "\n")
		b.WriteString("    " + styleKey.Render(platform.UpdateCommand()) + "\n")
	default:
		b.WriteString("  " + styleDanger.Render("✗") + " " + tool.Name + styleMuted.Render("  not installed — run:") + "\n")
		if cmd := platform.InstallCommand(tool.Name); cmd != "" {
			b.WriteString("    " + styleKey.Render(cmd) + "\n")
		} else {
			b.WriteString("    " + styleMuted.Render(strings.Join(tool.Hints, "  ·  ")) + "\n")
		}
	}
	b.WriteString("\n")
	return b.String()
}
