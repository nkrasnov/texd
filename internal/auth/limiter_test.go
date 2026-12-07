package auth

import (
	"testing"
	"time"
)

func TestLoginLimiterBlocksAfterMax(t *testing.T) {
	l := NewLoginLimiter(3, time.Minute)
	key := "ip:192.0.2.1"

	for i := 0; i < 3; i++ {
		if l.TooMany(key) {
			t.Fatalf("attempt %d: unexpectedly limited before limit reached", i+1)
		}
		l.Record(key)
	}
	if !l.TooMany(key) {
		t.Error("expected key to be limited after 3 failures")
	}
}

func TestLoginLimiterClear(t *testing.T) {
	l := NewLoginLimiter(1, time.Minute)
	l.Record("user:admin")
	if !l.TooMany("user:admin") {
		t.Fatal("expected limited before clear")
	}
	l.Clear("user:admin")
	if l.TooMany("user:admin") {
		t.Error("expected clear to reset the key")
	}
}

func TestLoginLimiterIndependentKeys(t *testing.T) {
	l := NewLoginLimiter(1, time.Minute)
	l.Record("ip:192.0.2.1")
	if l.TooMany("ip:192.0.2.2") {
		t.Error("a different key should not be limited")
	}
}
