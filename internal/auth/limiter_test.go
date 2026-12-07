package auth

import (
	"testing"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := newLoginLimiter(2, 4, time.Minute)
	l.now = func() time.Time { return now }

	allowed := func(ip, email string) bool {
		_, ok := l.reserve(ip, email)
		return ok
	}

	if !allowed("1.1.1.1", "a@x.com") || !allowed("1.1.1.1", "a@x.com") {
		t.Fatal("first attempts must be allowed")
	}
	wait, ok := l.reserve("1.1.1.1", "a@x.com")
	if ok || wait != time.Minute {
		t.Fatalf("third attempt: ok=%v wait=%v", ok, wait)
	}
	if !allowed("2.2.2.2", "a@x.com") {
		t.Error("another address must not be locked out of the same account")
	}
	if !allowed("1.1.1.1", "b@x.com") || !allowed("1.1.1.1", "c@x.com") {
		t.Fatal("other accounts are allowed until the address limit")
	}
	if allowed("1.1.1.1", "d@x.com") {
		t.Error("address limit must apply across accounts")
	}

	now = now.Add(time.Minute)
	if !allowed("1.1.1.1", "a@x.com") {
		t.Error("window must expire")
	}
	for range 10 {
		l.succeed("1.1.1.1", "a@x.com")
		if !allowed("1.1.1.1", "a@x.com") {
			t.Fatal("successful logins must not accumulate")
		}
	}
}
