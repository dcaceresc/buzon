package googlechat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadAndSendChatAttachmentWithoutText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "capture.png")
	if err := os.WriteFile(path, []byte("capture bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "chat.googleapis.com" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		if calls == 1 {
			if r.URL.Path != "/upload/v1/spaces/test/attachments:upload" || r.URL.Query().Get("uploadType") != "multipart" {
				t.Fatalf("unexpected upload URL %s", r.URL)
			}
			kind, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || kind != "multipart/related" || r.ContentLength <= 0 {
				t.Fatalf("unexpected upload headers %v", r.Header)
			}
			form := multipart.NewReader(r.Body, params["boundary"])
			metadata, err := form.NextPart()
			if err != nil {
				t.Fatal(err)
			}
			var info map[string]string
			if err := json.NewDecoder(metadata).Decode(&info); err != nil || info["filename"] != "capture.png" {
				t.Fatalf("upload metadata: %v, %v", info, err)
			}
			part, err := form.NextPart()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(part)
			if err != nil || string(data) != "capture bytes" || part.Header.Get("Content-Type") != "image/png" {
				t.Fatalf("incorrect file part: %q, %v, %v", data, part.Header, err)
			}
			if _, err := form.NextPart(); err != io.EOF {
				t.Fatalf("incorrect end of multipart upload: %v", err)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"attachmentDataRef":{"attachmentUploadToken":"upload-token"}}`))}, nil
		}
		if r.URL.Path != "/v1/spaces/test/messages" || r.URL.Query().Get("requestId") != "same-id" {
			t.Fatalf("unexpected create URL %s", r.URL)
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != `{"attachment":[{"attachmentDataRef":{"attachmentUploadToken":"upload-token"}}]}` {
			t.Fatalf("message body: %s, %v", data, err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"attachment":[{"contentName":"capture.png","contentType":"image/png","attachmentDataRef":{"resourceName":"test/file"}}]}`))}, nil
	})}}
	ctx := context.Background()
	ref, err := service.UploadAttachment(ctx, "spaces/test", path)
	if err != nil {
		t.Fatal(err)
	}
	message, err := service.SendMessage(ctx, "spaces/test", "", "same-id", ref)
	if err != nil || len(message.Attachments) != 1 || message.Attachments[0].ContentName != "capture.png" {
		t.Fatalf("message = %+v, err = %v", message, err)
	}
}

func TestDownloadChatAttachmentLimitsBytesAndKeepsGoogleHost(t *testing.T) {
	const resource = "spaces/test/attachments/signed+file=1"
	service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Scheme != "https" || r.URL.Host != "chat.googleapis.com" ||
			r.URL.Path != "/v1/media/"+resource || r.URL.Query().Get("alt") != "media" {
			t.Fatalf("unexpected download request %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: 200, ContentLength: -1, Body: io.NopCloser(strings.NewReader("hello"))}, nil
	})}}
	attachment := Attachment{AttachmentDataRef: AttachmentDataRef{ResourceName: resource}}
	var dst strings.Builder
	if err := service.DownloadAttachment(t.Context(), attachment, &dst, 5); err != nil || dst.String() != "hello" {
		t.Fatalf("download = %q, %v", dst.String(), err)
	}
	dst.Reset()
	if err := service.DownloadAttachment(t.Context(), attachment, &dst, 4); !errors.Is(err, ErrAttachmentSize) || dst.String() != "hell" {
		t.Fatalf("limited download = %q, %v", dst.String(), err)
	}
	attachment.AttachmentDataRef.ResourceName = "../outside"
	if err := service.DownloadAttachment(t.Context(), attachment, &dst, 5); !errors.Is(err, ErrAttachment) {
		t.Fatalf("invalid resource: %v", err)
	}
}
