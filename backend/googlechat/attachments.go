package googlechat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const MaxAttachmentBytes = 200 << 20

var ErrAttachment = errors.New("invalid Google Chat attachment")
var ErrAttachmentSize = errors.New("Google Chat attachment exceeds the size limit")

type Attachment struct {
	ContentName       string
	ContentType       string
	ThumbnailURI      string
	AttachmentDataRef AttachmentDataRef
	DriveDataRef      struct {
		DriveFileID string `json:"driveFileId"`
	}
}

type AttachmentDataRef struct {
	ResourceName          string `json:"resourceName,omitempty"`
	AttachmentUploadToken string `json:"attachmentUploadToken,omitempty"`
}

func (a Attachment) OpenDrive() error {
	if a.DriveDataRef.DriveFileID == "" {
		return ErrAttachment
	}
	query := url.Values{"id": {a.DriveDataRef.DriveFileID}}
	return openBrowser("https://drive.google.com/open?" + query.Encode())
}

func (s *Service) DownloadAttachment(ctx context.Context, a Attachment, dst io.Writer, limit int64) error {
	resource := a.AttachmentDataRef.ResourceName
	if resource == "" {
		return ErrAttachment
	}
	for part := range strings.SplitSeq(resource, "/") {
		if part == "" || part == "." || part == ".." {
			return ErrAttachment
		}
	}
	target := url.URL{Scheme: "https", Host: "chat.googleapis.com", Path: "/v1/media/" + resource, RawQuery: "alt=media"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return ErrAttachment
	}
	resp, err := s.doMedia(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.ContentLength > limit {
		return ErrAttachmentSize
	}
	if _, err := io.Copy(dst, io.LimitReader(resp.Body, limit)); err != nil {
		return err
	}
	if n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, 1)); n > 0 {
		return ErrAttachmentSize
	} else {
		return err
	}
}

func (s *Service) UploadAttachment(ctx context.Context, space, path string) (AttachmentDataRef, error) {
	var uploaded struct{ AttachmentDataRef AttachmentDataRef }
	if !spaceName.MatchString(space) {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	// Reject devices and named pipes before opening a user-selected path.
	stat, err := os.Stat(path)
	if err != nil || !stat.Mode().IsRegular() {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	file, err := os.Open(path)
	if err != nil {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	defer file.Close()
	stat, err = file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	if stat.Size() > MaxAttachmentBytes {
		return uploaded.AttachmentDataRef, ErrAttachmentSize
	}
	filename := filepath.Base(path)
	var prefix bytes.Buffer
	form := multipart.NewWriter(&prefix)
	metadata, err := form.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/json; charset=UTF-8"}})
	if err != nil {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	if err := json.NewEncoder(metadata).Encode(map[string]string{"filename": filename}); err != nil {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	if _, err := form.CreatePart(textproto.MIMEHeader{"Content-Type": {contentType}}); err != nil {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	suffix := "\r\n--" + form.Boundary() + "--\r\n"
	body := io.MultiReader(&prefix, io.LimitReader(file, stat.Size()), strings.NewReader(suffix))
	target := "https://chat.googleapis.com/upload/v1/" + space + "/attachments:upload?uploadType=multipart"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, body)
	if err != nil {
		return uploaded.AttachmentDataRef, ErrAttachment
	}
	req.Header.Set("Content-Type", "multipart/related; boundary="+form.Boundary())
	req.ContentLength = int64(prefix.Len()+len(suffix)) + stat.Size()
	resp, err := s.doMedia(req)
	if err != nil {
		return uploaded.AttachmentDataRef, err
	}
	defer resp.Body.Close()
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&uploaded) != nil || uploaded.AttachmentDataRef.AttachmentUploadToken == "" {
		return AttachmentDataRef{}, ErrNetwork
	}
	return uploaded.AttachmentDataRef, nil
}

func (s *Service) doMedia(req *http.Request) (*http.Response, error) {
	client := *s.client
	client.Timeout = 0 // Streaming transfers have a deadline set by the caller.
	resp, err := client.Do(req)
	if err != nil {
		return nil, ErrNetwork
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		defer resp.Body.Close()
		failure := parseResponseError(resp.StatusCode, resp.Body)
		failure.RetryAfter = retryAfter(resp.Header.Get("Retry-After"), time.Now())
		return nil, failure
	}
	return resp, nil
}
