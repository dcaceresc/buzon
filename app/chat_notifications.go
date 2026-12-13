package app

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/i18n"
	"github.com/dcaceresc/buzon/notify"
	"github.com/dcaceresc/buzon/tui"
)

type chatNotifications struct {
	ctx    context.Context
	cancel context.CancelFunc
	poller *googlechat.NotificationPoller

	count    int
	toastGen int
	last     googlechat.Notification
	activity tui.ChatActivity
}

type chatNotificationsMsg struct {
	count    int
	messages []googlechat.Notification
}
type clearChatNotificationMsg struct{ gen int }
type openChatNotificationMsg struct{ target googlechat.Notification }
type chatNotificationAccountMsg struct {
	target  googlechat.Notification
	service *googlechat.Service
	err     error
}

func (m *Model) initChatNotifications() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.chatNotifications = chatNotifications{
		ctx: ctx, cancel: cancel, poller: googlechat.NewNotificationPoller(time.Now()),
	}
	return m.chatNotifications.pollCmd(0)
}

func (n *chatNotifications) pollCmd(delay time.Duration) tea.Cmd {
	ctx, poller := n.ctx, n.poller
	if ctx == nil || ctx.Err() != nil {
		return nil
	}
	return func() tea.Msg {
		if delay > 0 {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return nil
			case <-timer.C:
			}
		}
		return chatNotificationsMsg{messages: poller.PollMessages(ctx)}
	}
}

func (m *Model) receiveChatNotifications(msg chatNotificationsMsg) tea.Cmd {
	n := &m.chatNotifications
	if m.quitting {
		return nil
	}
	next := n.pollCmd(googlechat.NotificationInterval)
	var updateActivity tea.Cmd
	count := msg.count
	if len(msg.messages) != 0 {
		if m.chat != nil {
			updateActivity = m.chat.ApplyActivity(msg.messages)
		} else {
			n.activity.Add(msg.messages)
		}
		for _, item := range msg.messages {
			if item.Silent {
				continue
			}
			count++
			if !item.Created.Before(n.last.Created) {
				n.last = item
			}
		}
	}
	if count == 0 {
		return tea.Batch(next, updateActivity)
	}
	n.count += count
	n.toastGen++
	gen := n.toastGen
	alert := m.notificationCmd("Google Chat", chatNotificationText(count), notify.PlaySound)
	return tea.Batch(next, updateActivity, alert, tea.Tick(4*time.Second, func(time.Time) tea.Msg {
		return clearChatNotificationMsg{gen: gen}
	}))
}

func (m *Model) withChatNotificationCommand(commands []tui.PaletteCommand) []tui.PaletteCommand {
	target := m.chatNotifications.last
	if target.Message == "" {
		return commands
	}
	return append(commands, tui.PaletteCommand{
		Title:    i18n.GetManager().T("google_chat.open_notification"),
		Keywords: "new message notification chat aviso reciente",
		Action:   func() tea.Msg { return openChatNotificationMsg{target: target} },
	})
}

func (m *Model) resolveChatNotification(target googlechat.Notification) tea.Cmd {
	ctx := m.chatNotifications.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return func() tea.Msg {
		service, err := googlechat.OpenAccount(ctx, googlechat.ClientPath(), target.AccountID)
		return chatNotificationAccountMsg{target: target, service: service, err: err}
	}
}

func (m *Model) newGoogleChat() *tui.GoogleChat {
	chat := tui.NewGoogleChat()
	if m.chatRenewedAccounts == nil {
		m.chatRenewedAccounts = make(map[string]bool)
	}
	chat.SetRenewedAccounts(m.chatRenewedAccounts)
	chat.SetActivity(&m.chatNotifications.activity)
	if m.config != nil {
		chat.SetImagePreferences(m.config.DisableImages, m.config.AutoLoadRemoteImages)
		chat.SetEmailAccounts(m.config.Accounts)
		chat.SetDaemonEnabled(!m.config.DisableDaemon)
	}
	chat.Resize(m.width, m.height)
	return chat
}

func (n *chatNotifications) toast() tui.Toast {
	return tui.Toast{Kind: tui.ToastInfo, Title: "Google Chat", Message: chatNotificationText(n.count)}
}

func chatNotificationText(count int) string {
	locales := i18n.GetManager()
	if count > 1 {
		return fmt.Sprintf(locales.T("google_chat.new_messages"), count)
	}
	return locales.T("google_chat.new_message")
}
