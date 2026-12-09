package app

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/i18n"
	"github.com/dcaceresc/buzon/tui"
)

type chatNotifications struct {
	ctx    context.Context
	cancel context.CancelFunc
	poller *googlechat.NotificationPoller

	count    int
	toastGen int
}

type chatNotificationsMsg struct{ count int }
type clearChatNotificationMsg struct{ gen int }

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
		return chatNotificationsMsg{count: poller.Poll(ctx)}
	}
}

func (m *Model) receiveChatNotifications(msg chatNotificationsMsg) tea.Cmd {
	n := &m.chatNotifications
	if m.quitting {
		return nil
	}
	next := n.pollCmd(googlechat.NotificationInterval)
	if msg.count == 0 {
		return next
	}
	n.count += msg.count
	n.toastGen++
	gen := n.toastGen
	return tea.Batch(next, tea.Tick(4*time.Second, func(time.Time) tea.Msg {
		return clearChatNotificationMsg{gen: gen}
	}))
}

func (n *chatNotifications) toast() tui.Toast {
	locales := i18n.GetManager()
	msg := locales.T("google_chat.new_message")
	if n.count > 1 {
		msg = fmt.Sprintf(locales.T("google_chat.new_messages"), n.count)
	}
	return tui.Toast{Kind: tui.ToastInfo, Title: "Google Chat", Message: msg}
}
