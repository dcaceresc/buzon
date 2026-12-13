package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/view"
)

type chatFileHit struct {
	left, right int
	file        googlechat.Attachment
	preview     bool
}

func (m *GoogleChat) historyAttachmentAt(x, y int) (chatFileHit, bool) {
	left, _, _, _ := m.historyBodyRect()
	row, valid := m.historyRowAt(x, y)
	if !valid {
		return chatFileHit{}, false
	}
	x -= left
	hit, ok := m.attachmentHits[row]
	return hit, ok && x >= hit.left && x < hit.right
}

type chatAttachmentDialog struct {
	adding           bool
	urlInput         *textinput.Model
	picker           tea.Model
	files            []googlechat.Attachment
	selected         int
	expanded         bool
	image            *view.AttachmentImage
	animation        *view.GIFAnimation
	animationChecked bool
	animationStep    int
	animationGen     int
	animationCtx     context.Context
	cancelAnimation  context.CancelFunc
	layout           chatPreviewLayout
	frame            view.ImageFrame
	cancelPreview    context.CancelFunc
	loading          bool
	status           string
}

func (m *GoogleChat) SetImagePreferences(disableImages, autoLoadRemote bool) {
	if disableImages == m.disableImages && autoLoadRemote == m.autoLoadRemote {
		return
	}
	m.disableImages, m.autoLoadRemote = disableImages, autoLoadRemote
	m.resetInlinePreviews()
	if dialog := m.attachmentDialog; dialog != nil && dialog.expanded &&
		!m.chatImagePreviewAllowed(dialog.files[dialog.selected]) {
		m.closeAttachmentDialog(dialog)
	}
	if m.room != nil {
		m.renderMessages()
	}
}

func (m *GoogleChat) selectChatFile() {
	m.attachmentDialog = &chatAttachmentDialog{adding: true}
}

func (m *GoogleChat) pickLocalChatFile() {
	dir, _ := os.Getwd()
	m.setChatFilePicker(NewFilePicker(dir))
}

func (m *GoogleChat) setChatFilePicker(picker tea.Model) {
	m.attachmentDialog.adding = false
	m.attachmentDialog.picker, _ = picker.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
}

func (m *GoogleChat) OpenAttachmentDialog() bool { return m.attachmentDialog != nil }

func (m *GoogleChat) removeChatFile() {
	m.removeDraftFile(m.attachmentCursor)
}

func (m *GoogleChat) removeDraftFile(index int) {
	draft := m.drafts[m.draftSlot(m.room.Name)]
	if index >= 0 && index < len(draft.files) {
		path := draft.files[index]
		m.releaseImportedGIF(path)
		delete(draft.missing, path)
		draft.files = slices.Delete(draft.files, index, index+1)
		m.attachmentCursor = min(m.attachmentCursor, max(0, len(draft.files)-1))
		draft.uploads = draft.uploads[:min(len(draft.uploads), index)]
		draft.requestID = ""
		m.drafts[m.draftSlot(m.room.Name)] = draft
		m.sendError = nil
		m.saveChatDraftNow()
	}
}

func (m *GoogleChat) showChatAttachments() {
	files := m.receivedChatFiles()
	if len(files) > 0 {
		m.attachmentDialog = &chatAttachmentDialog{files: files}
	}
}

func (m *GoogleChat) receivedChatFiles() []googlechat.Attachment {
	var files []googlechat.Attachment
	for i := len(m.messages.Items) - 1; i >= 0; i-- {
		files = append(files, chatMessageFiles(m.messages.Items[i])...)
	}
	return files
}

func chatMessageFiles(message googlechat.Message) []googlechat.Attachment {
	files := message.Attachments
	if len(message.AttachedGIFs) == 0 {
		return files
	}
	files = append([]googlechat.Attachment(nil), files...)
	for _, gif := range message.AttachedGIFs {
		files = append(files, googlechat.Attachment{ContentName: "GIF", ContentType: "image/gif", ThumbnailURI: gif.URI})
	}
	return files
}

func chatFilename(file googlechat.Attachment) string {
	if name := chatText(file.ContentName, false); name != "" {
		return name
	}
	return t("google_chat.unnamed_file")
}

func (m *GoogleChat) handleAttachmentDialog(msg tea.Msg) tea.Cmd {
	dialog := m.attachmentDialog
	if dialog.picker != nil {
		var cmd tea.Cmd
		dialog.picker, cmd = dialog.picker.Update(msg)
		if cmd == nil {
			return nil
		}
		return func() tea.Msg {
			result := cmd()
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				if m.attachmentDialog != dialog {
					return nil
				}
				switch result := result.(type) {
				case FileSelectedMsg:
					draft := m.drafts[m.draftSlot(m.room.Name)]
					draft.files = append(draft.files, result.Paths...)
					m.attachmentCursor = max(0, len(draft.files)-1)
					draft.requestID = ""
					m.drafts[m.draftSlot(m.room.Name)] = draft
					m.sendError = nil
					m.attachmentDialog = nil
					return m.debounceChatDraft()
				case SaveFileSelectedMsg:
					dialog.picker = nil
					return m.saveChatFile(dialog, result.Path)
				case CancelFilePickerMsg:
					dialog.picker = nil
					if len(dialog.files) == 0 {
						m.attachmentDialog = nil
					}
				}
				return nil
			}}
		}
	}
	if dialog.adding {
		return m.handleChatAttachmentSource(dialog, msg)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == "esc" || key.String() == cancelKey() {
			m.closeAttachmentDialog(dialog)
			return nil
		}
		file := dialog.files[dialog.selected]
		switch key.String() {
		case "up", "down", config.Keybinds.Global.NavUp, config.Keybinds.Global.NavDown:
			if !dialog.expanded && !dialog.loading {
				step := 1
				if key.String() == "up" || key.String() == config.Keybinds.Global.NavUp {
					step = -1
				}
				dialog.selected = max(0, min(dialog.selected+step, len(dialog.files)-1))
				dialog.status = ""
			}
		case "enter":
			if !dialog.loading && (!dialog.expanded || len(dialog.frame.Lines) == 0) {
				return m.openChatFile(dialog, file)
			}
		case "o":
			if !dialog.loading && file.DriveDataRef.DriveFileID != "" {
				return m.chatFileTask(dialog, file.OpenDrive, "")
			}
		case "s":
			if !dialog.loading && file.AttachmentDataRef.ResourceName != "" {
				name := filepath.Base(strings.ReplaceAll(chatFilename(file), "\\", "/"))
				if name == "." || name == ".." || name == "/" {
					name = t("google_chat.unnamed_file")
				}
				dir, err := os.UserHomeDir()
				if err != nil {
					dir, _ = os.Getwd()
				}
				m.setChatFilePicker(NewSaveFilePicker(dir, name))
			}
		}
	}
	if wheel, ok := msg.(tea.MouseWheelMsg); ok && !dialog.expanded && !dialog.loading {
		dialog.selected = pickerWheel(wheel, dialog.selected, len(dialog.files))
		dialog.status = ""
	}
	if click, ok := msg.(tea.MouseClickMsg); ok && click.Button == tea.MouseLeft {
		panel := m.chatAttachmentPanel()
		x, y, w, rows := panel.Inner()
		index := chatFileWindow(dialog, rows) + click.Y - y
		if click.Y == y+rows-1 && rows >= 2 {
			_, hits := renderHints(hintsFromEntries(m.chatFileHints(dialog)), w, -1)
			if i := hintAt(hits, click.X-x); i >= 0 {
				return hintPressCmd(hits[i].Press)
			}
		}
		if !dialog.expanded && !dialog.loading && click.X >= x && click.X < x+w && click.Y >= y && click.Y < y+max(0, rows-2) && index < len(dialog.files) {
			if index == dialog.selected {
				return m.openChatFile(dialog, dialog.files[index])
			}
			dialog.selected, dialog.status = index, ""
		}
	}
	return nil
}

func (m *GoogleChat) chatImagePreviewAllowed(file googlechat.Attachment) bool {
	if m.disableImages || !isChatImage(file) {
		return false
	}
	return file.AttachmentDataRef.ResourceName != "" || m.autoLoadRemote && file.ThumbnailURI != ""
}

func (m *GoogleChat) openChatFile(dialog *chatAttachmentDialog, file googlechat.Attachment) tea.Cmd {
	if !m.chatImagePreviewAllowed(file) {
		if file.DriveDataRef.DriveFileID != "" {
			return m.chatFileTask(dialog, file.OpenDrive, "")
		}
		if file.AttachmentDataRef.ResourceName != "" {
			return m.handleAttachmentDialog(tea.KeyPressMsg{Text: "s", Code: 's'})
		}
		if file.ThumbnailURI != "" && isChatImage(file) {
			dialog.status = t("google_chat.remote_preview_disabled")
		} else {
			dialog.status = t("google_chat.file_unavailable")
		}
		return nil
	}

	dialog.expanded = true
	return m.renderExpandedPreview(dialog)
}

func (m *GoogleChat) closeAttachmentDialog(dialog *chatAttachmentDialog) {
	if dialog.cancelPreview != nil {
		dialog.cancelPreview()
	}
	if dialog.cancelAnimation != nil {
		dialog.cancelAnimation()
	}
	m.attachmentDialog = nil
}

func (m *GoogleChat) expandedPreviewLayout() chatPreviewLayout {
	_, _, cols, rows := m.chatAttachmentPanel().Inner()
	layout := chatPreviewLayout{protocol: m.imageProtocol, bounds: view.ImageBounds{MaxCols: max(1, cols), MaxRows: max(1, rows-2)}}
	if dialog := m.attachmentDialog; dialog != nil && dialog.animation != nil {
		layout = gifPreviewLayout(layout)
	}
	return layout
}

func gifPreviewLayout(layout chatPreviewLayout) chatPreviewLayout {
	if layout.protocol != view.ImageProtocolKitty {
		layout.protocol = view.ImageProtocolHalfBlock
	}
	return layout
}

func (m *GoogleChat) resizeExpandedPreview(dialog *chatAttachmentDialog) tea.Cmd {
	if !dialog.expanded || dialog.loading || dialog.picker != nil || dialog.image == nil ||
		dialog.layout == m.expandedPreviewLayout() {
		return nil
	}
	return m.renderExpandedPreview(dialog)
}

func (m *GoogleChat) renderExpandedPreview(dialog *chatAttachmentDialog) tea.Cmd {
	layout := m.expandedPreviewLayout()
	file := dialog.files[dialog.selected]
	service, image := m.service, dialog.image
	animation, checked, step := dialog.animation, dialog.animationChecked, dialog.animationStep
	ctx, cancel := context.WithTimeout(m.ctx, time.Minute)
	dialog.cancelPreview = cancel
	dialog.animationGen++
	gen := dialog.animationGen
	dialog.loading = true
	if image == nil {
		dialog.status = t("google_chat.loading")
	}
	return func() tea.Msg {
		defer cancel()
		var frame view.ImageFrame
		var err error
		if image == nil {
			image, err = loadChatImage(ctx, service, file)
		}
		if err == nil && !checked {
			animation = image.Animation()
			checked = true
		}
		if err == nil && animation != nil {
			layout = gifPreviewLayout(layout)
			frame, err = animation.Render(step, layout.protocol, layout.bounds)
		} else if err == nil {
			frame, err = image.Render(layout.protocol, layout.bounds)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.attachmentDialog != dialog {
				return nil
			}
			dialog.frame, dialog.layout, dialog.image = frame, layout, image
			dialog.animation, dialog.animationChecked = animation, checked
			dialog.loading, dialog.cancelPreview, dialog.status = false, nil, ""
			if err != nil {
				dialog.status = chatErrorDiagnostic(err) + t("google_chat.file_failed")
				return nil
			}
			if animation != nil {
				if delay := animation.NextDelay(step); delay > 0 {
					return m.nextChatGIFFrame(dialog, gen, delay)
				}
			}
			return nil
		}}
	}
}

func (m *GoogleChat) nextChatGIFFrame(dialog *chatAttachmentDialog, gen int, delay time.Duration) tea.Cmd {
	if dialog.animationCtx == nil {
		dialog.animationCtx, dialog.cancelAnimation = context.WithCancel(m.ctx)
	}
	ctx := dialog.animationCtx
	return func() tea.Msg {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.attachmentDialog != dialog || dialog.animationGen != gen {
				return nil
			}
			dialog.animationStep++
			return m.renderExpandedPreview(dialog)
		}}
	}
}

func (m *GoogleChat) saveChatFile(dialog *chatAttachmentDialog, path string) tea.Cmd {
	file := dialog.files[dialog.selected]
	service, ctx := m.service, m.ctx
	return m.chatFileTask(dialog, func() error {
		dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		transfer, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		err = service.DownloadAttachment(transfer, file, dst, googlechat.MaxAttachmentBytes)
		if closeErr := dst.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			_ = os.Remove(path)
		}
		return err
	}, t("google_chat.file_saved"))
}

func (m *GoogleChat) chatFileTask(dialog *chatAttachmentDialog, task func() error, done string) tea.Cmd {
	dialog.loading, dialog.status = true, t("google_chat.loading")
	return func() tea.Msg {
		err := task()
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.attachmentDialog != dialog {
				return nil
			}
			dialog.loading, dialog.status = false, done
			switch {
			case errors.Is(err, os.ErrExist):
				dialog.status = t("google_chat.file_exists")
			case err != nil:
				dialog.status = chatErrorDiagnostic(err) + t("google_chat.file_failed")
			}
			return nil
		}}
	}
}

func (m *GoogleChat) chatAttachmentPanel() Panel {
	return Panel{Title: t("google_chat.received_files"), Width: m.width, Height: m.height, PadX: 1, Focused: true}
}

func chatFileWindow(dialog *chatAttachmentDialog, rows int) int {
	return max(0, dialog.selected-max(1, rows-2)+1)
}

func (m *GoogleChat) chatFileHints(dialog *chatAttachmentDialog) []helpEntry {
	hints := []helpEntry{helpItem("", cancelKey(), t("google_chat.back"))}
	file := dialog.files[dialog.selected]
	if file.AttachmentDataRef.ResourceName != "" {
		hints = append(hints, helpItem("", "s", t("google_chat.save_file")))
	}
	if file.DriveDataRef.DriveFileID != "" {
		hints = append(hints, helpItem("", "o", t("google_chat.open_drive")))
	}
	if !dialog.loading && (!dialog.expanded || len(dialog.frame.Lines) == 0) && m.chatImagePreviewAllowed(file) {
		hints = append(hints, helpItem("", "enter", t("google_chat.open_image")))
	}
	return hints
}

func (m *GoogleChat) renderAttachmentDialog() tea.View {
	dialog := m.attachmentDialog
	if dialog.picker != nil {
		return dialog.picker.View()
	}
	if dialog.adding {
		return m.renderChatAttachmentSource(dialog)
	}
	panel := m.chatAttachmentPanel()
	_, _, cols, rows := panel.Inner()
	file := dialog.files[dialog.selected]
	if !dialog.expanded {
		start := chatFileWindow(dialog, rows)
		end := min(len(dialog.files), start+max(0, rows-2))
		for i := start; i < end; i++ {
			item := dialog.files[i]
			name := "📎 " + chatFilename(item)
			if item.DriveDataRef.DriveFileID != "" {
				name += " · Google Drive"
			}
			panel.Lines = append(panel.Lines, paintRow(name, cols, i == dialog.selected, false))
		}
	} else {
		panel.Title = chatFilename(file)
		if dialog.layout == m.expandedPreviewLayout() && m.chatImagePreviewAllowed(file) {
			panel.Lines = dialog.frame.Lines
		}
	}
	if rows >= 2 {
		panel.Lines = fitLines(panel.Lines, cols, rows-2)
		bar, _ := renderHints(hintsFromEntries(m.chatFileHints(dialog)), cols, -1)
		panel.Lines = append(panel.Lines, dialog.status, bar)
	}
	return tea.NewView(panel.Render())
}

func sendChatDraft(ctx context.Context, service *googlechat.Service, space, text string, draft chatDraft, destinations ...googlechat.MessageDestination) ([]googlechat.AttachmentDataRef, googlechat.Message, error) {
	uploads := append([]googlechat.AttachmentDataRef(nil), draft.uploads...)
	var waitUntil time.Time
	for _, path := range draft.files[len(uploads):] {
		if err := waitChatWrite(ctx, waitUntil); err != nil {
			return uploads, googlechat.Message{}, err
		}
		transfer, cancel := context.WithTimeout(ctx, 5*time.Minute)
		uploaded, err := service.UploadAttachment(transfer, space, path)
		cancel()
		if err != nil {
			return uploads, googlechat.Message{}, err
		}
		uploads = append(uploads, uploaded)
		waitUntil = time.Now().Add(time.Second)
	}
	if err := waitChatWrite(ctx, waitUntil); err != nil {
		return uploads, googlechat.Message{}, err
	}
	var destination googlechat.MessageDestination
	if len(destinations) > 0 {
		destination = destinations[0]
	}
	message, err := service.SendTo(ctx, space, text, draft.requestID, destination, uploads...)
	return uploads, message, err
}

func waitChatWrite(ctx context.Context, until time.Time) error {
	delay := time.Until(until)
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
