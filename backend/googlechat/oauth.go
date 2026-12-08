package googlechat

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

var ErrBrowser = errors.New("could not open authorization in browser")

type callbackResult struct {
	code string
	err  error
}

// Authorize opens the consent screen and receives the exchange code on loopback.
func (s *Service) Authorize(viewCtx context.Context, returnText string) error {
	ctx, cancel := context.WithTimeout(viewCtx, 5*time.Minute)
	defer cancel()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return ErrNetwork
	}

	cfg := s.config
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

	target := cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "select_account consent"))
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
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return s.storeAuthorization(viewCtx, token)
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return ErrNetwork
	}
}

func (s *Service) storeAuthorization(ctx context.Context, token *oauth2.Token) error {
	scope, _ := token.Extra("scope").(string)
	granted := strings.Fields(scope)
	if !slices.Contains(granted, scopeSpaces) || !slices.Contains(granted, scopeMessages) {
		return ErrScope
	}
	stored, err := json.Marshal(savedGrant{RefreshToken: token.RefreshToken, Scope: scope})
	if err != nil {
		return ErrStore
	}
	if err := keyring.Set(keyringService, s.config.ClientID, string(stored)); err != nil {
		return ErrStore
	}
	s.scopes = granted
	s.self = ""
	s.setToken(ctx, token)
	return nil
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
