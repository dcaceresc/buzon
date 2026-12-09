package view

import (
	"net/http"
	"testing"
)

func TestHerdrKittyProbeEnablesEmbeddedAndRemoteEmailImages(t *testing.T) {
	useImageTerminal(t, map[string]string{"TERM_PROGRAM": "herdr", "TERM": "xterm-256color"})
	previous := herdrKitty.Swap(false)
	t.Cleanup(func() { herdrKitty.Store(previous) })
	if HerdrKittyQuery() == "" || ActiveImageProtocol() != ImageProtocolNone {
		t.Fatal("a Herdr pane should be probed before selecting Kitty")
	}
	if ConfirmHerdrKitty(1, "OK") || ConfirmHerdrKitty(herdrKittyQueryID, "ENOTSUP") ||
		ActiveImageProtocol() != ImageProtocolNone {
		t.Fatal("a failure or an unrelated reply must not enable Kitty")
	}
	if !ConfirmHerdrKitty(herdrKittyQueryID, "OK") || ActiveImageProtocol() != ImageProtocolKitty {
		t.Fatal("a positive response should enable Kitty in Herdr")
	}
	if ConfirmHerdrKitty(herdrKittyQueryID, "OK") {
		t.Fatal("only the first response should trigger a redraw")
	}
	png := mustBase64(t, onePixelPNG)
	useRemoteImageServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
	}))
	t.Setenv("TERM", "xterm-256color")
	body := `<p><img src="data:image/png;base64,` + onePixelPNG + `" alt="embedded"></p><p><img src="http://images.example/herdr-preview.png" alt="remote"></p>`
	_, placements := renderRemote(t, body, RenderOptions{})
	if len(placements) != 2 {
		t.Fatalf("got %d images, want embedded and remote", len(placements))
	}
	for _, p := range placements {
		if p.Protocol != ImageProtocolKitty {
			t.Fatalf("unexpected email image protocol %v", p.Protocol)
		}
	}
}
