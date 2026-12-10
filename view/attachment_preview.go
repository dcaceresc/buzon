package view

import (
	"bytes"
	"context"
	"io"
)

// AttachmentImage retains the original image payload so the viewer can
// redraw it at different sizes without fetching the attachment again.
type AttachmentImage struct {
	payload string
}

// ImageFrame contains rows for the TUI and the image's cell geometry.
// Native graphics leave blank rows or Kitty placeholders in the text.
type ImageFrame struct {
	Lines     []string
	Placement ImagePlacement
}

func LoadAttachmentImage(ctx context.Context, remoteURL string, download func(io.Writer, int64) error) (*AttachmentImage, error) {
	var payload string
	var err error
	if download != nil {
		var data bytes.Buffer
		if err := download(&data, maxRemoteImageBytes); err != nil {
			return nil, err
		}
		payload, err = remoteImagePayload(data.Bytes())
	} else {
		payload, err = fetchRemoteImage(ctx, remoteURL)
	}
	if err != nil {
		return nil, err
	}
	return &AttachmentImage{payload: payload}, nil
}

func (image *AttachmentImage) Render(protocol ImageProtocol, bounds ImageBounds) (ImageFrame, error) {
	if protocol == ImageProtocolNone {
		protocol = ImageProtocolHalfBlock
	}
	result, err := prepareImage(image.payload, protocol, bounds)
	if err != nil {
		return ImageFrame{}, err
	}
	return ImageFrame{Lines: result.textRows(), Placement: result.placement(0)}, nil
}
