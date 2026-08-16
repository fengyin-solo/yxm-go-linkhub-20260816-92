package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

var ErrInvalidToken = errors.New("invalid token")
var ErrMalformedHeader = errors.New("malformed authorization header")

type Authenticator struct {
	mu     sync.RWMutex
	tokens map[string]TokenInfo
}

type TokenInfo struct {
	Name      string
	Scopes    []string
	ExpiresAt time.Time
}

func NewAuthenticator() *Authenticator {
	return &Authenticator{tokens: make(map[string]TokenInfo)}
}

func (a *Authenticator) Register(token string, info TokenInfo) {
	if token == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.tokens[token] = info
}

func (a *Authenticator) Revoke(token string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.tokens, token)
}

func (a *Authenticator) Validate(token string, now time.Time) (TokenInfo, error) {
	if token == "" {
		return TokenInfo{}, ErrInvalidToken
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	for known, info := range a.tokens {
		if subtle.ConstantTimeCompare([]byte(known), []byte(token)) == 1 {
			if !info.ExpiresAt.IsZero() && now.After(info.ExpiresAt) {
				return TokenInfo{}, ErrInvalidToken
			}
			return info, nil
		}
	}
	return TokenInfo{}, ErrInvalidToken
}

func (i TokenInfo) HasScope(scope string) bool {
	if len(i.Scopes) == 0 {
		return true
	}
	for _, s := range i.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

func ParseAuthorizationHeader(header string) (string, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", ErrMalformedHeader
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", ErrMalformedHeader
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", ErrMalformedHeader
	}
	return token, nil
}

func GenerateToken(byteLen int) (string, error) {
	if byteLen <= 0 {
		return "", errors.New("auth: token length must be positive")
	}
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
