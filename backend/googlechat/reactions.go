package googlechat

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// ReactionUsers lists the users who added the selected emoji to a message.
func (s *Service) ReactionUsers(ctx context.Context, space, message string, emoji ReactionEmoji) ([]User, error) {
	if !validMessageName(space, message) {
		return nil, ErrRejected
	}
	if !s.Connected() {
		return nil, ErrAccess
	}
	query := url.Values{}
	switch {
	case emoji.Unicode != "":
		query.Set("filter", "emoji.unicode = "+strconv.Quote(emoji.Unicode))
	case emoji.CustomEmoji.UID != "":
		query.Set("filter", "emoji.custom_emoji.uid = "+strconv.Quote(emoji.CustomEmoji.UID))
	case emoji.CustomEmoji.EmojiName == "":
		return nil, ErrRejected
	}

	var users []User
	seenUsers := make(map[string]bool)
	pages := make(map[string]bool)
	for page := ""; !pages[page]; {
		pages[page] = true
		var response struct {
			Reactions []struct {
				User  User
				Emoji ReactionEmoji
			}
			NextPageToken string
		}
		if err := s.get(ctx, message+"/reactions", page, query, &response); err != nil {
			return nil, err
		}
		for _, reaction := range response.Reactions {
			if !sameReactionEmoji(emoji, reaction.Emoji) {
				continue
			}
			user := reaction.User
			if user.Name != "" {
				if seenUsers[user.Name] {
					continue
				}
				seenUsers[user.Name] = true
			}
			users = append(users, user)
		}
		if response.NextPageToken == "" {
			break
		}
		page = response.NextPageToken
	}
	s.fillReactionProfiles(ctx, space, users)
	return users, nil
}

func sameReactionEmoji(selected, emoji ReactionEmoji) bool {
	switch {
	case selected.Unicode != "":
		return strings.ReplaceAll(selected.Unicode, "\uFE0F", "") == strings.ReplaceAll(emoji.Unicode, "\uFE0F", "")
	case selected.CustomEmoji.UID != "" && emoji.CustomEmoji.UID != "":
		return selected.CustomEmoji.UID == emoji.CustomEmoji.UID
	default:
		return selected.CustomEmoji.EmojiName != "" && selected.CustomEmoji.EmojiName == emoji.CustomEmoji.EmojiName
	}
}

// Reaction responses can omit profile details that are available through the
// same account's space memberships. Keep the original user if lookup fails.
func (s *Service) fillReactionProfiles(ctx context.Context, space string, users []User) {
	missing := make(map[string]int)
	for i, user := range users {
		if user.Name != "" && user.DisplayName == "" && user.Email == "" {
			missing[user.Name] = i
		}
	}
	pages := make(map[string]bool)
	for page := ""; len(missing) != 0 && !pages[page]; {
		pages[page] = true
		var response struct {
			Memberships   []struct{ Member User }
			NextPageToken string
		}
		if err := s.get(ctx, space+"/members", page, nil, &response); err != nil {
			return
		}
		for _, membership := range response.Memberships {
			member := membership.Member
			if i, ok := missing[member.Name]; ok && (member.DisplayName != "" || member.Email != "") {
				users[i] = member
				delete(missing, member.Name)
			}
		}
		if response.NextPageToken == "" {
			return
		}
		page = response.NextPageToken
	}
}
