package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

var chatSetupSteps = [...]string{
	"google_chat.setup_project",
	"google_chat.setup_consent",
	"google_chat.setup_app",
	"google_chat.setup_client",
}

type chatOAuthSetup struct {
	step, offset int
	path, status string
}

func (m *GoogleChat) handleChatSetup(msg tea.Msg) tea.Cmd {
	if m.loading {
		return nil
	}
	setup := m.setup
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter", "right":
			if setup.step < len(chatSetupSteps)-1 {
				setup.step++
				setup.offset = 0
				setup.status = ""
				return nil
			}
			if msg.String() == "enter" {
				setup.status = t("google_chat.setup_checking")
				setup.offset = 0
				return m.Init(true, m.useDaemon)
			}
		case "left":
			setup.step = max(0, setup.step-1)
			setup.offset = 0
			setup.status = ""
		case "up":
			setup.offset = max(0, setup.offset-1)
		case "down":
			setup.offset++
		case "p":
			if setup.step == len(chatSetupSteps)-1 && setup.path != "" {
				return tea.SetClipboard(setup.path)
			}
		case "o":
			return func() tea.Msg {
				err := googlechat.OpenSetupGuide()
				return GoogleChatResult{view: m, apply: func() tea.Cmd {
					if err != nil && m.setup == setup {
						setup.status = t("google_chat.browser")
						setup.offset = 0
					}
					return nil
				}}
			}
		}
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			setup.offset = max(0, setup.offset-inboxWheelRows)
		case tea.MouseWheelDown:
			setup.offset += inboxWheelRows
		}
	case tea.MouseClickMsg:
		panel, hits := m.chatSetupPanel()
		x, y, _, rows := panel.Inner()
		if msg.Button == tea.MouseLeft && rows > 1 && msg.Y == y+rows-1 {
			if i := hintAt(hits, msg.X-x); i >= 0 {
				return hintPressCmd(hits[i].Press)
			}
		}
	}
	// Clamp to the visible page so repeated Down at the end is reversible.
	panel, _ := m.chatSetupPanel()
	setup.offset = panel.Scroll.Offset
	return nil
}

func (m *GoogleChat) chatSetupPanel() (Panel, []hintHit) {
	setup := m.setup
	panel := Panel{
		Title: t("google_chat.setup_title"),
		Info:  fmt.Sprintf("%d/%d", setup.step+1, len(chatSetupSteps)),
		Width: m.width, Height: m.height, PadX: 1, Focused: true,
	}
	_, _, width, rows := panel.Inner()
	content := t(chatSetupSteps[setup.step])
	if setup.step == 1 && googlechat.PreviewEnabled() {
		content += "\n\n" + t("google_chat.setup_preview_scopes")
	}
	action := "google_chat.setup_next"
	if setup.step == len(chatSetupSteps)-1 {
		path := chatText(setup.path, false)
		if path == "" {
			path = t("google_chat.setup_path_override")
		}
		content = fmt.Sprintf(content, path)
		action = "google_chat.setup_check"
	}
	if setup.status != "" {
		content = setup.status + "\n\n" + content
	}
	lines := strings.Split(ansi.Hardwrap(ansi.Wrap(content, max(1, width), ""), max(1, width), true), "\n")
	visible := max(1, rows-1)
	offset := min(setup.offset, max(0, len(lines)-visible))
	end := min(len(lines), offset+visible)
	panel.Lines = append(panel.Lines, lines[offset:end]...)
	panel.Scroll = &Scrollbar{Offset: offset, Total: len(lines), Visible: visible}
	panel.ScrollRows = visible
	if rows <= 1 {
		return panel, nil
	}
	hints := []helpEntry{
		helpItem("", "enter", t(action)),
		helpItem("", "esc", t("google_chat.back")),
	}
	if setup.step == len(chatSetupSteps)-1 && setup.path != "" {
		hints = append(hints, helpItem("", "p", t("google_chat.setup_copy_path")))
	}
	hints = append(hints, helpItem("", "o", t("google_chat.setup_docs")))
	if setup.step > 0 {
		hints = append(hints, helpItem("", "left", t("google_chat.setup_previous")))
	}
	footer, hits := renderHints(hintsFromEntries(hints), width, -1)
	panel.Lines = append(panel.Lines, make([]string, rows-1-len(panel.Lines))...)
	panel.Lines = append(panel.Lines, footer)
	return panel, hits
}
