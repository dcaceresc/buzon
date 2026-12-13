package tui

import (
	"context"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func (m *GoogleChat) notificationSettingsMenu() tea.Cmd {
	room, direct := m.room.Name, m.room.SpaceType == "DIRECT_MESSAGE"
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		current, err := s.NotificationSettings(ctx, room)
		return func() tea.Cmd {
			var menu []PaletteCommand
			for _, setting := range []struct{ value, key string }{{"ALL", "notify_all"}, {"MAIN_CONVERSATIONS", "notify_main"}, {"FOR_YOU", "notify_for_you"}, {"OFF", "notify_off"}} {
				if direct && (setting.value == "MAIN_CONVERSATIONS" || setting.value == "FOR_YOU") {
					continue
				}
				label := t("google_chat." + setting.key)
				if current.NotificationSetting == setting.value {
					label = "✓ " + label
				}
				m.choices(&menu, label, func() tea.Cmd {
					return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
						return nil, s.SetNotificationSettings(ctx, room, googlechat.NotificationSettings{NotificationSetting: setting.value})
					})
				})
			}
			mute, label := "MUTED", "mute_space"
			if current.MuteSetting == "MUTED" {
				mute, label = "UNMUTED", "unmute_space"
			}
			m.choices(&menu, t("google_chat."+label), func() tea.Cmd {
				return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
					return nil, s.SetNotificationSettings(ctx, room, googlechat.NotificationSettings{MuteSetting: mute})
				})
			})
			return m.actionMenu(menu)
		}, err
	})
}

func (m *GoogleChat) customEmojisMenu() tea.Cmd {
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		emojis, err := collectChatPages(func(page string) (googlechat.Page[googlechat.CustomEmoji], error) { return s.CustomEmojis(ctx, page) })
		return func() tea.Cmd {
			var menu []PaletteCommand
			m.choices(&menu, t("google_chat.create_emoji"), func() tea.Cmd {
				return m.promptAction(t("google_chat.create_emoji"), ":nombre:", "", func(name string) tea.Cmd {
					return m.promptAction(t("google_chat.emoji_path"), "PNG, JPG, GIF", "", func(path string) tea.Cmd {
						return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
							info, err := os.Stat(path)
							if err != nil || !info.Mode().IsRegular() || info.Size() >= 256<<10 {
								return nil, googlechat.ErrRejected
							}
							file, err := os.Open(path)
							if err != nil {
								return nil, googlechat.ErrRejected
							}
							defer file.Close()
							data, err := io.ReadAll(io.LimitReader(file, 256<<10))
							if err != nil {
								return nil, googlechat.ErrRejected
							}
							return nil, s.CreateCustomEmoji(ctx, name, path, data)
						})
					})
				})
			})
			for _, emoji := range emojis {
				m.choices(&menu, chatText(emoji.EmojiName, false), func() tea.Cmd {
					var options []PaletteCommand
					if m.room != nil && m.composeFocus == chatEditor {
						m.choices(&options, t("google_chat.emoji"), func() tea.Cmd {
							m.editor.InsertString("<" + chatText(emoji.Name, false) + ">")
							return m.debounceChatDraft()
						})
					}
					m.choices(&options, t("google_chat.delete_emoji"), func() tea.Cmd {
						return m.confirmAction(t("google_chat.delete_emoji")+" · "+chatText(emoji.EmojiName, false), func() tea.Cmd {
							return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
								return nil, s.DeleteCustomEmoji(ctx, emoji.Name)
							})
						})
					})
					return m.actionMenu(options)
				})
			}
			return m.actionMenu(menu)
		}, err
	})
}
