package googlechat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	scopeManageMessages = "https://www.googleapis.com/auth/chat.messages"
	scopeManageSpaces   = "https://www.googleapis.com/auth/chat.spaces"
	scopeManageMembers  = "https://www.googleapis.com/auth/chat.memberships"
	scopeDeleteSpace    = "https://www.googleapis.com/auth/chat.delete"
	scopeReadState      = "https://www.googleapis.com/auth/chat.users.readstate"
	scopeSections       = "https://www.googleapis.com/auth/chat.users.sections"
	scopeAvailability   = "https://www.googleapis.com/auth/chat.users.availability"
)

var (
	ErrChatParticipant   = errors.New("invalid Google Chat participant")
	ErrGroupParticipants = errors.New("Google Chat requires between 2 and 49 other participants")
	ErrNoOwnReaction     = errors.New("no matching reaction by the linked Google Chat user")
	threadName           = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+/threads/[A-Za-z0-9_.-]+$`)
	memberName           = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+/members/[A-Za-z0-9_-]+$`)
	pinName              = regexp.MustCompile(`^spaces/[A-Za-z0-9_-]+/messagePins/[A-Za-z0-9_.-]+$`)
)

func (s *Service) write(ctx context.Context, scope, method, path string, payload, result any) error {
	if !s.Connected() {
		return ErrAccess
	}
	if !s.hasScope(scope) {
		return ErrScope
	}
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			return ErrRejected
		}
	}
	return s.request(ctx, method, chatAPI+path, body, result)
}

type Membership struct {
	Name   string
	Member User
	Role   string
}

func (s *Service) SetupConversation(ctx context.Context, kind, title string, users []string, requestID string) (Space, error) {
	var space Space
	title = strings.TrimSpace(title)
	members := make([]Membership, 0, len(users))
	seen := make(map[string]bool, len(users))
	for _, user := range users {
		user = strings.TrimSpace(user)
		key := strings.ToLower(user)
		if user == "" || seen[key] || (kind == "GROUP_CHAT" && strings.EqualFold(user, s.account.Email)) {
			continue
		}
		address, err := mail.ParseAddress(user)
		if err != nil || address.Address != user || !strings.Contains(user, "@") || strings.ContainsAny(user, " /\\?#%\r\n\t") {
			return space, ErrChatParticipant
		}
		seen[key] = true
		members = append(members, Membership{Member: User{Name: "users/" + user}})
	}
	switch kind {
	case "DIRECT_MESSAGE":
		if len(members) != 1 {
			return space, ErrChatParticipant
		}
	case "GROUP_CHAT":
		if len(members) < 2 || len(members) > 49 {
			return space, ErrGroupParticipants
		}
	case "SPACE":
		if title == "" {
			return space, ErrRejected
		}
	default:
		return space, ErrRejected
	}
	payload := struct {
		Space struct {
			SpaceType   string `json:"spaceType"`
			DisplayName string `json:"displayName,omitempty"`
		} `json:"space"`
		Memberships []map[string]any `json:"memberships,omitempty"`
		RequestID   string           `json:"requestId"`
	}{RequestID: requestID}
	payload.Space.SpaceType = kind
	if kind == "SPACE" {
		payload.Space.DisplayName = title
	}
	for _, member := range members {
		payload.Memberships = append(payload.Memberships, map[string]any{"member": map[string]string{"name": member.Member.Name, "type": "HUMAN"}})
	}
	err := s.write(ctx, scopeManageSpaces, http.MethodPost, "spaces:setup", payload, &space)
	return space, err
}

func (s *Service) Members(ctx context.Context, space, page string) (Page[Membership], error) {
	var response struct {
		Memberships   []Membership
		NextPageToken string
	}
	if !spaceName.MatchString(space) {
		return Page[Membership]{}, ErrRejected
	}
	err := s.get(ctx, space+"/members", page, url.Values{}, &response)
	return Page[Membership]{Items: response.Memberships, Next: response.NextPageToken}, err
}

func (s *Service) Invite(ctx context.Context, space, email string) error {
	email = strings.TrimSpace(email)
	if !spaceName.MatchString(space) || !strings.Contains(email, "@") || strings.ContainsAny(email, " /\\?#\r\n\t") {
		return ErrRejected
	}
	return s.write(ctx, scopeManageMembers, http.MethodPost, space+"/members", map[string]any{"member": map[string]string{"name": "users/" + email, "type": "HUMAN"}}, nil)
}

func (s *Service) RemoveMember(ctx context.Context, space, name string) error {
	if !spaceName.MatchString(space) || !memberName.MatchString(name) || !strings.HasPrefix(name, space+"/members/") {
		return ErrRejected
	}
	return s.write(ctx, scopeManageMembers, http.MethodDelete, name, nil, nil)
}

func (s *Service) SetMemberRole(ctx context.Context, space, name, role string) error {
	if !spaceName.MatchString(space) || !memberName.MatchString(name) || !strings.HasPrefix(name, space+"/members/") || (role != "ROLE_MEMBER" && role != "ROLE_MANAGER") {
		return ErrRejected
	}
	return s.write(ctx, scopeManageMembers, http.MethodPatch, name+"?updateMask=role", map[string]string{"role": role}, nil)
}

func (s *Service) RenameSpace(ctx context.Context, space, title string) error {
	title = strings.TrimSpace(title)
	if !spaceName.MatchString(space) || title == "" {
		return ErrRejected
	}
	return s.write(ctx, scopeManageSpaces, http.MethodPatch, space+"?updateMask=displayName", map[string]string{"displayName": title}, nil)
}

func (s *Service) DeleteSpace(ctx context.Context, space string) error {
	if !spaceName.MatchString(space) {
		return ErrRejected
	}
	return s.write(ctx, scopeDeleteSpace, http.MethodDelete, space, nil, nil)
}

func (s *Service) EditMessage(ctx context.Context, space, name, body string) (Message, error) {
	var message Message
	if !validMessageName(space, name) || strings.TrimSpace(body) == "" {
		return message, ErrRejected
	}
	if len(body) > 32000 {
		return message, ErrMessageSize
	}
	err := s.write(ctx, scopeManageMessages, http.MethodPatch, name+"?updateMask=text", map[string]string{"text": body}, &message)
	return message, err
}

func (s *Service) DeleteMessage(ctx context.Context, space, name string) error {
	if !validMessageName(space, name) {
		return ErrRejected
	}
	return s.write(ctx, scopeManageMessages, http.MethodDelete, name, nil, nil)
}

type MessagePin struct {
	Name    string
	Message string
}

func (s *Service) Pins(ctx context.Context, space, page string) (Page[MessagePin], error) {
	var response struct {
		MessagePins   []MessagePin
		NextPageToken string
	}
	if !spaceName.MatchString(space) {
		return Page[MessagePin]{}, ErrRejected
	}
	err := s.get(ctx, space+"/messagePins", page, url.Values{}, &response)
	return Page[MessagePin]{Items: response.MessagePins, Next: response.NextPageToken}, err
}

func (s *Service) Pin(ctx context.Context, space, name string) error {
	if !validMessageName(space, name) {
		return ErrRejected
	}
	return s.write(ctx, scopeManageSpaces, http.MethodPost, space+"/messagePins", map[string]string{"message": name}, nil)
}
func (s *Service) Unpin(ctx context.Context, space, name string) error {
	if !spaceName.MatchString(space) || !pinName.MatchString(name) || !strings.HasPrefix(name, space+"/messagePins/") {
		return ErrRejected
	}
	return s.write(ctx, scopeManageSpaces, http.MethodDelete, name, nil, nil)
}

func (s *Service) RemoveOwnReaction(ctx context.Context, space, message string, emoji ReactionEmoji) error {
	if !validMessageName(space, message) || (emoji.Unicode == "" && emoji.CustomEmoji.UID == "" && emoji.CustomEmoji.EmojiName == "") {
		return ErrRejected
	}
	if !s.Connected() {
		return ErrAccess
	}
	scope := scopeManageMessages
	if s.hasScope(scopeManageReactions) {
		scope = scopeManageReactions
	}
	if !s.hasScope(scope) {
		return ErrScope
	}
	self := s.CurrentUser(ctx)
	if self == "" {
		return ErrAccess
	}
	query := url.Values{"filter": {"user.name = " + strconv.Quote(self)}}
	pages := map[string]bool{}
	for page := ""; !pages[page]; {
		pages[page] = true
		var response struct {
			Reactions []struct {
				Name  string
				User  User
				Emoji ReactionEmoji
			}
			NextPageToken string
		}
		if err := s.get(ctx, message+"/reactions", page, query, &response); err != nil {
			return err
		}
		for _, reaction := range response.Reactions {
			if reaction.User.Name != self || !sameReactionEmoji(emoji, reaction.Emoji) {
				continue
			}
			parent := message + "/reactions/"
			id, ok := strings.CutPrefix(reaction.Name, parent)
			if !ok || id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\%?#") {
				continue
			}
			return s.write(ctx, scope, http.MethodDelete, parent+url.PathEscape(id), nil, nil)
		}
		page = response.NextPageToken
		if page == "" {
			break
		}
	}
	return ErrNoOwnReaction
}

type ReadState struct {
	LastReadTime time.Time `json:"lastReadTime"`
}

func readStatePath(space, thread string) string {
	if !spaceName.MatchString(space) {
		return ""
	}
	if thread == "" {
		return "users/me/" + space + "/spaceReadState"
	}
	if !threadName.MatchString(thread) || !strings.HasPrefix(thread, space+"/threads/") {
		return ""
	}
	return "users/me/" + thread + "/threadReadState"
}

func (s *Service) CanSyncReadState() bool { return s.hasScope(scopeReadState) }

func (s *Service) ReadState(ctx context.Context, space, thread string) (ReadState, error) {
	var state ReadState
	path := readStatePath(space, thread)
	if path == "" {
		return state, ErrRejected
	}
	if !s.CanSyncReadState() {
		return state, ErrScope
	}
	err := s.request(ctx, http.MethodGet, chatAPI+path, nil, &state)
	return state, err
}

func (s *Service) SetReadState(ctx context.Context, space, thread string, at time.Time) error {
	path := readStatePath(space, thread)
	if path == "" || at.IsZero() {
		return ErrRejected
	}
	return s.write(ctx, scopeReadState, http.MethodPatch, path+"?updateMask=lastReadTime", ReadState{LastReadTime: at}, nil)
}

func (s *Service) ThreadMessages(ctx context.Context, space, thread, page string) (Page[Message], error) {
	if readStatePath(space, thread) == "" || thread == "" {
		return Page[Message]{}, ErrRejected
	}
	var response struct {
		Messages      []Message
		NextPageToken string
	}
	query := url.Values{"filter": {"thread.name = " + thread}, "orderBy": {"DESC"}}
	err := s.get(ctx, space+"/messages", page, query, &response)
	return Page[Message]{Items: response.Messages, Next: response.NextPageToken}, err
}

func (s *Service) CanManageMessages() bool { return s.hasScope(scopeManageMessages) }
func (s *Service) CanManageMembers() bool  { return s.hasScope(scopeManageMembers) }
func (s *Service) CanReadMembers() bool    { return s.CanManageMembers() || s.hasScope(scopeMembers) }
func (s *Service) CanManageSpaces() bool   { return s.hasScope(scopeManageSpaces) }
func (s *Service) CanDeleteSpaces() bool   { return s.hasScope(scopeDeleteSpace) }
func (s *Service) CanRemoveReaction() bool {
	return s.CanManageMessages() || s.hasScope(scopeManageReactions)
}

func (s *Service) CanManageSections() bool     { return s.hasScope(scopeSections) }
func (s *Service) CanManageAvailability() bool { return s.hasScope(scopeAvailability) }
