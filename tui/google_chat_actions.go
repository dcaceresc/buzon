package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	overlay "github.com/floatpane/bubble-overlay"
	"github.com/google/uuid"
)

type chatActionPrompt struct {
	title, hint string
	input       *textinput.Model
	editor      *textarea.Model
	submit      func(string) tea.Cmd
}

func (m *GoogleChat) promptAction(label, placeholder, value string, submit func(string) tea.Cmd) tea.Cmd {
	input := textinput.New()
	input.Placeholder = placeholder
	input.SetStyles(ThemedTextInputStyles())
	input.SetValue(value)
	input.CursorEnd()
	m.actionPrompt = &chatActionPrompt{title: label, input: &input, submit: submit}
	return m.actionPrompt.input.Focus()
}

func (m *GoogleChat) confirmAction(title string, submit func() tea.Cmd) tea.Cmd {
	m.actionPrompt = &chatActionPrompt{title: title, hint: t("google_chat.confirm_action"), submit: func(string) tea.Cmd { return submit() }}
	return nil
}

func (m *GoogleChat) handleActionPrompt(msg tea.Msg) tea.Cmd {
	p := m.actionPrompt
	if k, ok := msg.(tea.KeyPressMsg); ok {
		if k.String() == cancelKey() || k.String() == "esc" {
			m.actionPrompt = nil
			return nil
		}
		if p.editor != nil {
			if k.String() == "ctrl+s" && strings.TrimSpace(p.editor.Value()) != "" {
				m.actionPrompt = nil
				return p.submit(p.editor.Value())
			}
		} else if p.input == nil {
			switch k.String() {
			case "y", "Y":
				m.actionPrompt = nil
				return p.submit("")
			case "n", "N":
				m.actionPrompt = nil
			}
			return nil
		}
		if p.input != nil && k.String() == keyEnter {
			value := strings.TrimSpace(p.input.Value())
			if value != "" {
				m.actionPrompt = nil
				return p.submit(value)
			}
			return nil
		}
	}
	if p.editor != nil {
		editor, cmd := p.editor.Update(msg)
		p.editor = &editor
		return cmd
	}
	if p.input == nil {
		return nil
	}
	input, cmd := p.input.Update(msg)
	p.input = &input
	return cmd
}

func (m *GoogleChat) renderActionPrompt(base tea.View) tea.View {
	p := m.actionPrompt
	panel := Panel{Title: p.title, Width: min(m.width, 68), Height: min(m.height, 5), Focused: true, PadX: 1, Footer: cancelKey() + " " + t("google_chat.back")}
	_, _, width, _ := panel.Inner()
	if p.editor != nil {
		panel.Height = min(m.height, 10)
		_, _, width, rows := panel.Inner()
		p.editor.SetWidth(max(1, width))
		p.editor.SetHeight(max(1, rows))
		panel.Lines = strings.Split(p.editor.View(), "\n")
		panel.Footer = "Ctrl+S · " + panel.Footer
	} else if p.input != nil {
		p.input.SetWidth(max(1, width))
		panel.Lines = []string{p.input.View()}
		panel.Footer = "Enter · " + panel.Footer
	} else {
		panel.Lines = []string{p.hint}
	}
	return tea.NewView(overlay.Center(base.Content, panel.Render(), m.width, m.height))
}

func (m *GoogleChat) chatAction(action func(context.Context, *googlechat.Service) (func() tea.Cmd, error)) tea.Cmd {
	service, room, ctx := m.service, m.room, m.ctx
	m.actionBusy = true
	m.actionStatus = ""
	return func() tea.Msg {
		next, err := action(ctx, service)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.actionBusy = false
			if m.service != service || m.room != room {
				return nil
			}
			if err != nil {
				m.actionStatus = chatActionError(err)
				return nil
			}
			m.actionStatus = t("google_chat.action_done")
			if next != nil {
				return next()
			}
			return nil
		}}
	}
}

func chatActionError(err error) string {
	switch {
	case errors.Is(err, googlechat.ErrGroupParticipants):
		return t("google_chat.group_participants")
	case errors.Is(err, googlechat.ErrChatParticipant):
		return t("google_chat.invalid_participant")
	case errors.Is(err, googlechat.ErrNoOwnReaction):
		return t("google_chat.no_own_reaction")
	case errors.Is(err, googlechat.ErrRejected):
		return chatErrorDiagnostic(err) + t("google_chat.action_rejected")
	default:
		return chatErrorText(err)
	}
}

func (m *GoogleChat) actionMenu(items []PaletteCommand) tea.Cmd {
	if len(items) == 0 {
		m.actionStatus = t("google_chat.no_action_results")
		return nil
	}
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: items} }
}

func (m *GoogleChat) choices(items *[]PaletteCommand, label string, action func() tea.Cmd) {
	service, room := m.service, m.room
	*items = append(*items, PaletteCommand{Title: label, Action: func() tea.Msg {
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.service != service || m.room != room || m.loading || m.sending || m.reacting || m.actionBusy {
				return nil
			}
			return action()
		}}
	}})
}

func (m *GoogleChat) setupConversation(kind string) tea.Cmd {
	title := t("google_chat.new_chat")
	if kind == "GROUP_CHAT" {
		title = t("google_chat.new_group")
	}
	if kind == "SPACE" {
		title = t("google_chat.new_space")
	}
	create := func(name string, emails []string) tea.Cmd {
		id := uuid.NewString()
		return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
			space, err := s.SetupConversation(ctx, kind, name, emails, id)
			return func() tea.Cmd {
				if space.Name == "" {
					m.actionStatus = t("google_chat.action_rejected")
					return nil
				}
				m.spaces.Items = mergeChatSpaces(m.spaces.Items, []googlechat.Space{space})
				m.clearFilter()
				m.unreadOnly = false
				m.restoreSpaceSelection(space.Name)
				return m.openSpace()
			}, err
		})
	}
	if kind == "SPACE" {
		return m.promptAction(title, t("google_chat.space_name"), "", func(name string) tea.Cmd { return create(name, nil) })
	}
	return m.promptAction(title, t("google_chat.email_list"), "", func(value string) tea.Cmd {
		return create("", strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' || unicode.IsSpace(r) }))
	})
}

func (m *GoogleChat) selectedChatMessage() (googlechat.Message, bool) {
	item, ok := m.selectedHistoryItem()
	if !ok || item.key.message == "" {
		return googlechat.Message{}, false
	}
	i := slices.IndexFunc(m.messages.Items, func(msg googlechat.Message) bool { return msg.Name == item.key.message })
	if i < 0 {
		return googlechat.Message{}, false
	}
	return m.messages.Items[i], true
}

func (m *GoogleChat) removeMessage(message googlechat.Message) tea.Cmd {
	name, room := message.Name, m.room.Name
	return m.confirmAction(t("google_chat.delete_message"), func() tea.Cmd {
		return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
			err := s.DeleteMessage(ctx, room, name)
			return func() tea.Cmd {
				message.DeleteTime = time.Now()
				m.applyMessages([]googlechat.Message{message}, false, false)
				return nil
			}, err
		})
	})
}

func (m *GoogleChat) editMessage(message googlechat.Message) tea.Cmd {
	name, room := message.Name, m.room.Name
	editor := textarea.New()
	editor.Prompt = ""
	editor.ShowLineNumbers = false
	editor.SetStyles(ThemedTextAreaStyles())
	editor.SetValue(message.Text)
	submit := func(body string) tea.Cmd {
		return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
			updated, err := s.EditMessage(ctx, room, name, body)
			return func() tea.Cmd {
				message.Text = updated.Text
				message.FormattedText = updated.FormattedText
				message.LastUpdateTime = updated.LastUpdateTime
				m.applyMessages([]googlechat.Message{message}, false, false)
				return nil
			}, err
		})
	}
	m.actionPrompt = &chatActionPrompt{title: t("google_chat.edit_message"), editor: &editor, submit: submit}
	return m.actionPrompt.editor.Focus()
}

func (m *GoogleChat) membersMenu(mention bool) tea.Cmd {
	room := m.room.Name
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		var members []googlechat.Membership
		pages := map[string]bool{}
		for page := ""; !pages[page]; {
			pages[page] = true
			result, err := s.Members(ctx, room, page)
			if err != nil {
				return nil, err
			}
			members = append(members, result.Items...)
			page = result.Next
			if page == "" {
				break
			}
		}
		return func() tea.Cmd {
			var options []PaletteCommand
			for _, member := range members {
				label := chatUserLabel(member.Member)
				if label == "" && member.Member.Name != "" {
					label = chatText(member.Member.Name, false)
				}
				if label == "" {
					continue
				}
				m.choices(&options, label, func() tea.Cmd {
					if mention {
						m.focusCompose(chatEditor)
						m.editor.InsertString("<" + member.Member.Name + "> ")
						return m.debounceChatDraft()
					}
					return m.memberActions(room, member, label)
				})
			}
			return m.actionMenu(options)
		}, nil
	})
}

func (m *GoogleChat) memberActions(room string, member googlechat.Membership, label string) tea.Cmd {
	var options []PaletteCommand
	m.choices(&options, t("google_chat.remove_member")+" · "+label, func() tea.Cmd {
		return m.confirmAction(t("google_chat.remove_member")+" · "+label, func() tea.Cmd {
			return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
				return nil, s.RemoveMember(ctx, room, member.Name)
			})
		})
	})
	role, key := "ROLE_MANAGER", "google_chat.promote_member"
	if member.Role == "ROLE_MANAGER" {
		role, key = "ROLE_MEMBER", "google_chat.demote_member"
	}
	m.choices(&options, t(key)+" · "+label, func() tea.Cmd {
		return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
			return nil, s.SetMemberRole(ctx, room, member.Name, role)
		})
	})
	return m.actionMenu(options)
}

func (m *GoogleChat) pinsMenu() tea.Cmd {
	room := m.room.Name
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		var pins []googlechat.MessagePin
		pages := map[string]bool{}
		for page := ""; !pages[page]; {
			pages[page] = true
			result, err := s.Pins(ctx, room, page)
			if err != nil {
				return nil, err
			}
			pins = append(pins, result.Items...)
			page = result.Next
			if page == "" {
				break
			}
		}
		return func() tea.Cmd {
			var options []PaletteCommand
			for _, pin := range pins {
				m.choices(&options, chatText(pin.Message, false), func() tea.Cmd {
					var actions []PaletteCommand
					m.choices(&actions, t("google_chat.open"), func() tea.Cmd {
						return m.openChatTarget(googlechat.Notification{AccountID: m.service.Account().ID, Space: room, Message: pin.Message})
					})
					m.choices(&actions, t("google_chat.unpin_message"), func() tea.Cmd {
						return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
							return nil, s.Unpin(ctx, room, pin.Name)
						})
					})
					return m.actionMenu(actions)
				})
			}
			return m.actionMenu(options)
		}, nil
	})
}

func (m *GoogleChat) removeReactionMenu(message googlechat.Message) tea.Cmd {
	room := m.room.Name
	var options []PaletteCommand
	for _, reaction := range message.Reactions {
		emoji := reaction.Emoji
		label := reactionEmojiLabel(emoji)
		if label == "" {
			continue
		}
		m.choices(&options, label, func() tea.Cmd {
			return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
				if err := s.RemoveOwnReaction(ctx, room, message.Name, emoji); err != nil {
					return nil, err
				}
				updated, err := s.GetMessage(ctx, room, message.Name)
				return func() tea.Cmd {
					if err != nil {
						m.actionStatus = t("google_chat.reaction_refresh")
						return nil
					}
					m.applyMessages([]googlechat.Message{updated}, false, false)
					return nil
				}, nil
			})
		})
	}
	return m.actionMenu(options)
}
