package tui

import (
	"context"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/config"
)

type chatDraftWriter struct {
	revision atomic.Uint64
	mu       sync.Mutex
}

func (m *GoogleChat) draftKey(room string) chatActivityKey {
	if m.service != nil && m.service.Connected() {
		return m.activityKey(m.draftSlot(room))
	}
	return chatActivityKey{}
}

type loadedChatDraft struct {
	draft   chatDraft
	imports map[string][]byte
	err     error
}

func loadChatDraft(ctx context.Context, key chatActivityKey) loadedChatDraft {
	if key.account == "" {
		return loadedChatDraft{}
	}
	saved, err := config.LoadChatDraft(key.account, key.space)
	if err != nil {
		return loadedChatDraft{err: err}
	}
	draft := chatDraft{text: saved.Text, lastSubmitted: saved.LastSubmitted, requestID: saved.RequestID}
	if saved.QuoteName != "" {
		draft.quote = &googlechat.Quote{Name: saved.QuoteName, LastUpdateTime: saved.QuoteTime}
	}
	loaded := loadedChatDraft{imports: make(map[string][]byte)}
	for _, file := range saved.Files {
		if len(file.GIF) != 0 {
			path, stop, err := stageChatGIF(ctx, file.GIF)
			if err != nil || !stop() {
				for path := range loaded.imports {
					_ = os.Remove(path)
				}
				if err == nil {
					err = context.Canceled
				}
				return loadedChatDraft{err: err}
			}
			loaded.imports[path] = file.GIF
			context.AfterFunc(ctx, func() { _ = os.Remove(path) })
			draft.files = append(draft.files, path)
			continue
		}
		draft.files = append(draft.files, file.Path)
		if info, err := os.Stat(file.Path); err != nil || !info.Mode().IsRegular() {
			if draft.missing == nil {
				draft.missing = make(map[string]bool)
			}
			draft.missing[file.Path] = true
		}
	}
	loaded.draft = draft
	return loaded
}

func (m *GoogleChat) applyLoadedChatDraft(key chatActivityKey, loaded loadedChatDraft) {
	if key.account == "" {
		return
	}
	if loaded.err != nil {
		m.draftStatus = t("google_chat.draft_read_failed")
		return
	}
	m.draftLoaded[key] = true
	if m.importedGIFs == nil {
		m.importedGIFs = make(map[string]struct{})
	}
	for path, data := range loaded.imports {
		m.importedGIFs[path] = struct{}{}
		m.importedGIFData[path] = data
	}
	m.drafts[key.space] = loaded.draft
	m.editor.SetValue(loaded.draft.text)
	m.quote = loaded.draft.quote
}

func (m *GoogleChat) draftSave(room string, draft chatDraft) func() error {
	key := m.draftKey(room)
	if key.account == "" || !m.draftLoaded[key] {
		return nil
	}
	writer := m.draftWriters[key]
	if writer == nil {
		writer = &chatDraftWriter{}
		m.draftWriters[key] = writer
	}
	revision := writer.revision.Add(1)
	saved := config.ChatDraft{Text: draft.text, LastSubmitted: draft.lastSubmitted, RequestID: draft.requestID}
	if draft.quote != nil {
		saved.QuoteName, saved.QuoteTime = draft.quote.Name, draft.quote.LastUpdateTime
	}
	for _, path := range draft.files {
		file := config.ChatDraftFile{Path: path}
		if data := m.importedGIFData[path]; len(data) != 0 {
			file = config.ChatDraftFile{GIF: data}
		}
		saved.Files = append(saved.Files, file)
	}
	return func() error {
		writer.mu.Lock()
		defer writer.mu.Unlock()
		if revision != writer.revision.Load() {
			return nil
		}
		return config.SaveChatDraft(key.account, key.space, saved)
	}
}

func (m *GoogleChat) saveChatDraftNow() {
	if m.room == nil || m.sending {
		return
	}
	room := m.room.Name
	draft := m.drafts[m.draftSlot(room)]
	draft.text = m.editor.Value()
	draft.quote = m.quote
	m.drafts[m.draftSlot(room)] = draft
	if save := m.draftSave(room, draft); save != nil {
		m.noteChatDraftSave(save())
	}
}

func (m *GoogleChat) noteChatDraftSave(err error) {
	if err != nil {
		m.draftStatus = t("google_chat.draft_save_failed")
	} else if m.draftStatus == t("google_chat.draft_save_failed") {
		m.draftStatus = ""
	}
}

func (m *GoogleChat) debounceChatDraft() tea.Cmd {
	room := m.room.Name
	draft := m.drafts[m.draftSlot(room)]
	draft.text = m.editor.Value()
	draft.quote = m.quote
	m.drafts[m.draftSlot(room)] = draft
	save := m.draftSave(room, draft)
	if save == nil {
		return nil
	}
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
		if m.ctx.Err() != nil {
			return nil
		}
		err := save()
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.room != nil && m.room.Name == room {
				m.noteChatDraftSave(err)
			}
			return nil
		}}
	})
}

func (m *GoogleChat) draftFileLabel(draft chatDraft, path string) string {
	label := chatText(filepath.Base(path), false)
	if draft.missing[path] {
		label += " (" + t("google_chat.draft_file_missing") + ")"
	}
	return label
}

func (m *GoogleChat) manageDraftFiles() tea.Cmd {
	room := m.room.Name
	draft := m.drafts[m.draftSlot(room)]
	var commands []PaletteCommand
	for index, path := range draft.files {
		label := t("google_chat.remove_draft_file") + " · " + m.draftFileLabel(draft, path)
		commands = append(commands, PaletteCommand{Title: label, Action: func() tea.Msg {
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				if m.room != nil && m.room.Name == room {
					m.removeDraftFile(index)
				}
				return nil
			}}
		}})
	}
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: commands} }
}

func finishPersistedChatSend(key chatActivityKey, writer *chatDraftWriter) error {
	if writer == nil {
		return nil
	}
	writer.revision.Add(1)
	writer.mu.Lock()
	defer writer.mu.Unlock()
	return config.SaveChatDraft(key.account, key.space, config.ChatDraft{})
}
