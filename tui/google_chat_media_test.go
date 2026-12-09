package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/view"
)

func TestChatGIFImportKeepsDraftAndCleansOnlyTemporaryFiles(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(90, 24)
	room := "spaces/one"
	m.room = &googlechat.Space{Name: room}
	m.beginCompose()
	m.editor.SetValue("Hello")
	local := filepath.Join(t.TempDir(), "local.pdf")
	if err := os.WriteFile(local, []byte("local file"), 0600); err != nil {
		t.Fatal(err)
	}
	m.drafts[room] = chatDraft{files: []string{local}, requestID: "old"}
	m.selectChatFile()
	m.Handle(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	dialog := m.attachmentDialog
	if dialog == nil || dialog.urlInput == nil {
		t.Fatal("the second attachment source should open a URL input")
	}
	dialog.urlInput.SetValue("https://example.test/picture.gif")
	failed := m.importChatGIF(dialog, func(context.Context, string) ([]byte, error) { return nil, view.ErrGIF })
	m.Handle(failed())
	if dialog.status == "" || m.attachmentDialog != dialog || len(m.drafts[room].files) != 1 {
		t.Fatal("a failed download changed the draft or dismissed the URL input")
	}

	data := chatTestGIF(t)
	attach := m.importChatGIF(dialog, func(_ context.Context, url string) ([]byte, error) {
		if url != "https://example.test/picture.gif" {
			t.Fatalf("unexpected URL %q", url)
		}
		return data, nil
	})
	m.Handle(attach())
	draft := m.drafts[room]
	if m.attachmentDialog != nil || m.editor.Value() != "Hello" || len(draft.files) != 2 || draft.requestID != "" {
		t.Fatal("attaching a GIF should preserve the editor and append to the draft")
	}
	path := draft.files[1]
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("temporary GIF differs from download: %v", err)
	}
	m.removeChatFile()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("removed GIF still exists: %v", err)
	}
	m.Close()
	if _, err := os.Stat(local); err != nil {
		t.Fatalf("local attachment was removed: %v", err)
	}
}

func TestChatGIFPreviewAnimatesInSixelFallbackAndStopsOnClose(t *testing.T) {
	data := chatTestGIF(t)
	image, err := view.LoadAttachmentImage(t.Context(), "", func(w io.Writer, _ int64) error {
		_, err := w.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(80, 24)
	m.imageProtocol = view.ImageProtocolSixel
	m.room = &googlechat.Space{Name: "spaces/one"}
	dialog := &chatAttachmentDialog{
		expanded: true, image: image,
		files: []googlechat.Attachment{{ContentType: "image/gif"}},
	}
	m.attachmentDialog = dialog
	tick := m.Handle(m.renderExpandedPreview(dialog)())
	if tick == nil || dialog.animation == nil || dialog.layout.protocol != view.ImageProtocolHalfBlock {
		t.Fatal("expected an animated preview using the half-block renderer")
	}
	first := strings.Join(dialog.frame.Lines, "")
	render := m.Handle(tick())
	if render == nil {
		t.Fatal("a GIF timer should queue the next frame")
	}
	tick = m.Handle(render())
	if dialog.animationStep != 1 || strings.Join(dialog.frame.Lines, "") == first || tick == nil {
		t.Fatal("the second frame should change the preview and schedule another frame")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd := m.Handle(tick()); cmd != nil || m.attachmentDialog != nil {
		t.Fatal("a pending GIF timer should stop after the dialog closes")
	}
}

func TestChatGIFCanBeRetriedAfterSendFailure(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	room := "spaces/one"
	m.room = &googlechat.Space{Name: room}
	path, stopCleanup, err := stageChatGIF(t.Context(), chatTestGIF(t))
	if err != nil {
		t.Fatal(err)
	}
	if !stopCleanup() {
		t.Fatal("staged file was unexpectedly cancelled")
	}
	m.importedGIFs = map[string]struct{}{path: {}}
	draft := chatDraft{files: []string{path}, requestID: "retry-id"}
	uploads := []googlechat.AttachmentDataRef{{AttachmentUploadToken: "uploaded"}}
	m.finishChatSend(room, draft, uploads, googlechat.Message{}, googlechat.ErrNetwork)
	saved := m.drafts[room]
	if len(saved.uploads) != 1 || saved.requestID != "retry-id" {
		t.Fatal("retry should preserve the previous upload and request ID")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the failed send removed the imported GIF: %v", err)
	}
	m.finishChatSend(room, saved, uploads, googlechat.Message{}, nil)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the successful send did not remove the temporary GIF: %v", err)
	}
}

func TestChatShowsReactionSummariesAndReplacesRemovedReactions(t *testing.T) {
	var message googlechat.Message
	if err := json.Unmarshal([]byte(`{"name":"spaces/one/messages/1","text":"Hello","emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":3},{"emoji":{"customEmoji":{"emojiName":":test:"}},"reactionCount":1}]}`), &message); err != nil {
		t.Fatal(err)
	}
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(90, 24)
	m.applyMessages([]googlechat.Message{message}, false, true)
	if got := ansi.Strip(m.body.View()); !strings.Contains(got, "👍 3 · :test: 1") {
		t.Fatalf("reaction summary missing from %q", got)
	}
	message.Reactions = nil
	m.applyMessages([]googlechat.Message{message}, false, false)
	if got := ansi.Strip(m.body.View()); strings.Contains(got, "👍") || strings.Contains(got, ":test:") {
		t.Fatalf("stale reactions remain in %q", got)
	}
}

func chatTestGIF(t *testing.T) []byte {
	t.Helper()
	palette := color.Palette{color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}}
	first := image.NewPaletted(image.Rect(0, 0, 4, 4), palette)
	second := image.NewPaletted(first.Bounds(), palette)
	for i := range second.Pix {
		second.Pix[i] = 1
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
