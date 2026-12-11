package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func doRequest(h http.Handler, ip string) int {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = ip + ":5555"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestRateLimitBlocksAfterLimit(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := rateLimit(3, time.Minute, ok)

	for i := 1; i <= 5; i++ {
		want := http.StatusOK
		if i > 3 {
			want = http.StatusTooManyRequests
		}
		if got := doRequest(h, "1.2.3.4"); got != want {
			t.Fatalf("request %d: got %d, want %d", i, got, want)
		}
	}
}

func TestRateLimitIsPerIp(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := rateLimit(1, time.Minute, ok)

	doRequest(h, "1.2.3.4")
	if got := doRequest(h, "1.2.3.4"); got != http.StatusTooManyRequests {
		t.Fatalf("same IP: got %d, want 429", got)
	}
	if got := doRequest(h, "5.6.7.8"); got != http.StatusOK {
		t.Fatalf("different IP: got %d, want 200", got)
	}
}
