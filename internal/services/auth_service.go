package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
)

var ErrBadLogin = errors.New("用户名或密码错误")

type AuthService struct {
	mu     sync.RWMutex
	tokens map[string]string
}

func NewAuthService() *AuthService {
	return &AuthService{
		tokens: make(map[string]string),
	}
}

func (s *AuthService) Login(username, password string) (token string, err error) {
	if username != "demo" || password != "123456" {
		return "", ErrBadLogin
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token = hex.EncodeToString(buf)

	s.mu.Lock()
	s.tokens[token] = username
	s.mu.Unlock()
	return token, nil
}

func (s *AuthService) Lookup(token string) (username string, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	username, ok = s.tokens[token]
	return username, ok
}
