package security

import (
	"testing"
	"time"
)

func TestIPLimiterAllowsUpToLimit(t *testing.T) {
	limiter := NewIPLimiter(10, time.Minute)
	now := time.Now()
	for i := 1; i <= 10; i++ {
		if !limiter.AllowAt("203.0.113.9", now) {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	if limiter.AllowAt("203.0.113.9", now) {
		t.Fatal("request 11 should be rate limited")
	}
}

func TestIPLimiterWindowSlides(t *testing.T) {
	limiter := NewIPLimiter(2, time.Minute)
	start := time.Now()
	if !limiter.AllowAt("ip", start) || !limiter.AllowAt("ip", start.Add(30*time.Second)) {
		t.Fatal("first two requests should be allowed")
	}
	if limiter.AllowAt("ip", start.Add(59*time.Second)) {
		t.Fatal("third request inside the window should be blocked")
	}
	if !limiter.AllowAt("ip", start.Add(61*time.Second)) {
		t.Fatal("request after the window should be allowed")
	}
}

func TestIPLimiterKeysAreIndependent(t *testing.T) {
	limiter := NewIPLimiter(1, time.Minute)
	now := time.Now()
	if !limiter.AllowAt("a", now) {
		t.Fatal("first request for a should be allowed")
	}
	if limiter.AllowAt("a", now) {
		t.Fatal("second request for a should be blocked")
	}
	if !limiter.AllowAt("b", now) {
		t.Fatal("first request for b should be allowed")
	}
}
