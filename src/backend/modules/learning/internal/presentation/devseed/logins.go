package devseed

import (
	"context"
	"sync"
	"time"
)

// Logins signs each account in at most once per MaxAge during a seed run: Keycloak brute-force protection and
// portal_login_rate count every login, while a portal access token lives 5 minutes (realm accessTokenLifespan). Token
// returns the cached token of a user while it is younger than MaxAge and signs in again otherwise; Fresh always signs
// in again (retry after 401). Tokens only live in memory.
type Logins struct {
	Login  func(ctx context.Context, username string) (string, error)
	MaxAge time.Duration    // default 4 minutes
	Now    func() time.Time // default time.Now
	mu     sync.Mutex
	cache  map[string]cachedLogin
}

type cachedLogin struct {
	token string
	at    time.Time
}

// Token returns a token of username, signing in only when the cached one is missing or older than MaxAge.
func (l *Logins) Token(ctx context.Context, username string) (string, error) {
	l.mu.Lock()
	c, ok := l.cache[username]
	l.mu.Unlock()
	if ok && l.now().Sub(c.at) < l.maxAge() {
		return c.token, nil
	}
	return l.Fresh(ctx, username)
}

// Fresh signs username in again and caches the new token.
func (l *Logins) Fresh(ctx context.Context, username string) (string, error) {
	tok, err := l.Login(ctx, username)
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cache == nil {
		l.cache = map[string]cachedLogin{}
	}
	l.cache[username] = cachedLogin{token: tok, at: l.now()}
	return tok, nil
}

func (l *Logins) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Logins) maxAge() time.Duration {
	if l.MaxAge > 0 {
		return l.MaxAge
	}
	return 4 * time.Minute
}
