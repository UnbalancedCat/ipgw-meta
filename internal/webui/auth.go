package webui

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookieName = "ipgw_web_session"
	minTokenLength    = 12
	sessionTTL        = 24 * time.Hour
)

// ValidateListenPolicy enforces the fail-closed security boundary:
// non-loopback bindings MUST have an explicit Admin Token configured.
func ValidateListenPolicy(listenAddr, adminToken string) (isLoopback bool, err error) {
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return false, fmt.Errorf("invalid listen address %q: %w", listenAddr, err)
	}
	isLoopback = isLoopbackHost(host)
	token := strings.TrimSpace(adminToken)
	if !isLoopback {
		if token == "" {
			return false, errors.New("refusing to bind non-loopback address without an admin token (set IPGW_WEB_TOKEN or --token-file)")
		}
		if len(token) < minTokenLength {
			return false, fmt.Errorf("admin token must be at least %d characters for non-loopback binding", minTokenLength)
		}
	}
	return isLoopback, nil
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(strings.Trim(host, "[]"))
	if strings.EqualFold(h, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(h)
	if err != nil {
		return false
	}
	return addr.IsLoopback()
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	return isLoopbackHost(host)
}

// IsSecureCredentialTransport reports whether the HTTP request arrives over
// a channel where submitting or modifying credentials is permitted under
// SEC-TRANSPORT-001 (direct TLS, trusted HTTPS reverse proxy, or local loopback).
func IsSecureCredentialTransport(r *http.Request, trustProxyHTTPS bool) bool {
	if r.TLS != nil {
		return true
	}
	if isLoopbackRemoteAddr(r.RemoteAddr) {
		// If behind a reverse proxy on loopback, X-Forwarded-Proto indicates the
		// real client-to-proxy scheme. Only trust it as secure if it is https or absent.
		xfp := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
		if xfp == "" {
			return true
		}
		return trustProxyHTTPS && strings.EqualFold(xfp, "https")
	}
	if trustProxyHTTPS && strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return true
	}
	return false
}

type authManager struct {
	token string

	mu       sync.Mutex
	sessions map[string]time.Time
}

func newAuthManager(token string) *authManager {
	return &authManager{
		token:    strings.TrimSpace(token),
		sessions: make(map[string]time.Time),
	}
}

func (a *authManager) required() bool {
	return a.token != ""
}

func (a *authManager) verifyToken(candidate string) bool {
	if a.token == "" || candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(a.token)) == 1
}

func (a *authManager) createSession() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	id := hex.EncodeToString(buf)
	now := time.Now()

	a.mu.Lock()
	defer a.mu.Unlock()
	for k, exp := range a.sessions {
		if now.After(exp) {
			delete(a.sessions, k)
		}
	}
	a.sessions[id] = now.Add(sessionTTL)
	return id, nil
}

func (a *authManager) deleteSession(id string) {
	if id == "" {
		return
	}
	a.mu.Lock()
	delete(a.sessions, id)
	a.mu.Unlock()
}

func (a *authManager) validSession(id string) bool {
	if id == "" {
		return false
	}
	now := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.sessions[id]
	if !ok {
		return false
	}
	if now.After(exp) {
		delete(a.sessions, id)
		return false
	}
	return true
}

func (a *authManager) isAuthenticated(r *http.Request) bool {
	if !a.required() {
		return true
	}
	if hdr := r.Header.Get("Authorization"); strings.HasPrefix(hdr, "Bearer ") {
		if a.verifyToken(strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer "))) {
			return true
		}
	}
	if c, err := r.Cookie(sessionCookieName); err == nil {
		if a.validSession(c.Value) {
			return true
		}
	}
	return false
}

// verifySameOrigin rejects cross-origin mutating requests when an Origin header
// is present and does not match the request Host.
func verifySameOrigin(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
