package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter_BurstThenRefill(t *testing.T) {
	now := time.Unix(0, 0)
	l := newRateLimiter(60, 3, func() time.Time { return now })
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("request %d should pass within burst", i)
		}
	}
	if ok, wait := l.Allow("k"); ok || wait <= 0 {
		t.Fatalf("4th request should be limited, got ok=%v wait=%v", ok, wait)
	}
	now = now.Add(time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("one token should refill after a second at 60/min")
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must not share a bucket")
	}
}

func TestRateLimiter_MiddlewareReturns429AndSkipsReads(t *testing.T) {
	l := newRateLimiter(1, 1, time.Now)
	h := l.Limit(IsWrite)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	do := func(method string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/x", nil)
		req.RemoteAddr = "1.2.3.4:5"
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := do(http.MethodPost); c != 204 {
		t.Fatalf("first write: got %d", c)
	}
	if c := do(http.MethodPost); c != http.StatusTooManyRequests {
		t.Fatalf("second write: got %d, want 429", c)
	}
	if c := do(http.MethodGet); c != 204 {
		t.Fatalf("reads are not limited: got %d", c)
	}
}
