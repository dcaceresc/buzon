package config

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type ChatDraftFile struct {
	Path string
	GIF  []byte
}

const chatDraftDirectory = "chat-drafts"

type ChatDraft struct {
	QuoteName     string
	QuoteTime     time.Time
	Text          string
	LastSubmitted string
	RequestID     string
	Files         []ChatDraftFile
}

func chatDraftPath(account, space string) (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(account + "\x00" + space))
	return filepath.Join(dir, chatDraftDirectory, fmt.Sprintf("%x.json", key)), nil
}

func LoadChatDraft(account, space string) (ChatDraft, error) {
	var draft ChatDraft
	path, err := chatDraftPath(account, space)
	if err != nil {
		return draft, err
	}
	data, err := SecureReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return draft, nil
	}
	if err != nil {
		return draft, err
	}
	err = json.Unmarshal(data, &draft)
	return draft, err
}

func SaveChatDraft(account, space string, draft ChatDraft) error {
	path, err := chatDraftPath(account, space)
	if err != nil {
		return err
	}
	defer lockFile(path)()
	if draft.Text == "" && len(draft.Files) == 0 && draft.QuoteName == "" {
		err := os.Remove(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if IsSecureModeEnabled() && GetSessionKey() == nil {
		return errors.New("secure data is locked")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	return SecureWriteFile(path, data, 0600)
}
