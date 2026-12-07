package auth

import (
	"log"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	defaultMaxAttempts      = 5
	defaultMaxAttemptsPerIP = 20
	defaultWindowMinutes    = 15
	pruneThreshold          = 10000
)

type attempts struct {
	count   int
	resetAt time.Time
}

type loginLimiter struct {
	mu         sync.Mutex
	maxPerPair int
	maxPerIP   int
	window     time.Duration
	now        func() time.Time
	seen       map[string]*attempts
}

var limiter = newLoginLimiter(defaultMaxAttempts, defaultMaxAttemptsPerIP, defaultWindowMinutes*time.Minute)

func newLoginLimiter(maxPerPair, maxPerIP int, window time.Duration) *loginLimiter {
	return &loginLimiter{maxPerPair: maxPerPair, maxPerIP: maxPerIP, window: window, now: time.Now, seen: map[string]*attempts{}}
}

func InitLoginLimiter() {
	limiter = newLoginLimiter(
		positiveEnv("LOGIN_MAX_ATTEMPTS", defaultMaxAttempts),
		positiveEnv("LOGIN_MAX_ATTEMPTS_PER_IP", defaultMaxAttemptsPerIP),
		time.Duration(positiveEnv("LOGIN_WINDOW_MINUTES", defaultWindowMinutes))*time.Minute,
	)
}

func positiveEnv(name string, fallback int) int {
	text := os.Getenv(name)
	if text == "" {
		return fallback
	}
	value, err := strconv.Atoi(text)
	if err != nil || value <= 0 {
		log.Fatalf("%s must be a positive integer, got %q", name, text)
	}
	return value
}

func pairKey(ip, email string) string { return ip + "|" + email }

func (l *loginLimiter) reserve(ip, email string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.prune(now)
	pair := l.entry(pairKey(ip, email), now)
	address := l.entry(ip, now)
	if pair.count >= l.maxPerPair {
		return pair.resetAt.Sub(now), false
	}
	if address.count >= l.maxPerIP {
		return address.resetAt.Sub(now), false
	}
	pair.count++
	address.count++
	return 0, true
}

func (l *loginLimiter) succeed(ip, email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, pairKey(ip, email))
	if address, ok := l.seen[ip]; ok && address.count > 0 {
		address.count--
	}
}

func (l *loginLimiter) entry(key string, now time.Time) *attempts {
	found, ok := l.seen[key]
	if !ok || !now.Before(found.resetAt) {
		found = &attempts{resetAt: now.Add(l.window)}
		l.seen[key] = found
	}
	return found
}

func (l *loginLimiter) prune(now time.Time) {
	if len(l.seen) < pruneThreshold {
		return
	}
	for key, found := range l.seen {
		if !now.Before(found.resetAt) {
			delete(l.seen, key)
		}
	}
}
