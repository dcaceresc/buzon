package googlechat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dcaceresc/buzon/config"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const legacyAccount = "legacy"

var (
	ErrAccountMismatch = errors.New("Google authorized a different Chat account")
	accountIDPattern   = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")
)

// Account identifies a local Chat authorization. Credentials are always
// read from the system keyring, including by the daemon.
type Account struct {
	ID      string `json:"-"`
	Subject string `json:"subject,omitempty"`
	Email   string `json:"email,omitempty"`
	Name    string `json:"name,omitempty"`
}

func (s *Service) Account() Account { return s.account }

func (s *Service) NewAccount() *Service {
	return &Service{path: s.path, config: s.config}
}

func Open(ctx context.Context) (*Service, error) {
	path, err := filepath.Abs(ClientPath())
	if err != nil {
		return nil, ErrClient
	}
	s, err := openClient(path)
	if err != nil {
		return nil, err
	}
	preferred, err := keyring.Get(keyringService, s.config.ClientID+":active")
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return nil, ErrStore
	}
	if accountIDPattern.MatchString(preferred) {
		if err := s.loadAccount(ctx, preferred); err != nil {
			return nil, err
		}
		if s.Connected() {
			return s, nil
		}
	}
	accounts, err := s.Accounts()
	if err != nil {
		return nil, err
	}
	if len(accounts) > 0 {
		if err := s.loadAccount(ctx, accounts[0].ID); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// OpenPath preserves the old daemon method's single-account semantics.
func OpenPath(ctx context.Context, path string) (*Service, error) {
	return OpenAccount(ctx, path, legacyAccount)
}

func OpenAccount(ctx context.Context, path, id string) (*Service, error) {
	if !accountIDPattern.MatchString(id) {
		return nil, ErrAccess
	}
	s, err := openClient(path)
	if err != nil {
		return nil, err
	}
	if err := s.loadAccount(ctx, id); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) loadAccount(ctx context.Context, id string) error {
	grant, err := s.readGrant(id)
	if err != nil {
		return err
	}
	if grant.RefreshToken != "" {
		s.account = grant.Profile
		s.account.ID = id
		s.scopes = strings.Fields(grant.Scope)
		s.setToken(ctx, &oauth2.Token{RefreshToken: grant.RefreshToken, Expiry: time.Unix(1, 0)})
	}
	return nil
}

func (s *Service) grantKey(id string) string {
	if id == legacyAccount {
		return s.config.ClientID
	}
	return s.config.ClientID + ":account:" + id
}

func (s *Service) readGrant(id string) (savedGrant, error) {
	stored, err := keyring.Get(keyringService, s.grantKey(id))
	switch {
	case errors.Is(err, keyring.ErrNotFound):
		return savedGrant{}, nil
	case err != nil:
		return savedGrant{}, ErrStore
	case id == legacyAccount && !strings.HasPrefix(stored, "{"):
		return savedGrant{RefreshToken: stored}, nil
	}
	var grant savedGrant
	if json.Unmarshal([]byte(stored), &grant) != nil || grant.RefreshToken == "" {
		return savedGrant{}, ErrStore
	}
	return grant, nil
}

func (s *Service) accountsDir() (string, error) {
	dir, err := config.GetConfigDir()
	if err != nil {
		return "", ErrStore
	}
	hash := sha256.Sum256([]byte(s.config.ClientID))
	return filepath.Join(dir, "google-chat-accounts", hex.EncodeToString(hash[:])), nil
}

// Each marker is independent so adding accounts from separate Buzón
// processes needs no shared index update. Markers never contain tokens.
func (s *Service) Accounts() ([]Account, error) {
	dir, err := s.accountsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, ErrStore
	}
	ids := []string{legacyAccount}
	for _, entry := range entries {
		if !entry.IsDir() && entry.Name() != legacyAccount && accountIDPattern.MatchString(entry.Name()) {
			ids = append(ids, entry.Name())
		}
	}
	var accounts []Account
	for _, id := range ids {
		grant, err := s.readGrant(id)
		if err != nil {
			return nil, err
		}
		if grant.RefreshToken != "" {
			account := grant.Profile
			account.ID = id
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

func (s *Service) RememberAccount() error {
	if s.account.ID == "" || keyring.Set(keyringService, s.config.ClientID+":active", s.account.ID) != nil {
		return ErrStore
	}
	return nil
}

func (s *Service) storeAuthorization(ctx context.Context, token *oauth2.Token, profile Account) error {
	scope, _ := token.Extra("scope").(string)
	granted := strings.Fields(scope)
	if (!slices.Contains(granted, scopeSpaces) && !slices.Contains(granted, scopeManageSpaces)) || (!slices.Contains(granted, scopeMessages) && !slices.Contains(granted, scopeManageMessages)) {
		return ErrScope
	}
	if profile.Subject == "" || len(profile.Subject) > 255 {
		return ErrAccess
	}
	if s.account.Subject != "" && s.account.Subject != profile.Subject {
		return ErrAccountMismatch
	}
	id := s.account.ID
	if id == "" {
		subjectHash := sha256.Sum256([]byte(profile.Subject))
		id = hex.EncodeToString(subjectHash[:])
		legacy, err := OpenPath(ctx, s.path)
		if err != nil {
			return err
		}
		identityCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		if legacy.Connected() && legacy.CurrentUser(identityCtx) == "users/"+profile.Subject {
			id = legacyAccount
		}
		cancel()
	}
	profile.ID = id
	stored, err := json.Marshal(savedGrant{RefreshToken: token.RefreshToken, Scope: scope, Profile: profile})
	if err != nil {
		return ErrStore
	}
	if id != legacyAccount {
		dir, err := s.accountsDir()
		if err != nil || os.MkdirAll(dir, 0700) != nil {
			return ErrStore
		}
		marker, err := os.OpenFile(filepath.Join(dir, id), os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil || marker.Close() != nil {
			return ErrStore
		}
	}
	if keyring.Set(keyringService, s.grantKey(id), string(stored)) != nil {
		return ErrStore
	}
	s.account, s.scopes, s.self = profile, granted, ""
	s.setToken(ctx, token)
	// A usable grant survives a failure to persist the default selection.
	_ = s.RememberAccount()
	return nil
}

func (s *Service) Disconnect() error {
	if s.account.ID == "" {
		return nil
	}
	id := s.account.ID
	if err := keyring.Delete(keyringService, s.grantKey(id)); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return ErrStore
	}
	// The marker remains reusable if this account is authorized again.
	s.client, s.scopes, s.self, s.account = nil, nil, "", Account{}
	return nil
}
