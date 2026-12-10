package googlechat

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var ErrBrowser = errors.New("could not open authorization in browser")

// OpenSetupGuide opens Google's instructions for desktop OAuth clients.
func OpenSetupGuide() error {
	return openBrowser("https://developers.google.com/workspace/chat/authenticate-authorize-chat-user")
}

type callbackResult struct {
	code string
	err  error
}

// Authorize opens the consent screen and receives the exchange code on loopback.
func (s *Service) Authorize(viewCtx context.Context, returnText string) error {
	return s.AuthorizeEmail(viewCtx, returnText, "")
}

func (s *Service) AuthorizeEmail(viewCtx context.Context, returnText, email string) error {
	return s.authorizeEmail(viewCtx, returnText, email, false)
}

// AuthorizeReactions requests permission to add emoji reactions for the
// currently linked account. Reading Chat keeps using the existing grant.
func (s *Service) AuthorizeReactions(viewCtx context.Context, returnText string) error {
	return s.authorizeEmail(viewCtx, returnText, s.account.Email, true)
}

func (s *Service) authorizeEmail(viewCtx context.Context, returnText, email string, requireReactions bool) error {
	ctx, cancel := context.WithTimeout(viewCtx, 5*time.Minute)
	defer cancel()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return ErrNetwork
	}

	cfg := s.config
	if requireReactions || s.CanReact() {
		cfg.Scopes = append(slices.Clone(cfg.Scopes), scopeReact)
	}
	cfg.RedirectURL = "http://" + listener.Addr().String() + "/callback"
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	results := make(chan callbackResult, 1)
	server := &http.Server{
		Handler:           callback(state, returnText, results),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      5 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		shutdownCtx, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		if server.Shutdown(shutdownCtx) != nil {
			_ = server.Close()
		}
	}()

	options := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier), oauth2.AccessTypeOffline}
	prompt := "select_account consent"
	if email != "" {
		prompt = "consent"
		options = append(options, oauth2.SetAuthURLParam("login_hint", email))
	}
	target := cfg.AuthCodeURL(state, append(options, oauth2.SetAuthURLParam("prompt", prompt))...)
	if err := openBrowser(target); err != nil {
		return ErrBrowser
	}

	select {
	case result := <-results:
		if result.err != nil {
			return result.err
		}
		token, err := cfg.Exchange(oauthContext(ctx), result.code, oauth2.VerifierOption(verifier))
		if err != nil {
			var refused *oauth2.RetrieveError
			if errors.As(err, &refused) {
				return ErrAccess
			}
			return ErrNetwork
		}
		if token.RefreshToken == "" {
			return ErrAccess
		}
		if scope, _ := token.Extra("scope").(string); requireReactions && !hasReactionScope(strings.Fields(scope)) {
			return ErrScope
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		candidate := &Service{config: s.config}
		candidate.setToken(ctx, token)
		var identity struct{ Sub, Email, Name string }
		if err := candidate.request(ctx, http.MethodGet, userInfoAPI, nil, &identity); err != nil {
			return err
		}
		if !matchesChatEmail(email, identity.Email) {
			return ErrAccountMismatch
		}
		if s.Connected() && s.account.Subject == "" {
			if current := s.CurrentUser(ctx); current != "users/"+identity.Sub {
				return ErrAccountMismatch
			}
		}
		return s.storeAuthorization(viewCtx, token, Account{Subject: identity.Sub, Email: identity.Email, Name: identity.Name})
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return ErrNetwork
	}
}

func matchesChatEmail(expected, authorized string) bool {
	return expected == "" || strings.EqualFold(expected, authorized)
}

func callback(state, returnText string, results chan<- callbackResult) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(state)) != 1 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result := callbackResult{code: query.Get("code")}
		if query.Get("error") != "" {
			result.err = ErrAccess
		} else if result.code == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		select {
		case results <- result:
			fmt.Fprintln(w, returnText)
		default:
			w.WriteHeader(http.StatusConflict)
		}
	})
	return mux
}

func openBrowser(target string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		command = exec.Command("open", target)
	default:
		command = exec.Command("xdg-open", target)
	}
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
