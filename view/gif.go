package view

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"net/http"
	"net/url"
	"time"

	"github.com/dcaceresc/buzon/clib"
)

var (
	ErrGIFURL = errors.New("a public HTTPS URL is required")
	ErrGIF    = errors.New("the response is not a GIF")
)

// DownloadGIF fetches the original bytes for an explicit attachment import.
func DownloadGIF(ctx context.Context, rawURL string) ([]byte, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || !validRemoteImageURL(parsed) || parsed.Scheme != "https" {
		return nil, ErrGIFURL
	}
	client := *remoteImageClient
	checkRedirect := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return ErrGIFURL
		}
		return checkRedirect(req, via)
	}
	data, err := downloadRemoteImage(ctx, &client, rawURL, "image/gif")
	if err != nil {
		return nil, err
	}
	size, frames := inspectGIF(data)
	if frames == 0 {
		return nil, ErrGIF
	}
	if size.X > maxRemoteImageSide || size.Y > maxRemoteImageSide || int64(size.X)*int64(size.Y) > clib.MaxDecodePixels {
		return nil, ErrRemoteImageTooLarge
	}
	if _, err := gif.Decode(bytes.NewReader(data)); err != nil {
		return nil, ErrGIF
	}
	return data, nil
}

// inspectGIF counts image descriptors without allocating decoded frames.
// Sub-block lengths let us skip LZW data and metadata without reading pixels.
func inspectGIF(data []byte) (image.Point, int) {
	if len(data) < 13 || (string(data[:6]) != "GIF89a" && string(data[:6]) != "GIF87a") {
		return image.Point{}, 0
	}
	canvas := image.Pt(gifWord(data[6:]), gifWord(data[8:]))
	if canvas.X == 0 || canvas.Y == 0 {
		return image.Point{}, 0
	}
	offset, frames := 13+gifColorTableSize(data[10]), 0
	for offset < len(data) {
		switch data[offset] {
		case 0x3b:
			return canvas, frames
		case 0x21:
			offset += 2 // introducer and extension label
		case 0x2c:
			if len(data)-offset < 10 {
				return image.Point{}, 0
			}
			x, y := gifWord(data[offset+1:]), gifWord(data[offset+3:])
			w, h := gifWord(data[offset+5:]), gifWord(data[offset+7:])
			if w == 0 || h == 0 || x+w > canvas.X || y+h > canvas.Y {
				return image.Point{}, 0
			}
			offset += 11 + gifColorTableSize(data[offset+9]) // descriptor, palette and LZW code size
			frames++
		default:
			return image.Point{}, 0
		}
		terminated := false
		for offset < len(data) {
			size := int(data[offset])
			offset++
			if size == 0 {
				terminated = true
				break
			}
			offset += size
		}
		if !terminated {
			return image.Point{}, 0
		}
	}
	return image.Point{}, 0
}

func gifWord(data []byte) int { return int(binary.LittleEndian.Uint16(data)) }

func gifColorTableSize(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}
	return 3 << (1 + (flags & 7))
}

type gifFrame struct {
	image *image.NRGBA
	hash  [sha256.Size]byte
	delay time.Duration
}

// GIFAnimation holds a bounded sequence of immutable composited frames.
type GIFAnimation struct {
	frames []gifFrame
	loops  int
}

// Animation returns nil for still images, malformed GIFs and images beyond
// the animation budget. They can use the normal still-image rendering path.
func (attachment *AttachmentImage) Animation() *GIFAnimation {
	data, err := decodeBase64Payload(attachment.payload)
	if err != nil {
		return nil
	}
	size, count := inspectGIF(data)
	if count < 2 || count > 240 || size.X > 1024 || size.Y > 1024 ||
		int64(size.X)*int64(size.Y)*int64(count) > 12_000_000 {
		return nil
	}
	decoded, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return composeGIF(decoded, size)
}

func composeGIF(decoded *gif.GIF, size image.Point) *GIFAnimation {
	bounds := image.Rectangle{Max: size}
	canvas := image.NewNRGBA(bounds)
	var background color.Color = color.Transparent
	if palette, ok := decoded.Config.ColorModel.(color.Palette); ok && int(decoded.BackgroundIndex) < len(palette) {
		background = palette[decoded.BackgroundIndex]
	}
	for _, c := range decoded.Image[0].Palette {
		if _, _, _, alpha := c.RGBA(); alpha == 0 {
			background = color.Transparent
			break
		}
	}
	fill := image.NewUniform(background)
	draw.Draw(canvas, bounds, fill, image.Point{}, draw.Src)
	result := &GIFAnimation{frames: make([]gifFrame, 0, len(decoded.Image)), loops: decoded.LoopCount}
	for i, frame := range decoded.Image {
		disposal := decoded.Disposal[i]
		var previous []byte
		if disposal == gif.DisposalPrevious {
			previous = bytes.Clone(canvas.Pix)
		}
		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		composited := image.NewNRGBA(bounds)
		copy(composited.Pix, canvas.Pix)
		hash := sha256.New()
		var dimensions [8]byte
		binary.BigEndian.PutUint32(dimensions[:4], uint32(size.X))
		binary.BigEndian.PutUint32(dimensions[4:], uint32(size.Y))
		hash.Write(dimensions[:])
		hash.Write(composited.Pix)
		var digest [sha256.Size]byte
		hash.Sum(digest[:0])
		result.frames = append(result.frames, gifFrame{composited, digest,
			max(time.Second/12, time.Duration(decoded.Delay[i])*10*time.Millisecond)})
		switch disposal {
		case gif.DisposalPrevious:
			copy(canvas.Pix, previous)
		case gif.DisposalBackground:
			draw.Draw(canvas, frame.Bounds(), fill, image.Point{}, draw.Src)
		}
	}
	return result
}

func (animation *GIFAnimation) Render(step int, protocol ImageProtocol, bounds ImageBounds) (ImageFrame, error) {
	frame := animation.frames[step%len(animation.frames)]
	rendered, err := prepareDecodedImage(frame.hash, frame.image, protocol, bounds)
	if err != nil {
		return ImageFrame{}, err
	}
	return ImageFrame{Lines: rendered.textRows(), Placement: rendered.placement(0)}, nil
}

// NextDelay is zero after the final frame of a finite animation.
func (animation *GIFAnimation) NextDelay(step int) time.Duration {
	if animation.loops != 0 && (step+1)/len(animation.frames) >= max(1, animation.loops+1) {
		return 0
	}
	return animation.frames[step%len(animation.frames)].delay
}
