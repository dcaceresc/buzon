package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dcaceresc/buzon/theme"
)

const (
	// themePreviewMaxWidth caps the preview box width.
	themePreviewMaxWidth = 60
	// themePreviewMinWidth is the narrowest pane that still gets a preview.
	themePreviewMinWidth = 24
)

func (m *Settings) updateTheme(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	themes := m.themes

	switch msg.String() {
	case "up", "k":
		if len(themes) > 0 {
			m.themeCursor = (m.themeCursor - 1 + len(themes)) % len(themes)
		}
	case keyDown, "j":
		if len(themes) > 0 {
			m.themeCursor = (m.themeCursor + 1) % len(themes)
		}
	case keyEnter, "space", keyRight, "l":
		if m.themeCursor < len(themes) {
			selected := themes[m.themeCursor]
			theme.SetTheme(selected.Name)
			RebuildStyles()
			m.cfg.Theme = selected.Name
			return m, m.saveConfig()
		}
	}
	return m, nil
}

// themePage lists the themes, previewing the highlighted one below them
// when the panel, width cells wide inside, has room for it. The rows are
// drawn when shown.
func (m *Settings) themePage(width int) settingsPage {
	themes, active, selected := m.themes, theme.ActiveTheme.Name, m.pageSelection(m.themeCursor)
	page := settingsPage{
		key:      "theme",
		bodyLen:  len(themes),
		focusTop: m.themeCursor,
		focusBot: m.themeCursor,
		rows:     true,
		selected: selected,
		help:     t("settings_theme.help"),
	}
	page.line = func(i int) string {
		rest := ""
		if themes[i].Name == active {
			rest = " " + lsStyles.accent.Render("("+t("settings_theme.current")+")")
		}
		return settingsRow(themes[i].Name, rest, i == selected)
	}

	previewTheme := theme.ActiveTheme
	if m.themeCursor >= 0 && m.themeCursor < len(m.themes) {
		previewTheme = m.themes[m.themeCursor]
	}
	if previewWidth := min(settingsTextWidth(width), themePreviewMaxWidth); previewWidth >= themePreviewMinWidth {
		page.extra = "\n" + renderThemePreview(previewTheme, previewWidth)
	}
	if !m.cfg.HideTips {
		page.note = lsStyles.tip.Render(t("theme_preview.custom_tip"))
	}
	return page
}

// renderThemePreview renders a small mockup showing how a theme looks. The
// box is previewWidth cells wide in total (border and padding included).
func renderThemePreview(colors theme.Theme, previewWidth int) string {
	previewWidth = min(previewWidth, themePreviewMaxWidth)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colors.AccentDark).
		Padding(1, 2).
		Width(previewWidth)
	inner := max(1, previewWidth-box.GetHorizontalFrameSize())

	accent := lipgloss.NewStyle().Foreground(colors.Accent)
	accentBold := lipgloss.NewStyle().Foreground(colors.Accent).Bold(true)
	secondary := lipgloss.NewStyle().Foreground(colors.Secondary)
	muted := lipgloss.NewStyle().Foreground(colors.MutedText)
	dim := lipgloss.NewStyle().Foreground(colors.DimText)
	danger := lipgloss.NewStyle().Foreground(colors.Danger)
	warn := lipgloss.NewStyle().Foreground(colors.Warning)
	tip := lipgloss.NewStyle().Foreground(colors.Tip).Italic(true)
	link := lipgloss.NewStyle().Foreground(colors.Link)
	title := lipgloss.NewStyle().Foreground(colors.AccentText).Background(colors.AccentDark).Padding(0, 1)
	activeTab := lipgloss.NewStyle().Foreground(colors.Accent).Bold(true).Underline(true)
	activeFolder := lipgloss.NewStyle().Background(colors.Accent).Foreground(colors.Contrast).Bold(true).Padding(0, 1)

	var b strings.Builder

	b.WriteString(title.Render(t("theme_preview.title")+colors.Name) + "\n\n")
	b.WriteString(activeTab.Render(t("theme_preview.inbox")) + "  " + secondary.Render(t("theme_preview.sent")) + "  " + secondary.Render(t("theme_preview.drafts")) + "\n")
	b.WriteString(secondary.Render(strings.Repeat("─", inner)) + "\n")

	b.WriteString(accentBold.Render("▌ ") + dim.Render("Alice  ") + accent.Render(t("theme_preview.tomorrow")) + "  " + muted.Render(t("theme_preview.two_minutes")) + "\n")
	b.WriteString("  " + dim.Render("Bob    ") + secondary.Render(t("theme_preview.reply")) + "  " + muted.Render(t("theme_preview.one_hour")) + "\n")
	b.WriteString("  " + dim.Render("Carol  ") + secondary.Render(t("theme_preview.question")) + "    " + muted.Render(t("theme_preview.three_hours")) + "\n\n")

	b.WriteString(accentBold.Render(t("theme_preview.folders")) + "\n")
	b.WriteString(activeFolder.Render(" INBOX ") + "  " + secondary.Render(t("theme_preview.sent")) + "  " + secondary.Render(t("theme_preview.trash")) + "\n\n")

	b.WriteString(accentBold.Render(t("theme_preview.success")) + accent.Render(t("theme_preview.sent_feedback")) + "\n")
	b.WriteString(danger.Render(t("theme_preview.error")) + danger.Render(t("theme_preview.connection_failed")) + "\n")
	b.WriteString(warn.Render(t("theme_preview.keybind_conflict")) + "\n")
	b.WriteString(tip.Render(t("theme_preview.help")) + "\n")
	b.WriteString(link.Render("https://example.com"))

	// Truncate instead of wrapping so the mockup keeps its shape (and height)
	// in narrow panes.
	return box.Render(truncateLines(b.String(), inner))
}
