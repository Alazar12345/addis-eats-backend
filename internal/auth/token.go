package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

const (
	Issuer         = "addis-eats-api"
	Audience       = "addis-eats-clients"
	AccessTokenTTL = 15 * time.Minute
	RefreshTTL     = 7 * 24 * time.Hour
)

var ErrInvalidToken = errors.New("invalid or expired token")

type Claims struct {
	Subject string
	Role    user.Role
}

type Manager struct {
	secret []byte
	tokens *RefreshStore
}

func NewManager(secret string, tokens *RefreshStore) (*Manager, error) {
	if len(secret) < 16 {
		return nil, errors.New("JWT_SECRET must be at least 16 characters")
	}
	return &Manager{
		secret: []byte(secret),
		tokens: tokens,
	}, nil
}

func (m *Manager) NewAccessToken(u user.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": string(u.Role),
		"iss":  Issuer,
		"aud":  Audience,
		"iat":  now.Unix(),
		"nbf":  now.Unix(),
		"exp":  now.Add(AccessTokenTTL).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(m.secret)
}

func (m *Manager) NewPair(u user.User) (access string, refresh string, err error) {
	access, err = m.NewAccessToken(u)
	if err != nil {
		return "", "", err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	refresh = "rt_" + hex.EncodeToString(raw)

	m.tokens.Save(refresh, u.ID, time.Now().Add(RefreshTTL))
	return access, refresh, nil
}

func (m *Manager) Verify(raw string) (Claims, error) {
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil || !tok.Valid {
		return Claims{}, ErrInvalidToken
	}

	mapClaims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}

	sub, err := mapClaims.GetSubject()
	if err != nil || sub == "" {
		return Claims{}, ErrInvalidToken
	}

	roleStr, _ := mapClaims["role"].(string)
	if roleStr == "" {
		return Claims{}, ErrInvalidToken
	}

	return Claims{
		Subject: sub,
		Role:    user.Role(roleStr),
	}, nil
}
