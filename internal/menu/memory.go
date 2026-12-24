package menu

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
)

type memoryStore struct {
	mu     sync.RWMutex
	dishes []Dish
}

func NewMemoryStore() *memoryStore {
	return &memoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "Shiro Wot", PriceSantim: 12000, IsFasting: true, Note: "Classic chickpea stew"},
			{ID: "d2", Name: "Beef Tibs", PriceSantim: 25000, IsFasting: false, Note: "Sautéed beef with onions and peppers"},
			{ID: "d3", Name: "Beyaynetu", PriceSantim: 18000, IsFasting: true, Note: "Combination vegetarian platter"},
			{ID: "d4", Name: "Special Kitfo", PriceSantim: 32000, IsFasting: false, Note: "Minced beef with mitmita and niter kibbeh"},
			{ID: "d5", Name: "Doro Wot", PriceSantim: 35000, IsFasting: false, Note: "Traditional chicken stew with boiled egg"},
			{ID: "d6", Name: "Asa Tibs", PriceSantim: 22000, IsFasting: true, Note: "Fried fish cutlets"},
			{ID: "d7", Name: "Firfir", PriceSantim: 15000, IsFasting: true, Note: "Shredded injera in spiced sauce"},
			{ID: "d8", Name: "Gomen besiga", PriceSantim: 20000, IsFasting: false, Note: "Collard greens cooked with beef"},
		},
	}
}

func (s *memoryStore) ETag() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b, _ := json.Marshal(s.dishes)
	sum := sha256.Sum256(b)
	return fmt.Sprintf(`"%x"`, sum[:8])
}

func (s *memoryStore) All() ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dst := make([]Dish, len(s.dishes))
	copy(dst, s.dishes)
	return dst, nil
}

func (s *memoryStore) ByID(id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, ErrNotFound
}

func (s *memoryStore) Filter(q Query) ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.filteredLocked(q), nil
}

func (s *memoryStore) Page(q Query, page, limit int) ([]Dish, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := s.filteredLocked(q)
	total := len(filtered)

	start := (page - 1) * limit
	if start >= total {
		return []Dish{}, total, nil
	}
	end := min(start+limit, total)
	return filtered[start:end], total, nil
}

func (s *memoryStore) CursorPage(q Query, after string, limit int) ([]Dish, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := s.filteredLocked(q)
	start := 0
	if after != "" {
		for i, d := range filtered {
			if d.ID == after {
				start = i + 1
				break
			}
		}
	}

	if start >= len(filtered) {
		return []Dish{}, "", nil
	}

	end := min(start+limit, len(filtered))
	pageItems := filtered[start:end]

	nextCursor := ""
	if end < len(filtered) {
		nextCursor = pageItems[len(pageItems)-1].ID
	}
	return pageItems, nextCursor, nil
}

func (s *memoryStore) filteredLocked(q Query) []Dish {
	result := make([]Dish, 0, len(s.dishes))
	for _, d := range s.dishes {
		if q.Fasting != nil && d.IsFasting != *q.Fasting {
			continue
		}
		result = append(result, d)
	}

	sortField := q.Sort
	if sortField == "" {
		sortField = "name"
	}

	slices.SortFunc(result, func(a, b Dish) int {
		switch sortField {
		case "price":
			return a.PriceSantim - b.PriceSantim
		case "-price":
			return b.PriceSantim - a.PriceSantim
		default:
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
	})

	return result
}

func (s *memoryStore) SetImage(id, key, contentType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.dishes {
		if s.dishes[i].ID == id {
			s.dishes[i].ImageKey = key
			s.dishes[i].ImageType = contentType
			s.dishes[i].ImageURL = "/v1/dishes/" + id + "/image"
			return nil
		}
	}
	return ErrNotFound
}
