package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/internal/palette"
	"github.com/dcaceresc/buzon/tui"
)

func TestChatNotificationPaletteKeepsTargetAfterToastAndMissingAccount(t *testing.T) {
	for _, settings := range []bool{false, true} {
		m, _ := newToastModel(t)
		if settings {
			m.Update(tui.GoToSettingsMsg{})
		}
		initial := m.current
		target := googlechat.Notification{AccountID: "other", Space: "spaces/unloaded", Message: "spaces/unloaded/messages/new", Created: time.Now()}
		m.Update(chatNotificationsMsg{messages: []googlechat.Notification{target}})
		m.Update(clearChatNotificationMsg{gen: m.chatNotifications.toastGen})
		m.Update(palette.KeyMsgFromBinding(config.Keybinds.Global.CommandPalette))
		for _, char := range "go to latest chat notification" {
			m.Update(tea.KeyPressMsg{Code: char, Text: string(char)})
		}
		_, action := m.Update(palette.KeyMsgFromBinding("enter"))
		if action == nil || action() != (openChatNotificationMsg{target}) {
			t.Fatalf("settings=%t: notification command lost its target", settings)
		}
		m.Update(chatNotificationAccountMsg{target: target, err: googlechat.ErrAccess})
		if m.chat != nil || m.current != initial || !m.showErrorNotif {
			t.Fatalf("settings=%t: missing account changed views or did not show an error", settings)
		}
	}
}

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

func TestChatPollSchedulesOneNotificationForNewMessages(t *testing.T) {
	for _, test := range []struct {
		name     string
		count    int
		disabled bool
		wantCmds int
	}{
		{name: "new messages", count: 3, wantCmds: 2},
		{name: "notifications disabled", count: 3, disabled: true, wantCmds: 1},
		{name: "no new messages"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, _ := newToastModel(t)
			m.config.DisableNotifications = test.disabled
			cmd := m.receiveChatNotifications(chatNotificationsMsg{count: test.count})
			if m.chatNotifications.count != test.count {
				t.Fatal("visual notification lost its message count")
			}
			switch test.wantCmds {
			case 0:
				if cmd != nil {
					t.Fatal("empty poll scheduled a notification")
				}
			case 1:
				if cmd == nil {
					t.Fatal("visual notification timer was not scheduled")
				}
			case 2:
				if cmd == nil {
					t.Fatal("notification was not scheduled")
				}
				if batch, ok := cmd().(tea.BatchMsg); !ok || len(batch) != 2 {
					t.Fatal("expected one alert and one visual notification timer")
				}
			}
		})
	}
}
