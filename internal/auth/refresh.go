package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var ErrRefreshNotFound = errors.New("refresh token not found")

type RefreshRecord struct {
	Hash      string
	UserID    string
	ExpiresAt time.Time
}

type RefreshStore struct {
	mu      sync.Mutex
	records map[string]RefreshRecord
}

func NewRefreshStore() *RefreshStore {
	return &RefreshStore{
		records: make(map[string]RefreshRecord),
	}
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *RefreshStore) Save(raw, userID string, expiresAt time.Time) {
	h := hashToken(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[h] = RefreshRecord{
		Hash:      h,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}
}

func (s *RefreshStore) Lookup(raw string) (RefreshRecord, error) {
	h := hashToken(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[h]
	if !ok {
		return RefreshRecord{}, ErrRefreshNotFound
	}
	return rec, nil
}

func (s *RefreshStore) Delete(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.records, hash)
}

func (s *RefreshStore) DeleteByRaw(raw string) {
	s.Delete(hashToken(raw))
}
