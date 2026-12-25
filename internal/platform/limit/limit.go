// Package limit counts how often each address asks for something.
package limit

import (
	"sync"
	"time"
)

// Limit lets each address ask a number of times in each stretch of time.
type Limit struct {
	Most  int
	Every time.Duration

	mu     sync.Mutex
	turn   int64
	visits map[string]int
}

// Over counts one more visit and reports whether it is one too many.
func (l *Limit) Over(address string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now := time.Now().UnixNano() / int64(l.Every); now != l.turn || l.visits == nil {
		l.turn, l.visits = now, map[string]int{}
	}
	l.visits[address]++
	return l.visits[address] > l.Most
}
