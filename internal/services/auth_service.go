package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"

	"demo-go-rebuild/internal/database"
)

var ErrBadLogin = errors.New("用户名或密码错误")

type AuthUser struct {
	ID       uint
	Username string
}

type AuthService struct {
	store  *database.Store
	mu     sync.RWMutex
	tokens map[string]AuthUser
}

func NewAuthService(store *database.Store) *AuthService {
	return &AuthService{
		store:  store,
		tokens: make(map[string]AuthUser),
	}
}

func (s *AuthService) Login(username, password string) (token string, user AuthUser, err error) {
	record, ok, err := s.store.GetUserByUsername(username)
	if err != nil {
		return "", AuthUser{}, err
	}
	if !ok || record.Password != password {
		return "", AuthUser{}, ErrBadLogin
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", AuthUser{}, err
	}
	token = hex.EncodeToString(buf)
	user = AuthUser{ID: record.ID, Username: record.Username}

	s.mu.Lock()
	s.tokens[token] = user
	s.mu.Unlock()
	return token, user, nil
}

func (s *AuthService) Lookup(token string) (AuthUser, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.tokens[token]
	return user, ok
}
