package view

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"testing"
	"time"
)

func testGIFData(t *testing.T) []byte {
	t.Helper()
	palette := color.Palette{color.Transparent, color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}}
	first := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	first.SetColorIndex(0, 0, 1)
	second := image.NewPaletted(image.Rect(1, 1, 2, 2), palette)
	second.SetColorIndex(1, 1, 2)
	var data bytes.Buffer
	if err := gif.EncodeAll(&data, &gif.GIF{
		Image: []*image.Paletted{first, second}, Delay: []int{1, 20}, LoopCount: -1,
		Disposal: []byte{gif.DisposalBackground, gif.DisposalNone},
	}); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestGIFAnimationCompositesFramesAndStopsAfterLastFrame(t *testing.T) {
	data := testGIFData(t)
	attachment, err := LoadAttachmentImage(t.Context(), "", func(w io.Writer, _ int64) error {
		_, err := w.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	animation := attachment.Animation()
	if animation == nil || len(animation.frames) != 2 {
		t.Fatal("expected two animation frames")
	}
	if first, second := animation.frames[0].image, animation.frames[1].image; first.NRGBAAt(0, 0).R != 255 ||
		second.NRGBAAt(0, 0).A != 0 || second.NRGBAAt(1, 1).B != 255 {
		t.Fatal("frames did not honor the position and background disposal")
	}
	if animation.NextDelay(0) != time.Second/12 || animation.NextDelay(1) != 0 {
		t.Fatal("expected a capped frame rate and one playback")
	}
	for _, protocol := range []ImageProtocol{ImageProtocolKitty, ImageProtocolHalfBlock} {
		a, err := animation.Render(0, protocol, ImageBounds{MaxCols: 5, MaxRows: 5})
		if err != nil {
			t.Fatal(err)
		}
		b, err := animation.Render(1, protocol, ImageBounds{MaxCols: 5, MaxRows: 5})
		if err != nil || reflect.DeepEqual(a, b) {
			t.Fatalf("%s did not render distinct frames: %v", protocol, err)
		}
	}
}

func TestDownloadGIFValidatesFileSizeAndRedirectTargets(t *testing.T) {
	data := testGIFData(t)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/gif":
			_, _ = w.Write(data)
		case "/page":
			_, _ = io.WriteString(w, "<html>not an image</html>")
		case "/large":
			_, _ = w.Write(make([]byte, maxRemoteImageBytes+1))
		case "/private":
			http.Redirect(w, r, "https://127.0.0.1/secret", http.StatusFound)
		case "/insecure":
			http.Redirect(w, r, "http://images.example/gif", http.StatusFound)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	t.Cleanup(server.Close)
	var dialed []string
	client := testRemoteImageClient(t, server, func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "images.example" {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		}
		if ip, err := netip.ParseAddr(host); err == nil {
			return []netip.Addr{ip}, nil
		}
		return nil, &net.DNSError{Name: host}
	}, &dialed)
	tls := server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	tls.ServerName = "127.0.0.1"
	client.Transport.(*http.Transport).TLSClientConfig = tls
	old := remoteImageClient
	remoteImageClient = client
	t.Cleanup(func() { remoteImageClient = old })
	got, err := DownloadGIF(t.Context(), "https://images.example/gif")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("GIF bytes changed: %v", err)
	}
	for _, tc := range []struct {
		path string
		err  error
	}{{"/page", ErrGIF}, {"/large", ErrRemoteImageTooLarge}, {"/private", nil}, {"/insecure", ErrGIFURL}} {
		t.Run(tc.path, func(t *testing.T) {
			if _, err := DownloadGIF(t.Context(), "https://images.example"+tc.path); err == nil ||
				(tc.err != nil && !errors.Is(err, tc.err)) {
				t.Fatalf("unexpected result %v, want %v", err, tc.err)
			}
		})
	}
}
