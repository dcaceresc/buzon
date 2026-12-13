package tui

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/view"
)

func (m *GoogleChat) handleChatAttachmentSource(dialog *chatAttachmentDialog, msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.closeAttachmentDialog(dialog)
		return nil
	}
	if dialog.loading {
		return nil
	}
	if dialog.urlInput != nil {
		if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "enter" {
			return m.importChatGIF(dialog, view.DownloadGIF)
		}
		input, cmd := dialog.urlInput.Update(msg)
		dialog.urlInput = &input
		return cmd
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "down", "tab", "shift+tab":
			dialog.selected = 1 - dialog.selected
		case "enter":
			return m.openChatAttachmentSource(dialog)
		}
	case tea.MouseClickMsg:
		x, y, width, rows := m.chatAttachmentPanel().Inner()
		if msg.Button == tea.MouseLeft && msg.X >= x && msg.X < x+width && msg.Y >= y && msg.Y < y+min(rows, 2) {
			dialog.selected = msg.Y - y
			return m.openChatAttachmentSource(dialog)
		}
	}
	return nil
}

func (m *GoogleChat) openChatAttachmentSource(dialog *chatAttachmentDialog) tea.Cmd {
	if dialog.selected == 0 {
		m.pickLocalChatFile()
		return nil
	}
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "https://"
	input.CharLimit = 8192
	input.SetStyles(ThemedTextInputStyles())
	input.SetVirtualCursor(false)
	cmd := input.Focus()
	dialog.urlInput = &input
	return cmd
}

func (m *GoogleChat) renderChatAttachmentSource(dialog *chatAttachmentDialog) tea.View {
	panel := m.chatAttachmentPanel()
	panel.Title = t("composer.attach")
	x, y, width, rows := panel.Inner()
	hints := []helpEntry{helpItem("", "esc", t("google_chat.back"))}
	if dialog.urlInput != nil {
		panel.Title = t("google_chat.gif_from_url")
		dialog.urlInput.SetWidth(max(1, width))
		panel.Lines = []string{dialog.urlInput.View(), dialog.status}
		hints = append(hints, helpItem("", "enter", t("composer.attach")))
	} else {
		for i, label := range []string{t("google_chat.attach_local_file"), t("google_chat.gif_from_url")} {
			panel.Lines = append(panel.Lines, paintRow(" "+label, width, dialog.selected == i, false))
		}
		hints = append(hints, helpItem("", "↑ ↓", t("key_hints.select")), helpItem("", "enter", t("google_chat.open")))
	}
	if rows >= 3 {
		bar, _ := renderHints(hintsFromEntries(hints), width, -1)
		panel.Lines = append(fitLines(panel.Lines, width, rows-1), bar)
	}
	result := tea.NewView(panel.Render())
	if dialog.urlInput != nil && !dialog.loading {
		if cursor := dialog.urlInput.Cursor(); cursor != nil && cursor.Position.X < width && rows > 0 {
			cursor.Position.X += x
			cursor.Position.Y += y
			result.Cursor = cursor
		}
	}
	return result
}

func (m *GoogleChat) importChatGIF(dialog *chatAttachmentDialog, download func(context.Context, string) ([]byte, error)) tea.Cmd {
	rawURL := strings.TrimSpace(dialog.urlInput.Value())
	room := m.room.Name
	ctx, cancel := context.WithTimeout(m.ctx, time.Minute)
	dialog.cancelPreview = cancel
	dialog.loading, dialog.status = true, t("google_chat.loading")
	return func() tea.Msg {
		data, err := download(ctx, rawURL)
		var path string
		var stopCleanup func() bool
		if err == nil {
			path, stopCleanup, err = stageChatGIF(ctx, data)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			defer cancel()
			if m.attachmentDialog != dialog {
				return nil
			}
			dialog.loading, dialog.cancelPreview = false, nil
			if err != nil {
				dialog.status = chatGIFImportStatus(err)
				return nil
			}
			if !stopCleanup() {
				dialog.status = t("google_chat.gif_download_failed")
				return nil
			}
			if ctx.Err() != nil {
				_ = os.Remove(path)
				dialog.status = t("google_chat.gif_download_failed")
				return nil
			}
			if m.importedGIFs == nil {
				m.importedGIFs = make(map[string]struct{})
			}
			m.importedGIFs[path] = struct{}{}
			m.importedGIFData[path] = data
			draft := m.drafts[m.draftSlot(room)]
			draft.files = append(draft.files, path)
			m.attachmentCursor = len(draft.files) - 1
			draft.requestID = ""
			m.drafts[m.draftSlot(room)] = draft
			m.attachmentDialog, m.sendError = nil, nil
			return m.debounceChatDraft()
		}}
	}
}

func stageChatGIF(ctx context.Context, data []byte) (string, func() bool, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	file, err := os.CreateTemp("", "chat-*.gif")
	if err != nil {
		return "", nil, err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(file.Name())
		return "", nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = os.Remove(file.Name()) })
	return file.Name(), stop, nil
}

func chatGIFImportStatus(err error) string {
	switch {
	case errors.Is(err, view.ErrGIFURL):
		return t("google_chat.gif_url_https")
	case errors.Is(err, view.ErrGIF):
		return t("google_chat.gif_url_invalid")
	case errors.Is(err, view.ErrRemoteImageTooLarge):
		return t("google_chat.gif_url_large")
	default:
		return t("google_chat.gif_download_failed")
	}
}

func (m *GoogleChat) releaseImportedGIF(path string) {
	if _, owned := m.importedGIFs[path]; owned {
		if err := os.Remove(path); err == nil || errors.Is(err, os.ErrNotExist) {
			delete(m.importedGIFs, path)
			delete(m.importedGIFData, path)
		}
	}
}
