package view

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"strings"
	"testing"
)

func TestAttachmentPreviewRendersDownloadedPixels(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(onePixelPNG)
	if err != nil {
		t.Fatal(err)
	}
	source, err := LoadAttachmentImage(t.Context(), "", func(w io.Writer, limit int64) error {
		if limit != maxRemoteImageBytes {
			t.Fatalf("download limit = %d, want %d", limit, maxRemoteImageBytes)
		}
		_, err := w.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := source.Render(ImageProtocolNone, ImageBounds{MaxCols: 5, MaxRows: 2})
	if err != nil || !strings.ContainsAny(strings.Join(preview.Lines, ""), "▀▄█") {
		t.Fatalf("preview = %q, error = %v", preview.Lines, err)
	}
}

func TestAttachmentPreviewDecodesGIF(t *testing.T) {
	var data bytes.Buffer
	pixel := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.RGBA{R: 255, A: 255}})
	if err := gif.Encode(&data, pixel, nil); err != nil {
		t.Fatal(err)
	}
	source, err := LoadAttachmentImage(t.Context(), "", func(w io.Writer, limit int64) error {
		_, err := w.Write(data.Bytes())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := source.Render(ImageProtocolNone, ImageBounds{MaxCols: 5, MaxRows: 2})
	if err != nil || !strings.ContainsAny(strings.Join(preview.Lines, ""), "▀▄█") {
		t.Fatalf("GIF preview = %q, error = %v", preview.Lines, err)
	}
}

func TestAttachmentPreviewReusesOriginalForNativeEnlargement(t *testing.T) {
	useImageTerminal(t, nil)
	var data bytes.Buffer
	raster := image.NewNRGBA(image.Rect(0, 0, 480, 240))
	for y := range 240 {
		for x := range 480 {
			raster.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), A: 255})
		}
	}
	if err := png.Encode(&data, raster); err != nil {
		t.Fatal(err)
	}
	downloads := 0
	source, err := LoadAttachmentImage(t.Context(), "", func(w io.Writer, _ int64) error {
		downloads++
		_, err := w.Write(data.Bytes())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, protocol := range []ImageProtocol{ImageProtocolKitty, ImageProtocolSixel} {
		t.Run(protocol.String(), func(t *testing.T) {
			small, err := source.Render(protocol, ImageBounds{MaxCols: 12, MaxRows: 5})
			if err != nil {
				t.Fatal(err)
			}
			large, err := source.Render(protocol, ImageBounds{MaxCols: 62, MaxRows: 24})
			if err != nil {
				t.Fatal(err)
			}
			if large.Placement.Protocol != protocol || large.Placement.PixelW != 480 || large.Placement.PixelH != 240 ||
				small.Placement.PixelW >= large.Placement.PixelW || large.Placement.Encoded == "" {
				t.Fatalf("enlarged image did not retain the source resolution (%dx%d, thumbnail %dx%d)",
					large.Placement.PixelW, large.Placement.PixelH, small.Placement.PixelW, small.Placement.PixelH)
			}
			for _, row := range large.Lines {
				if row != "" {
					t.Fatal("native graphics should be drawn outside Bubble Tea's text")
				}
			}
		})
	}
	if downloads != 1 {
		t.Fatalf("enlarging the image downloaded it %d times", downloads)
	}
}
