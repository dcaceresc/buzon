package tui

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/view"
)

const chatPreviewCacheSize = 64

type chatPreviewLayout struct {
	bounds   view.ImageBounds
	protocol view.ImageProtocol
}

type chatPreviewKey struct {
	file googlechat.Attachment
	chatPreviewLayout
}

type chatImagePlacement struct {
	image view.ImagePlacement
	col   int
}

type chatInlinePreviews struct {
	ctx     context.Context
	cancel  context.CancelFunc
	results map[chatPreviewKey]view.ImageFrame
	order   []chatPreviewKey
	loading bool
}

func isChatImage(file googlechat.Attachment) bool {
	contentType := strings.ToLower(strings.TrimSpace(file.ContentType))
	if strings.HasPrefix(contentType, "image/") {
		return true
	}
	switch contentType {
	case "", "application/octet-stream":
		switch strings.ToLower(filepath.Ext(file.ContentName)) {
		case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp":
			return true
		}
	}
	return false
}

func loadChatImage(ctx context.Context, service *googlechat.Service, file googlechat.Attachment) (*view.AttachmentImage, error) {
	var download func(io.Writer, int64) error
	if file.AttachmentDataRef.ResourceName != "" {
		download = func(dst io.Writer, limit int64) error {
			return service.DownloadAttachment(ctx, file, dst, limit)
		}
	}
	return view.LoadAttachmentImage(ctx, file.ThumbnailURI, download)
}

func (m *GoogleChat) resetInlinePreviews() {
	if m.inlinePreviews != nil {
		m.inlinePreviews.cancel()
		m.inlinePreviews = nil
	}
}

func (m *GoogleChat) inlinePreviewKey(file googlechat.Attachment) chatPreviewKey {
	return chatPreviewKey{file: file, chatPreviewLayout: chatPreviewLayout{
		protocol: m.imageProtocol,
		bounds: view.ImageBounds{
			MaxCols: max(1, min(44, m.body.Width()*3/4)),
			MaxRows: max(1, min(8, m.body.Height()/2)),
		},
	}}
}

func (m *GoogleChat) inlinePreview(file googlechat.Attachment) view.ImageFrame {
	if m.inlinePreviews == nil || !m.chatImagePreviewAllowed(file) {
		return view.ImageFrame{}
	}
	return m.inlinePreviews.results[m.inlinePreviewKey(file)]
}

// LoadVisiblePreviews starts at most one request and leaves older previews
// alone until their messages scroll into view.
func (m *GoogleChat) LoadVisiblePreviews() tea.Cmd {
	if dialog := m.attachmentDialog; dialog != nil {
		return m.resizeExpandedPreview(dialog)
	}
	if !m.conversationVisible() || m.service == nil || (m.loading && !m.loadingSpaces) || m.err != nil ||
		m.disableImages || m.emoji != nil {
		return nil
	}
	state := m.inlinePreviews
	if state != nil && state.loading {
		return nil
	}
	top := m.body.YOffset()
	// Prefer the latest visible media and bound the automatic working set.
	first := max(top, top+m.body.Height()-chatPreviewCacheSize/2)
	for row := top + m.body.Height() - 1; row >= first; row-- {
		hit, ok := m.attachmentHits[row]
		if !ok || hit.preview || !m.chatImagePreviewAllowed(hit.file) {
			continue
		}
		key := m.inlinePreviewKey(hit.file)
		if state == nil {
			ctx, cancel := context.WithCancel(m.ctx)
			state = &chatInlinePreviews{ctx: ctx, cancel: cancel, results: make(map[chatPreviewKey]view.ImageFrame)}
			m.inlinePreviews = state
		}
		if _, attempted := state.results[key]; !attempted {
			return m.loadInlinePreview(state, key)
		}
	}
	return nil
}

func (m *GoogleChat) loadInlinePreview(state *chatInlinePreviews, key chatPreviewKey) tea.Cmd {
	state.loading = true
	service := m.service
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(state.ctx, 20*time.Second)
		defer cancel()
		var preview view.ImageFrame
		if image, err := loadChatImage(ctx, service, key.file); err == nil {
			preview, _ = image.Render(key.protocol, key.bounds)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.inlinePreviews != state {
				return nil
			}
			m.applyInlinePreview(state, key, preview)
			return nil
		}}
	}
}

func (m *GoogleChat) applyInlinePreview(state *chatInlinePreviews, key chatPreviewKey, preview view.ImageFrame) {
	state.loading = false
	atBottom := m.followingHistoryTail()
	keepSelectionEnd := m.selectedHistoryEndVisible()
	top := m.body.YOffset() + m.previewRowsAbove(key, preview)
	if len(state.order) == chatPreviewCacheSize {
		evicted := state.order[0]
		top -= m.previewRowsAbove(evicted, state.results[evicted])
		delete(state.results, evicted)
		state.order = state.order[1:]
	}
	state.results[key] = preview
	state.order = append(state.order, key)
	m.renderMessages()
	if atBottom {
		m.body.GotoBottom()
	} else {
		m.body.SetYOffset(top)
	}
	m.keepHistorySelectionVisible(keepSelectionEnd)
}

func (m *GoogleChat) previewRowsAbove(key chatPreviewKey, preview view.ImageFrame) int {
	if len(preview.Lines) == 0 || key != m.inlinePreviewKey(key.file) {
		return 0
	}
	rows := 0
	for row, hit := range m.attachmentHits {
		if row < m.body.YOffset() && !hit.preview && hit.file == key.file {
			rows += len(preview.Lines)
		}
	}
	return rows
}

func (m *GoogleChat) appendChatAttachment(lines []string, file googlechat.Attachment, width, bubbleWidth int, own bool) []string {
	label := "📎 " + chatFilename(file)
	lines = m.appendChatFileRow(lines, ansi.Truncate(label, bubbleWidth, "…"), width, own, file, false)
	frame := m.inlinePreview(file)
	if len(frame.Lines) == 0 {
		return lines
	}
	p := frame.Placement
	if p.Protocol.OutOfBand() || p.Protocol.Uploaded() {
		p.Line = len(lines)
		m.inlineImages = append(m.inlineImages, chatImagePlacement{image: p, col: chatImageLeft(width, p.Cols, own)})
	}
	for _, row := range frame.Lines {
		if ansi.StringWidth(row) < p.Cols {
			row += strings.Repeat(" ", p.Cols-ansi.StringWidth(row))
		}
		lines = m.appendChatFileRow(lines, row, width, own, file, true)
	}
	return lines
}

func (m *GoogleChat) appendChatFileRow(lines []string, label string, width int, own bool, file googlechat.Attachment, preview bool) []string {
	length := ansi.StringWidth(label)
	left := chatImageLeft(width, length, own)
	m.attachmentHits[len(lines)] = chatFileHit{left: left, right: left + length, file: file, preview: preview}
	return append(lines, alignChatLine(label, width, own))
}

func chatImageLeft(width, cols int, own bool) int {
	if own {
		return max(0, width-cols)
	}
	return 0
}

func (m *GoogleChat) RefreshImageProtocol() {
	protocol := view.ActiveImageProtocol()
	if m.imageProtocol == protocol {
		return
	}
	m.imageProtocol = protocol
	m.resetInlinePreviews()
	atBottom := m.followingHistoryTail()
	keepSelectionEnd := m.selectedHistoryEndVisible()
	m.renderMessages()
	if atBottom {
		m.body.GotoBottom()
	}
	m.keepHistorySelectionVisible(keepSelectionEnd)
}

func (m *GoogleChat) VisibleImages() []ScreenImage {
	if m.disableImages || m.actionPrompt != nil || m.room == nil || m.emoji != nil || m.reactionPeople != nil || m.search != nil || m.exitDialog != nil {
		return nil
	}
	if dialog := m.attachmentDialog; dialog != nil {
		if !dialog.expanded || dialog.picker != nil || !m.chatImagePreviewAllowed(dialog.files[dialog.selected]) ||
			dialog.layout != m.expandedPreviewLayout() {
			return nil
		}
		x, y, _, rows := m.chatAttachmentPanel().Inner()
		if image, ok := screenImageAt(dialog.frame.Placement, 1, y, x, 0, rows-2); ok {
			return []ScreenImage{image}
		}
		return nil
	}
	if !m.conversationVisible() || (m.loading && !m.loadingSpaces) || m.err != nil {
		return nil
	}
	x, y, _, height := m.historyBodyRect()
	var images []ScreenImage
	for i, placement := range m.inlineImages {
		if image, ok := screenImageAt(placement.image, uint32(i+1), y, x+placement.col, m.body.YOffset(), height); ok {
			images = append(images, image)
		}
	}
	return images
}
