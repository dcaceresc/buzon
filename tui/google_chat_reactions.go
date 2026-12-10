package tui

import (
	"errors"
	"net/http"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func (m *GoogleChat) openChatReactionPicker() {
	if item, ok := m.selectedHistoryItem(); ok && item.key.message != "" && !m.reacting {
		m.openEmojiPicker()
		m.emoji.reactionMessage = item.key.message
	}
}

func (m *GoogleChat) addChatReaction(name, emoji string) tea.Cmd {
	if m.reacting || m.service == nil || m.room == nil {
		return nil
	}
	m.reacting = true
	ctx, room, original := m.ctx, m.room.Name, m.service
	authorize := !original.CanReact()
	m.reactionStatus = t("google_chat.reaction_adding")
	if authorize {
		m.reactionStatus = t("google_chat.reaction_authorize")
	}
	returnText := t("google_chat.return_to_app")
	return func() tea.Msg {
		service := original
		err := service.AddReaction(ctx, room, name, emoji)
		if errors.Is(err, googlechat.ErrScope) {
			next := *original
			err = next.AuthorizeReactions(ctx, returnText)
			if err == nil {
				service = &next
				err = service.AddReaction(ctx, room, name, emoji)
			}
		}
		alreadyExists := reactionAlreadyExists(err)
		var updated googlechat.Message
		if err == nil || alreadyExists {
			updated, _ = service.GetMessage(ctx, room, name)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.reacting = false
			if m.service != original {
				return nil
			}
			m.service = service
			if m.room == nil || m.room.Name != room {
				return nil
			}
			m.finishChatReaction(name, updated, err, alreadyExists)
			return nil
		}}
	}
}

func reactionAlreadyExists(err error) bool {
	var response *googlechat.ResponseError
	return errors.As(err, &response) && response.Status == http.StatusConflict && response.Code == "ALREADY_EXISTS"
}

func (m *GoogleChat) finishChatReaction(name string, updated googlechat.Message, err error, alreadyExists bool) {
	switch {
	case err != nil && !alreadyExists:
		m.reactionStatus = chatErrorDiagnostic(err) + t("google_chat.reaction_failed")
	case updated.Name != name:
		m.reactionStatus = t("google_chat.reaction_refresh")
	case alreadyExists:
		m.reactionStatus = t("google_chat.reaction_exists")
	default:
		m.reactionStatus = ""
	}
	if updated.Name == name {
		for i := range m.messages.Items {
			if m.messages.Items[i].Name == name {
				m.messages.Items[i].Reactions = updated.Reactions
				m.applyMessages(nil, false, false)
				break
			}
		}
	}
}
