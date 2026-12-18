package auth

import (
	"sync"
	"time"
)

const (
	freeAttempts = 5
	baseLockout  = 30 * time.Second
	maxLockout   = 15 * time.Minute
	forgetAfter  = time.Hour
)

// limiter slows repeated failures per client. The first few attempts are free;
// after that each one doubles the wait, up to maxLockout.
//
// Attempts are counted before the password is checked, so parallel requests
// cannot slip past the limit.
type limiter struct {
	mu      sync.Mutex
	clients map[string]*attempts
}

type attempts struct {
	count int
	last  time.Time
	until time.Time
}

func newLimiter() *limiter { return &limiter{clients: map[string]*attempts{}} }

// reserve records an attempt and returns zero, or returns how long to wait.
func (l *limiter) reserve(client string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, a := range l.clients {
		if now.Sub(a.last) > forgetAfter {
			delete(l.clients, k)
		}
	}
	a := l.clients[client]
	if a == nil {
		a = &attempts{}
		l.clients[client] = a
	}
	if wait := a.until.Sub(now); wait > 0 {
		return wait
	}
	a.count++
	a.last = now
	if over := a.count - freeAttempts; over >= 0 {
		a.until = now.Add(min(baseLockout<<min(over, 10), maxLockout))
	}
	return 0
}

func (l *limiter) reset(client string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.clients, client)
}
