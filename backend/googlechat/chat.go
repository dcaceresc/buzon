// Package googlechat reads conversations and sends text through the Google Chat REST API.
package googlechat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dcaceresc/buzon/config"

	"golang.org/x/oauth2"
)

var (
	ErrClient      = errors.New("invalid or missing Google Chat desktop client")
	ErrStore       = errors.New("Google Chat keyring unavailable")
	ErrAccess      = errors.New("Google Chat access denied")
	ErrScope       = errors.New("Google Chat permission not granted")
	ErrAppConfig   = errors.New("Google Chat app or API not configured")
	ErrRejected    = errors.New("Google Chat rejected the request")
	ErrQuota       = errors.New("Google Chat quota exceeded")
	ErrNetwork     = errors.New("Google Chat request failed")
	ErrMessageSize = errors.New("Google Chat message exceeds the size limit")
	spaceName      = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+$`)
	errorCode      = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)
)

const (
	keyringService       = "buzon-google-chat"
	scopeEmail           = "https://www.googleapis.com/auth/userinfo.email"
	scopeSpaces          = "https://www.googleapis.com/auth/chat.spaces.readonly"
	scopeMessages        = "https://www.googleapis.com/auth/chat.messages.readonly"
	scopeMembers         = "https://www.googleapis.com/auth/chat.memberships.readonly"
	scopeSend            = "https://www.googleapis.com/auth/chat.messages.create"
	scopeManageReactions = "https://www.googleapis.com/auth/chat.messages.reactions"
	scopeReact           = "https://www.googleapis.com/auth/chat.messages.reactions.create"
	chatAPI              = "https://chat.googleapis.com/v1/"
	userInfoAPI          = "https://openidconnect.googleapis.com/v1/userinfo"
)

type Service struct {
	config  oauth2.Config
	client  *http.Client
	scopes  []string
	path    string
	self    string
	account Account
}

type savedGrant struct {
	RefreshToken string  `json:"refresh_token"`
	Scope        string  `json:"scope"`
	Profile      Account `json:"profile,omitempty"`
}

// ResponseError exposes provider codes while keeping the provider's free-form
// message out of the terminal.
type ResponseError struct {
	Kind       error
	Status     int
	Code       string
	RetryAfter time.Duration
}

func (e *ResponseError) Unwrap() error { return e.Kind }

func (e *ResponseError) Error() string {
	return e.Kind.Error() + " (" + e.Diagnostic() + ")"
}

func (e *ResponseError) Diagnostic() string {
	if e.Code == "" {
		return fmt.Sprintf("HTTP %d", e.Status)
	}
	return fmt.Sprintf("HTTP %d · %s", e.Status, e.Code)
}

type Space struct {
	Name                string
	DisplayName         string
	SpaceType           string
	SpaceThreadingState string
	LastActiveTime      time.Time
	Peer                User `json:"-"`
}

type User struct {
	Name        string
	DisplayName string
	Email       string
}

type Message struct {
	Name           string
	Text           string
	CreateTime     time.Time
	LastUpdateTime time.Time
	DeleteTime     time.Time
	FormattedText  string
	Thread         Thread
	ThreadedReply  bool   `json:"threadReply,omitempty"`
	QuotedMessage  *Quote `json:"quotedMessageMetadata"`
	Sender         User
	LocalAuthor    bool              `json:"-"`
	Attachments    []Attachment      `json:"attachment,omitempty"`
	AttachedGIFs   []AttachedGIF     `json:"attachedGifs,omitempty"`
	Reactions      []ReactionSummary `json:"emojiReactionSummaries,omitempty"`
}

type ReactionSummary struct {
	Emoji         ReactionEmoji
	ReactionCount int
}

type ReactionEmoji struct {
	Unicode     string
	CustomEmoji struct{ UID, EmojiName string }
}

type AttachedGIF struct {
	URI string `json:"uri"`
}

type Page[T any] struct {
	Items []T
	Next  string
}

func ClientPath() string {
	if path := os.Getenv("BUZON_GOOGLE_CHAT_CLIENT"); path != "" {
		return path
	}
	// A source checkout can carry its own ignored desktop OAuth JSON.
	local := filepath.Join("auth", "google-chat-client.json")
	if info, err := os.Stat(local); err == nil && info.Mode().IsRegular() {
		if module, err := os.ReadFile("go.mod"); err == nil &&
			strings.TrimSpace(strings.SplitN(string(module), "\n", 2)[0]) == "module github.com/dcaceresc/buzon" {
			return local
		}
	}
	dir, err := config.GetConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "google-chat-client.json")
}

func openClient(path string) (*Service, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ErrClient
	}
	var file struct {
		Installed struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		}
	}
	if json.Unmarshal(data, &file) != nil || file.Installed.ID == "" || file.Installed.Secret == "" {
		return nil, ErrClient
	}
	s := &Service{path: path, config: oauth2.Config{
		ClientID:     file.Installed.ID,
		ClientSecret: file.Installed.Secret,
		Scopes:       []string{"openid", scopeEmail, scopeManageMessages, scopeManageSpaces, scopeManageMembers, scopeDeleteSpace, scopeReadState, scopeSections, scopeAvailability},
		Endpoint: oauth2.Endpoint{
			AuthURL:   "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:  "https://oauth2.googleapis.com/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}}
	if PreviewEnabled() {
		s.config.Scopes = append(s.config.Scopes, scopeSpaceSettings, scopeCustomEmoji)
	}
	return s, nil
}

func (s *Service) Connected() bool { return s.client != nil }

func (s *Service) ClientFile() string { return s.path }

// CurrentUser identifies the signed-in account without comparing display names.
func (s *Service) CurrentUser(ctx context.Context) string {
	if s.account.Subject != "" {
		return "users/" + s.account.Subject
	}
	if s.self != "" {
		return s.self
	}
	var identity struct{ Sub string }
	if err := s.request(ctx, http.MethodGet, userInfoAPI, nil, &identity); err == nil && identity.Sub != "" {
		s.self = "users/" + identity.Sub
	}
	return s.self
}

func (s *Service) NeedsAuthorization() bool {
	if !s.Connected() {
		return true
	}
	for _, scope := range s.config.Scopes {
		if scope == scopeEmail {
			continue // Existing authorized accounts can keep their current grant.
		}
		if scope == scopeReact && s.CanReact() {
			continue
		}
		if !slices.Contains(s.scopes, scope) {
			return true
		}
	}
	return false
}

func (s *Service) hasScope(scope string) bool {
	return s.Connected() && slices.Contains(s.scopes, scope)
}

func (s *Service) CanSend() bool {
	return s.Connected() && (s.hasScope(scopeSend) || s.hasScope(scopeManageMessages))
}

func (s *Service) CanReact() bool {
	return s.Connected() && hasReactionScope(s.scopes)
}

func hasReactionScope(scopes []string) bool {
	for _, scope := range []string{scopeReact, scopeManageReactions, scopeManageMessages} {
		if slices.Contains(scopes, scope) {
			return true
		}
	}
	return false
}

func oauthContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 15 * time.Second})
}

func (s *Service) setToken(ctx context.Context, token *oauth2.Token) {
	// The transport needs to refresh throughout this view's lifetime.
	s.client = s.config.Client(oauthContext(ctx), token)
	s.client.Timeout = 20 * time.Second
	s.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
}

func (s *Service) Spaces(ctx context.Context, page string) (Page[Space], error) {
	var data struct {
		Spaces        []Space
		NextPageToken string
	}
	if err := s.get(ctx, "spaces", page, nil, &data); err != nil {
		return Page[Space]{}, err
	}
	s.identifyDirectMessages(ctx, data.Spaces)
	return Page[Space]{Items: data.Spaces, Next: data.NextPageToken}, nil
}

// Direct messages don't have a display name. Resolve the other member using
// the signed-in user's Google ID so that an outgoing message can't label the DM.
func (s *Service) identifyDirectMessages(ctx context.Context, spaces []Space) {
	var direct []*Space
	for i := range spaces {
		if spaces[i].SpaceType == "DIRECT_MESSAGE" && spaceName.MatchString(spaces[i].Name) {
			direct = append(direct, &spaces[i])
		}
	}
	if len(direct) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	self := s.CurrentUser(ctx)
	if self == "" {
		// Existing read-only grants may lack OpenID or membership access.
		return
	}

	var group sync.WaitGroup
	slots := make(chan struct{}, 4)
	for _, space := range direct {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			if ctx.Err() == nil {
				space.Peer = s.otherMember(ctx, space.Name, self)
			}
		})
	}
	group.Wait()
}

func (s *Service) otherMember(ctx context.Context, space, self string) User {
	var page string
	for {
		var data struct {
			Memberships   []struct{ Member User }
			NextPageToken string
		}
		if err := s.get(ctx, space+"/members", page, nil, &data); err != nil {
			return User{}
		}
		for _, membership := range data.Memberships {
			member := membership.Member
			if member.Name != "" && member.Name != self {
				return member
			}
		}
		if data.NextPageToken == "" || data.NextPageToken == page {
			return User{}
		}
		page = data.NextPageToken
	}
}

func (s *Service) Messages(ctx context.Context, space, page string) (Page[Message], error) {
	return s.listMessages(ctx, space, page, url.Values{"orderBy": {"createTime desc"}})
}

func (s *Service) GetMessage(ctx context.Context, space, name string) (Message, error) {
	var message Message
	if !validMessageName(space, name) {
		return message, ErrNetwork
	}
	err := s.request(ctx, http.MethodGet, chatAPI+name, nil, &message)
	return message, err
}

func validMessageName(space, name string) bool {
	id, ok := strings.CutPrefix(name, space+"/messages/")
	return spaceName.MatchString(space) && ok && id != "" && id != "." && id != ".." &&
		url.PathEscape(id) == id && !strings.ContainsAny(id, "/?#%")
}

func (s *Service) AddReaction(ctx context.Context, space, name, emoji string) error {
	if !validMessageName(space, name) || strings.TrimSpace(emoji) == "" {
		return ErrRejected
	}
	if !s.CanReact() {
		return ErrScope
	}
	body, err := json.Marshal(map[string]map[string]string{"emoji": {"unicode": emoji}})
	if err != nil {
		return err
	}
	return s.request(ctx, http.MethodPost, chatAPI+name+"/reactions", body, &struct{}{})
}

func (s *Service) listMessages(ctx context.Context, space, page string, query url.Values) (Page[Message], error) {
	if !spaceName.MatchString(space) {
		return Page[Message]{}, ErrNetwork
	}
	var data struct {
		Messages      []Message
		NextPageToken string
	}
	err := s.get(ctx, space+"/messages", page, query, &data)
	return Page[Message]{Items: data.Messages, Next: data.NextPageToken}, err
}

// SendMessage posts a message in the selected conversation. The caller
// supplies a stable request ID when retrying the same message.
type Thread struct {
	Name string `json:"name"`
}
type Quote struct {
	Name           string    `json:"name"`
	LastUpdateTime time.Time `json:"lastUpdateTime"`
	Type           string    `json:"quoteType,omitempty"`
	Snapshot       *struct {
		Text   string
		Sender string
	} `json:"quotedMessageSnapshot,omitempty"`
}
type MessageDestination struct {
	Thread string
	Quote  *Quote
}

func (s *Service) SendMessage(ctx context.Context, space, text, requestID string, refs ...AttachmentDataRef) (Message, error) {
	return s.SendTo(ctx, space, text, requestID, MessageDestination{}, refs...)
}
func (s *Service) SendTo(ctx context.Context, space, text, requestID string, destination MessageDestination, refs ...AttachmentDataRef) (Message, error) {
	if !spaceName.MatchString(space) || (strings.TrimSpace(text) == "" && len(refs) == 0 && destination.Quote == nil) || requestID == "" {
		return Message{}, ErrNetwork
	}
	type uploadedAttachment struct {
		Data AttachmentDataRef `json:"attachmentDataRef"`
	}
	attachments := make([]uploadedAttachment, 0, len(refs))
	for _, ref := range refs {
		if ref.AttachmentUploadToken == "" {
			return Message{}, ErrAttachment
		}
		attachments = append(attachments, uploadedAttachment{Data: ref})
	}
	var thread *Thread
	if destination.Thread != "" {
		if !threadName.MatchString(destination.Thread) || !strings.HasPrefix(destination.Thread, space+"/threads/") {
			return Message{}, ErrRejected
		}
		thread = &Thread{Name: destination.Thread}
	}
	if destination.Quote != nil && (MessageSpace(destination.Quote.Name) == "" || destination.Quote.LastUpdateTime.IsZero()) {
		return Message{}, ErrRejected
	}
	body, err := json.Marshal(struct {
		Thread      *Thread              `json:"thread,omitempty"`
		Quote       *Quote               `json:"quotedMessageMetadata,omitempty"`
		Text        string               `json:"text,omitempty"`
		Attachments []uploadedAttachment `json:"attachment,omitempty"`
	}{Thread: thread, Quote: destination.Quote, Text: text, Attachments: attachments})
	if err != nil {
		return Message{}, ErrNetwork
	}
	if len(body) > 32000 {
		return Message{}, ErrMessageSize
	}
	var message Message
	query := url.Values{"requestId": {requestID}}
	if thread != nil {
		query.Set("messageReplyOption", "REPLY_MESSAGE_OR_FAIL")
	}
	err = s.request(ctx, http.MethodPost, chatAPI+space+"/messages?"+query.Encode(), body, &message)
	return message, err
}

func (s *Service) get(ctx context.Context, path, page string, query url.Values, result any) error {
	if query == nil {
		query = make(url.Values)
	}
	query.Set("pageSize", "20")
	if page != "" {
		query.Set("pageToken", page)
	}
	return s.request(ctx, http.MethodGet, chatAPI+path+"?"+query.Encode(), nil, result)
}

func (s *Service) request(ctx context.Context, method, target string, body []byte, result any) error {
	if !s.Connected() {
		return ErrAccess
	}
	request, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return ErrNetwork
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.client.Do(request)
	if err != nil {
		var tokenErr *oauth2.RetrieveError
		if errors.As(err, &tokenErr) && (tokenErr.ErrorCode == "invalid_grant" || tokenErr.ErrorCode == "invalid_client") {
			return ErrAccess
		}
		return ErrNetwork
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		failure := parseResponseError(resp.StatusCode, resp.Body)
		failure.RetryAfter = retryAfter(resp.Header.Get("Retry-After"), time.Now())
		return failure
	}
	if result != nil && json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(result) != nil {
		return ErrNetwork
	}
	return nil
}

func parseResponseError(status int, body io.Reader) *ResponseError {
	var data struct {
		Error struct {
			Status, Message string
			Details         []struct {
				Type   string `json:"@type"`
				Reason string
			}
		}
	}
	_ = json.NewDecoder(io.LimitReader(body, 64<<10)).Decode(&data)
	failure := &ResponseError{Status: status, Kind: ErrNetwork}
	if errorCode.MatchString(data.Error.Status) {
		failure.Code = data.Error.Status
	}
	switch {
	case status == http.StatusTooManyRequests:
		failure.Kind = ErrQuota
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		failure.Kind = ErrAccess
	case status >= 400 && status < 500 && status != http.StatusRequestTimeout:
		failure.Kind = ErrRejected
	}
	if status == http.StatusNotFound && strings.HasPrefix(strings.ToLower(data.Error.Message), "google chat app not found") {
		failure.Kind = ErrAppConfig
	}
	for _, detail := range data.Error.Details {
		if detail.Type != "type.googleapis.com/google.rpc.ErrorInfo" || !errorCode.MatchString(detail.Reason) {
			continue
		}
		failure.Code = detail.Reason
		switch detail.Reason {
		case "ACCESS_TOKEN_SCOPE_INSUFFICIENT":
			failure.Kind = ErrScope
		case "SERVICE_DISABLED", "CHAT_APP_NOT_CONFIGURED", "CHAT_APP_NOT_FOUND":
			failure.Kind = ErrAppConfig
		}
		break
	}
	return failure
}

func retryAfter(value string, now time.Time) time.Duration {
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if until, err := http.ParseTime(value); err == nil && until.After(now) {
		return until.Sub(now)
	}
	return 0
}
