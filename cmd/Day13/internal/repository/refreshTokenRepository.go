package repository

import (
	"errors"
	"im/cmd/Day13/internal/model"
	"sync"
	"time"
)

var (
	ErrInvalidRefreshSession  = errors.New("刷新凭证无效或已过期")
	ErrRefreshSessionConflict = errors.New("刷新凭证编号重复")
)

type RefreshTokenRepository struct {
	mu       sync.Mutex
	sessions map[string]model.RefreshSession
}

func NewRefreshTokenRepository() *RefreshTokenRepository {
	return &RefreshTokenRepository{
		sessions: make(map[string]model.RefreshSession),
	}
}

// Save 在登录成功后登记新签发的刷新凭证。
func (r *RefreshTokenRepository) Save(session model.RefreshSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if session.ID == "" || session.UserID <= 0 || !session.ExpiresAt.After(time.Now()) {
		return ErrInvalidRefreshSession
	}
	if _, exists := r.sessions[session.ID]; exists {
		return ErrRefreshSessionConflict
	}
	r.sessions[session.ID] = session
	return nil
}

// Rotate 将旧凭证替换为同一个用户的新凭证
func (r *RefreshTokenRepository) Rotate(oldID string, newSession model.RefreshSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	oldSession, exists := r.sessions[oldID]
	if !exists {
		return ErrInvalidRefreshSession
	}
	now := time.Now()

	if !oldSession.ExpiresAt.After(now) {
		delete(r.sessions, oldID)
		return ErrInvalidRefreshSession
	}

	if newSession.ID == "" ||
		newSession.ID == oldID ||
		newSession.UserID != oldSession.UserID ||
		!newSession.ExpiresAt.After(now) {
		return ErrInvalidRefreshSession
	}

	if _, exists := r.sessions[newSession.ID]; exists {
		return ErrRefreshSessionConflict
	}
	delete(r.sessions, oldID)
	r.sessions[newSession.ID] = newSession
	return nil
}
