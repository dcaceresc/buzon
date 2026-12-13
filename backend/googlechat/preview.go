package googlechat

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
)

const (
	scopeSpaceSettings = "https://www.googleapis.com/auth/chat.users.spacesettings"
	scopeCustomEmoji   = "https://www.googleapis.com/auth/chat.customemojis"
)

func PreviewEnabled() bool { return os.Getenv("BUZON_GOOGLE_CHAT_PREVIEW") == "1" }

type NotificationSettings struct {
	NotificationSetting string `json:"notificationSetting,omitempty"`
	MuteSetting         string `json:"muteSetting,omitempty"`
}

func (s *Service) NotificationSettings(ctx context.Context, space string) (NotificationSettings, error) {
	var settings NotificationSettings
	if !PreviewEnabled() || !spaceName.MatchString(space) {
		return settings, ErrRejected
	}
	if !s.hasScope(scopeSpaceSettings) {
		return settings, ErrScope
	}
	err := s.request(ctx, http.MethodGet, chatAPI+"users/me/"+space+"/spaceNotificationSetting", nil, &settings)
	return settings, err
}

func (s *Service) SetNotificationSettings(ctx context.Context, space string, settings NotificationSettings) error {
	if !PreviewEnabled() || !spaceName.MatchString(space) {
		return ErrRejected
	}
	mask := "notificationSetting"
	if settings.MuteSetting != "" {
		mask = "muteSetting"
	}
	return s.write(ctx, scopeSpaceSettings, http.MethodPatch, "users/me/"+space+"/spaceNotificationSetting?updateMask="+mask, settings, nil)
}

type CustomEmoji struct{ Name, UID, EmojiName string }

var customEmojiName = regexp.MustCompile(`^customEmojis/[A-Za-z0-9_-]+$`)
var customEmojiLabel = regexp.MustCompile(`^:[a-z0-9]+([-_][a-z0-9]+)*:$`)

func (s *Service) CustomEmojis(ctx context.Context, page string) (Page[CustomEmoji], error) {
	var response struct {
		CustomEmojis  []CustomEmoji
		NextPageToken string
	}
	if !PreviewEnabled() {
		return Page[CustomEmoji]{}, ErrRejected
	}
	if !s.hasScope(scopeCustomEmoji) {
		return Page[CustomEmoji]{}, ErrScope
	}
	err := s.get(ctx, "customEmojis", page, url.Values{}, &response)
	return Page[CustomEmoji]{Items: response.CustomEmojis, Next: response.NextPageToken}, err
}

func (s *Service) CreateCustomEmoji(ctx context.Context, name, filename string, image []byte) error {
	if !PreviewEnabled() || !customEmojiLabel.MatchString(name) || len(image) == 0 || len(image) >= 256<<10 {
		return ErrRejected
	}
	return s.write(ctx, scopeCustomEmoji, http.MethodPost, "customEmojis", map[string]any{"emojiName": name, "payload": map[string]any{"filename": filepath.Base(filename), "fileContent": image}}, nil)
}

func (s *Service) DeleteCustomEmoji(ctx context.Context, name string) error {
	if !PreviewEnabled() || !customEmojiName.MatchString(name) {
		return ErrRejected
	}
	return s.write(ctx, scopeCustomEmoji, http.MethodDelete, name, nil, nil)
}

func (s *Service) CanManageCustomEmojis() bool {
	return PreviewEnabled() && s.hasScope(scopeCustomEmoji)
}
func (s *Service) CanManageSpaceNotifications() bool {
	return PreviewEnabled() && s.hasScope(scopeSpaceSettings)
}
