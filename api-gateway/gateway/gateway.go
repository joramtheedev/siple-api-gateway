package gateway

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"

	"simple-gateway/config"
)

// New builds an http.Handler that reverse-proxies each route prefix
// to its backend service.
func New(routes []config.Route, apiKey string) (http.Handler, error) {
	mux := http.NewServeMux()

	for _, rt := range routes {
		if len(rt.Targets) == 0 {
			return nil, fmt.Errorf("route %q has no targets", rt.Prefix)
		}

		targets := make([]*url.URL, 0, len(rt.Targets))
		for _, raw := range rt.Targets {
			u, err := url.Parse(raw)
			if err != nil {
				return nil, fmt.Errorf("bad target %q: %w", raw, err)
			}
			targets = append(targets, u)
		}

		var counter atomic.Uint64

		proxy := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				// Pick the next backend in rotation.
				i := (counter.Add(1) - 1) % uint64(len(targets))
				pr.SetURL(targets[i])
				pr.SetXForwarded()
			},
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				log.Printf("proxy error for %s: %v", r.URL.Path, err)
				http.Error(w, "bad gateway", http.StatusBadGateway)
			},
		}

		// /users/42 -> backend receives /42
		mux.Handle(rt.Prefix+"/", http.StripPrefix(rt.Prefix, proxy))
		log.Printf("route %s -> %v", rt.Prefix, rt.Targets)
	}

	return requireAPIKey(apiKey, mux), nil
}

func requireAPIKey(apiKey string, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != apiKey {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
