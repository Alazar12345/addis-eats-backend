package user

import (
	"errors"
	"sync"

	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound = errors.New("user not found")
)

var dummyHash []byte

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-constant-time-password"), bcrypt.DefaultCost)
	if err == nil {
		dummyHash = h
	}
}

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

type User struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Phone        order.Phone `json:"-"`
	Role         Role        `json:"role"`
	PasswordHash []byte      `json:"-"`
}

func (u User) PasswordMatches(plaintext string) bool {
	return bcrypt.CompareHashAndPassword(u.PasswordHash, []byte(plaintext)) == nil
}

func CheckDummyPassword(plaintext string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plaintext))
}

type Store struct {
	mu      sync.RWMutex
	byID    map[string]User
	byPhone map[string]string
}

func NewStore() *Store {
	return &Store{
		byID:    make(map[string]User),
		byPhone: make(map[string]string),
	}
}

func (s *Store) Add(u User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[u.ID] = u
	s.byPhone[string(u.Phone)] = u.ID
}

func (s *Store) ByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (s *Store) ByPhone(normalizedPhone string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byPhone[normalizedPhone]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.byID[id], nil
}

func (s *Store) Seed() error {
	seeds := []struct {
		id    string
		name  string
		phone string
		role  Role
		pass  string
	}{
		{"u-almaz", "Almaz", "0911223344", RoleCustomer, "customer123"},
		{"u-dawit", "Dawit", "0922334455", RoleCourier, "courier123"},
		{"u-kategna", "Kategna", "0933445566", RoleRestaurant, "restaurant123"},
	}

	for _, sd := range seeds {
		hash, err := bcrypt.GenerateFromPassword([]byte(sd.pass), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		s.Add(User{
			ID:           sd.id,
			Name:         sd.name,
			Phone:        order.Phone(sd.phone),
			Role:         sd.role,
			PasswordHash: hash,
		})
	}
	return nil
}
