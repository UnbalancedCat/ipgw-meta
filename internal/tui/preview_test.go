package tui

import (
	"flag"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
)

// An opt-in layout preview for checking the user's actual terminal fonts.
// This type has only a screen. It cannot load a store or call a gateway.
var previewUI = flag.Bool("tui.preview", false, "inspect synthetic TUI screens in this terminal")

type preview struct{ *screen }

func TestOfflinePreview(t *testing.T) {
	if !*previewUI {
		t.Skip("manual terminal preview")
	}
	if !cli.IsSafeTerminal(os.Stdin, os.Stderr) {
		t.Fatal("requires interactive stdin and stderr")
	}
	s := exampleScreen()
	s.version = "PREVIEW"
	s.color = os.Getenv("NO_COLOR") == ""
	s.notice = "PREVIEW / simulated data / navigation only"
	s.cfg.DefaultProfile = s.request.Profile
	s.interfaces[0].Name = "以太网 2"
	s.sessions[0].Location = "宿舍区 A-12 / " + strings.Repeat("教学楼无线网络", 4)
	_, err := tea.NewProgram(preview{s}, tea.WithInput(os.Stdin), tea.WithOutput(os.Stderr)).Run()
	if err != nil {
		t.Fatal("preview could not start")
	}
}

func (p preview) Init() tea.Cmd  { return nil }
func (p preview) View() tea.View { return view(p.layout()) }
func (p preview) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		p.width, p.height = event.Width, event.Height
		p.scroll = 0
	case tea.KeyPressMsg:
		key := strings.ToLower(event.String())
		if key == "ctrl+c" || key == "q" {
			return p, tea.Quit
		}
		if p.width < 40 || p.height < 12 {
			return p, nil
		}
		if next, ok := p.destination(key); ok {
			p.current, p.cursor, p.scroll = next, 0, 0
		} else {
			p.navigate(key)
		}
	}
	return p, nil
}
