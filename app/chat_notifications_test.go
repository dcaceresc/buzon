package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/tui"
)

func TestChatNotificationShowsInMailAlongsideOtherToasts(t *testing.T) {
	m, _ := newToastModel(t)
	m.initChatNotifications()
	t.Cleanup(m.chatNotifications.cancel)
	m.showErrorCmd("Mail error")

	m.Update(chatNotificationsMsg{count: 2})
	frame := strings.Join(toastFrame(m), "\n")
	if !strings.Contains(frame, "2 new Google Chat messages") || !strings.Contains(frame, "Mail error") {
		t.Fatalf("expected Chat count and mail error on screen:\n%s", frame)
	}
	first := m.chatNotifications.toastGen
	m.Update(chatNotificationsMsg{count: 1})
	m.Update(clearChatNotificationMsg{gen: first})
	if m.chatNotifications.count != 3 {
		t.Fatalf("older timer cleared Chat toast: count = %d", m.chatNotifications.count)
	}
	m.Update(clearChatNotificationMsg{gen: m.chatNotifications.toastGen})
	if m.chatNotifications.count != 0 || !m.showErrorNotif {
		t.Fatalf("Chat timer affected other toasts: count = %d, mail error = %t", m.chatNotifications.count, m.showErrorNotif)
	}
}

func TestChatNotificationShowsWhileViewingChat(t *testing.T) {
	m, _ := newToastModel(t)
	m.initChatNotifications()
	t.Cleanup(m.chatNotifications.cancel)
	m.Update(tui.OpenGoogleChatMsg{})
	if m.chat == nil {
		t.Fatal("Google Chat did not open")
	}
	m.Update(chatNotificationsMsg{count: 1})
	if frame := strings.Join(toastFrame(m), "\n"); !strings.Contains(frame, "New Google Chat message") {
		t.Fatalf("notification missing in Google Chat:\n%s", frame)
	}
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	if m.chat != nil || m.chatNotifications.count != 1 {
		t.Fatal("returning to mail did not preserve the notification")
	}
}

func TestChatNotificationShowsInSettings(t *testing.T) {
	m, _ := newToastModel(t)
	m.initChatNotifications()
	t.Cleanup(m.chatNotifications.cancel)
	m.Update(tui.GoToSettingsMsg{})
	if _, ok := m.current.(*tui.Settings); !ok {
		t.Fatalf("current view is %T, want Settings", m.current)
	}
	m.Update(chatNotificationsMsg{count: 1})
	if frame := strings.Join(toastFrame(m), "\n"); !strings.Contains(frame, "New Google Chat message") {
		t.Fatalf("notification missing in Settings:\n%s", frame)
	}
}

func TestQuittingCancelsNextChatNotificationPoll(t *testing.T) {
	m, _ := newToastModel(t)
	m.initChatNotifications()
	t.Cleanup(m.chatNotifications.cancel)
	pending := m.chatNotifications.pollCmd(time.Hour)
	m.quitCmd()
	if m.chatNotifications.ctx.Err() == nil {
		t.Fatal("quitting did not cancel the Chat poller")
	}
	if got := pending(); got != nil {
		t.Fatalf("cancelled poll returned %v", got)
	}
}
