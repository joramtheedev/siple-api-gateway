package gateway

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
)

type backend struct {
	url   *url.URL
	alive atomic.Bool
}

type backendkey struct{}

// pool is the set of backends for one route.
type pool struct {
	backends []*backend
	counter  atomic.Uint64
}

func newPool(targets []string) (*pool, error) {
	p := &pool{}
	for _, raw := range targets {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		b := &backend{url: u}
		b.alive.Store(true) // assume healthy unity a check says otherwise
		p.backends = append(p.backends, b)
	}
	return p, nil
}

// nextreturns the next alive backend in round-robin order, or nil if all are down.
func (p *pool) next() *backend {
	n := uint64(len(p.backends))
	start := p.counter.Add(1) - 1
	for i := uint64(0); i < n; i++ {
		b := p.backends[(start+i)%n]
		if b.alive.Load() {
			return b
		}
	}
	return nil
}

// handler picks a backend, stores it in the request context for the proxy's
// Rewrite function to read, or answers 503 if every backend is down.
func (p *pool) handler(proxy http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := p.next()
		if b == nil {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), backendkey{}, b)
		proxy.ServeHTTP(w, r.WithContext(ctx))
	})
}

// startHealthChecks pings every backend's /health on an interval
// until ctx is cancelled.
func (p *pool) startHealthChecks(ctx context.Context, interval time.Duration) {
	client := &http.Client{Timeout: 2 * time.Second}
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for _, b := range p.backends {
					ok := false
					req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.url.JoinPath("/health").String(), nil)
					if err == nil {
						if resp, err := client.Do(req); err == nil {
							ok = resp.StatusCode < 500
							resp.Body.Close()
						}
					}
					if ctx.Err() != nil {
						return // shutting down, don't mark backends dead because of it
					}
					if was := b.alive.Swap(ok); was != ok {
						log.Printf("backend %s alive=%v", b.url, ok)
					}
				}
			}
		}
	}()
}
