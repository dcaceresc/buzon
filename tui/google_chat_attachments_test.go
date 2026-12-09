package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/view"
)

func TestChatPreviewFollowsImageSettings(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	received := googlechat.Attachment{
		ContentType:       "image/png",
		AttachmentDataRef: googlechat.AttachmentDataRef{ResourceName: "example"},
	}
	remote := googlechat.Attachment{ContentType: "image/png", ThumbnailURI: "https://example.com/preview.png"}
	for _, tc := range []struct {
		name                     string
		disable, autoRemote      bool
		wantReceived, wantRemote bool
	}{
		{"images disabled", true, true, false, false},
		{"only chat uploads", false, false, true, false},
		{"including remote thumbnails", false, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m.SetImagePreferences(tc.disable, tc.autoRemote)
			if m.chatImagePreviewAllowed(received) != tc.wantReceived || m.chatImagePreviewAllowed(remote) != tc.wantRemote {
				t.Fatal("the preview did not honor image settings")
			}
		})
	}
}

func TestChatComposerPicksAndRemovesAttachment(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.service = &googlechat.Service{}
	m.beginCompose()

	for range 3 {
		m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	}
	if m.composeFocus != chatAttachButton {
		t.Fatal("Tab should reach the attachment button after Send and Emojis")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.OpenAttachmentDialog() {
		t.Fatal("Enter should open the file picker")
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "receipt.pdf")
	if err := os.WriteFile(name, []byte("receipt"), 0600); err != nil {
		t.Fatal(err)
	}
	m.setChatFilePicker(NewFilePicker(dir))
	pick := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if pick == nil {
		t.Fatal("the file picker should select the file")
	}
	m.Handle(pick())
	if m.OpenAttachmentDialog() || !strings.Contains(ansi.Strip(m.View().Content), "receipt.pdf") {
		t.Fatal("the selected file should appear in the composer")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyDelete})
	if len(m.drafts[m.room.Name].files) != 0 {
		t.Fatal("Delete should remove the selected file from the draft")
	}
}

func TestChatHistoryAttachmentCanBeOpenedWithMouse(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.spaces.Items = []googlechat.Space{*m.room}
	m.service = &googlechat.Service{}
	m.resizeHistory()

	file := googlechat.Attachment{ContentName: "capture.png", ContentType: "image/png",
		AttachmentDataRef: googlechat.AttachmentDataRef{ResourceName: "example"}}
	m.applyMessages([]googlechat.Message{{Text: "Esta es la captura", CreateTime: time.Now(), Attachments: []googlechat.Attachment{file}, LocalAuthor: true}}, false, true)
	panel := m.historyPanel()
	x, y, width, _ := panel.Inner()
	cmd := m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: m.width - panel.Width + x + width - 1, Y: y + 2})
	if cmd == nil || !m.OpenAttachmentDialog() || m.attachmentDialog.files[0] != file {
		t.Fatal("clicking the right-aligned attachment should open its preview")
	}
}

func TestChatShowsImageAndGIFInHistory(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.service = &googlechat.Service{}
	m.resizeHistory()

	var message googlechat.Message
	if err := json.Unmarshal([]byte(`{
		"attachment":[{"contentName":"captura.PNG","contentType":"application/octet-stream","attachmentDataRef":{"resourceName":"capture"}}],
		"attachedGifs":[{"uri":"https://example.com/reaction.gif"}]
	}`), &message); err != nil {
		t.Fatal(err)
	}
	m.applyMessages([]googlechat.Message{message}, false, true)
	history := ansi.Strip(m.View().Content)
	if !strings.Contains(history, "captura.PNG") || !strings.Contains(history, "GIF") || strings.Contains(history, "[Message without text]") {
		t.Fatalf("media-only message rendered incorrectly: %q", history)
	}
	if got := m.receivedChatFiles(); len(got) != 2 {
		t.Fatalf("received files = %v, want the uploaded image and GIF", got)
	}

	files := chatMessageFiles(message)
	if !m.chatImagePreviewAllowed(files[0]) || m.chatImagePreviewAllowed(files[1]) {
		t.Fatal("uploaded image should be allowed while the remote GIF stays gated")
	}
	if m.LoadVisiblePreviews() == nil || m.LoadVisiblePreviews() != nil {
		t.Fatal("schedule one preview at a time for visible media")
	}

	m.SetImagePreferences(false, true)
	if !m.chatImagePreviewAllowed(files[1]) || m.LoadVisiblePreviews() == nil {
		t.Fatal("enabling remote images should allow a GIF preview")
	}
	state := m.inlinePreviews
	m.applyInlinePreview(state, m.inlinePreviewKey(files[0]), view.ImageFrame{Lines: []string{"▀"}, Placement: view.ImagePlacement{Cols: 1, Rows: 1}})
	m.applyInlinePreview(state, m.inlinePreviewKey(files[1]), view.ImageFrame{Lines: []string{"▄"}, Placement: view.ImagePlacement{Cols: 1, Rows: 1}})
	history = ansi.Strip(m.View().Content)
	if !strings.Contains(history, "▀") || !strings.Contains(history, "▄") {
		t.Fatal("both previews should be drawn directly in the message history")
	}
	m.SetImagePreferences(true, true)
	history = ansi.Strip(m.View().Content)
	if strings.ContainsAny(history, "▀▄") || m.LoadVisiblePreviews() != nil {
		t.Fatal("disabling images should hide previews and stop fetching them")
	}
}

func TestChatHistoryKeyboardSelectsWholeMessages(t *testing.T) {
	for _, width := range []int{26, 96} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m := NewGoogleChat()
			defer m.Close()
			m.Resize(width, 24)
			m.room = &googlechat.Space{Name: "spaces/test"}
			m.service = &googlechat.Service{}
			m.beginCompose()

			first := googlechat.Attachment{ContentName: "first.png", ContentType: "image/png",
				AttachmentDataRef: googlechat.AttachmentDataRef{ResourceName: "first"}}
			last := first
			last.ContentName = "last.png"
			last.AttachmentDataRef.ResourceName = "last"
			m.applyMessages([]googlechat.Message{
				{Name: "attachment-only", Sender: googlechat.User{DisplayName: "Ana"}, Attachments: []googlechat.Attachment{first}},
				{Name: "text-and-images", Sender: googlechat.User{DisplayName: "Rita"}, Text: strings.Repeat("wrap ", 16), Attachments: []googlechat.Attachment{first, last}},
			}, false, true)

			m.Handle(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
			item, ok := m.selectedHistoryItem()
			if m.composeFocus != chatHistoryFocus || !ok || item.key.message != "text-and-images" || len(item.files) != 2 {
				t.Fatalf("Shift+Tab did not select the latest message: %+v", item)
			}
			if len(m.historyItems) != 2 {
				t.Fatal("the history should contain one selectable item per message")
			}
			assertSelectedChatRows(t, m, item)
			m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
			if !m.OpenAttachmentDialog() || len(m.attachmentDialog.files) != 2 {
				t.Fatal("Enter on a message with two images should choose from its images")
			}
			m.Handle(tea.KeyPressMsg{Code: tea.KeyDown})
			if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !m.attachmentDialog.expanded || m.attachmentDialog.files[m.attachmentDialog.selected] != last {
				t.Fatal("the message attachment picker should open the selected image")
			}
			m.Handle(tea.KeyPressMsg{Code: tea.KeyEscape})
			m.Handle(tea.KeyPressMsg{Code: tea.KeyUp})
			item, ok = m.selectedHistoryItem()
			if !ok || item.key.message != "attachment-only" || item.end-item.first != 2 {
				t.Fatalf("the sender and image label should form a single selection: %+v", item)
			}
			assertSelectedChatRows(t, m, item)
			offset := m.body.YOffset()
			if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !m.attachmentDialog.expanded || m.attachmentDialog.files[0] != first {
				t.Fatal("Enter should open the message's only image")
			}
			m.Handle(tea.KeyPressMsg{Code: tea.KeyEscape})
			if item, ok := m.selectedHistoryItem(); m.OpenAttachmentDialog() || !ok || item.key.message != "attachment-only" || m.body.YOffset() != offset {
				t.Fatal("Escape should return to the same message and scroll position")
			}
			m.Handle(tea.KeyPressMsg{Code: 'a', Mod: tea.ModAlt})
			if !m.OpenAttachmentDialog() || len(m.attachmentDialog.files) != 3 {
				t.Fatal("Alt+A should list attachments from all messages")
			}
		})
	}
}

func assertSelectedChatRows(t *testing.T, m *GoogleChat, item chatHistoryItem) {
	t.Helper()
	_, _, width, _ := m.historyPanel().Inner()
	top := m.body.YOffset()
	background := ansi.Style{}.BackgroundColor(ui.SelectionBg).String()
	count := 0
	for i, line := range m.renderHistoryLines(width) {
		selected := top+i >= item.first && top+i < item.end
		if strings.Contains(line, background) != selected {
			t.Fatalf("wrong selection style on row %d", top+i)
		}
		if selected {
			count++
		}
	}
	if count < 2 {
		t.Fatal("the selection should cover multiple visible lines of the message")
	}
}

func TestChatHistorySelectionSurvivesPreviewMessagesAndResize(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(68, 24)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.service = &googlechat.Service{}
	m.beginCompose()

	file := googlechat.Attachment{ContentName: "capture.png", ContentType: "image/png",
		AttachmentDataRef: googlechat.AttachmentDataRef{ResourceName: "capture"}}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m.applyMessages([]googlechat.Message{{Name: "selected", CreateTime: start, Attachments: []googlechat.Attachment{file}}}, false, true)
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m.LoadVisiblePreviews()
	m.applyInlinePreview(m.inlinePreviews, m.inlinePreviewKey(file), view.ImageFrame{Lines: []string{"▀", "▀"}, Placement: view.ImagePlacement{Cols: 1, Rows: 2}})
	m.applyMessages([]googlechat.Message{{Name: "older", CreateTime: start.Add(-time.Minute), Text: strings.Repeat("text ", 90)}}, true, false)
	m.applyMessages([]googlechat.Message{{Name: "new", CreateTime: start.Add(time.Minute), Text: strings.Repeat("text ", 90)}}, false, false)
	if m.body.AtBottom() {
		t.Fatal("a new message should not pull the selected history to the newest message")
	}
	m.Resize(36, 19)
	got, ok := m.selectedHistoryItem()
	if !ok || got.key.message != "selected" || len(got.files) != 1 || got.files[0] != file {
		t.Fatalf("history reflow changed the selected image: %+v", got)
	}
	if top := m.body.YOffset(); got.end <= top || got.first >= top+m.body.Height() {
		t.Fatal("the selected image scrolled out of sight")
	}
}

func TestChatPlacesNativeImagesInHistoryAndViewer(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.SetEmailAccounts([]config.Account{{Email: "user@example.test"}})
	m.Resize(90, 30)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.spaces.Items = []googlechat.Space{*m.room}
	m.service = &googlechat.Service{}
	m.imageProtocol = view.ImageProtocolKitty
	m.resizeHistory()
	file := googlechat.Attachment{ContentType: "image/png", AttachmentDataRef: googlechat.AttachmentDataRef{ResourceName: "capture"}}
	m.applyMessages([]googlechat.Message{{LocalAuthor: true, CreateTime: time.Now(), Attachments: []googlechat.Attachment{file}}}, false, true)
	m.LoadVisiblePreviews()
	frame := view.ImageFrame{Lines: []string{"", ""}, Placement: view.ImagePlacement{Cols: 4, Rows: 2, PixelW: 32, PixelH: 32, ID: 11, Encoded: "upload", Protocol: view.ImageProtocolKitty}}
	m.applyInlinePreview(m.inlinePreviews, m.inlinePreviewKey(file), frame)
	x, y, w, _ := m.historyPanel().Inner()
	images := m.VisibleImages()
	if len(images) != 1 || images[0].Col != m.listPanel().Width+x+w-4 || images[0].Row != y+m.accountBarRows()+2 || images[0].SrcH != 32 {
		t.Fatalf("misplaced history image: %+v", images)
	}
	_, _, panelWidth, _ := m.historyPanel().Inner()
	before := m.renderHistoryLines(panelWidth)
	m.focusCompose(chatHistoryFocus)
	after := m.renderHistoryLines(panelWidth)
	if before[1] == after[1] || before[2] != after[2] || before[3] != after[3] {
		t.Fatal("selecting the attachment should highlight its label without repainting the image cells")
	}
	m.showChatAttachments()
	if len(m.VisibleImages()) != 0 {
		t.Fatal("the attachment list covers the history graphics")
	}
	m.attachmentDialog.expanded = true
	m.attachmentDialog.layout = m.expandedPreviewLayout()
	m.attachmentDialog.frame = frame
	x, y, _, _ = m.chatAttachmentPanel().Inner()
	images = m.VisibleImages()
	if len(images) != 1 || images[0].Col != x || images[0].Row != y {
		t.Fatalf("misplaced enlarged image: %+v", images)
	}
	m.Resize(76, 23)
	if len(m.VisibleImages()) != 0 {
		t.Fatal("stale images must be removed while the resized view is rendered")
	}
}
