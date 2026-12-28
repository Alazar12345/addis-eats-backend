package ai

import (
	"sync"
	"time"
)

// QuotaGuard enforces a per-user daily call limit and a global daily cap.
type QuotaGuard struct {
	mu           sync.Mutex
	perUserLimit int
	globalLimit  int
	day          string
	perUser      map[string]int
	globalCount  int
}

func NewQuotaGuard(perUserLimit, globalLimit int) *QuotaGuard {
	return &QuotaGuard{
		perUserLimit: perUserLimit,
		globalLimit:  globalLimit,
		day:          time.Now().UTC().Format("2006-01-02"),
		perUser:      make(map[string]int),
	}
}

func (g *QuotaGuard) Allow(userID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	today := time.Now().UTC().Format("2006-01-02")
	if today != g.day {
		g.day = today
		g.perUser = make(map[string]int)
		g.globalCount = 0
	}

	if g.globalLimit > 0 && g.globalCount >= g.globalLimit {
		return false
	}
	if g.perUserLimit > 0 && g.perUser[userID] >= g.perUserLimit {
		return false
	}

	g.globalCount++
	g.perUser[userID]++
	return true
}
