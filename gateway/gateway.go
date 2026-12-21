package gateway

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"time"

	"simple-gateway/config"
)

// New builds an http.Handler that reverse-proxies each route prefix
// to its healthy backends.
func New(ctx context.Context, routes []config.Route, apiKey string) (http.Handler, error) {
	mux := http.NewServeMux()

	for _, rt := range routes {
		if len(rt.Targets) == 0 {
			return nil, fmt.Errorf("route %q has no targets", rt.Prefix)
		}

		p, err := newPool(rt.Targets)
		if err != nil {
			return nil, fmt.Errorf("route %q: %w", rt.Prefix, err)
		}
		p.startHealthChecks(ctx, 10*time.Second)

		proxy := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				b := pr.In.Context().Value(backendkey{}).(*backend)
				pr.SetURL(b.url)
				pr.SetXForwarded()
			},
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				log.Printf("proxy error for %s: %v", r.URL.Path, err)
				http.Error(w, "bad gateway", http.StatusBadGateway)
			},
		}

		// /users/42 -> backend receives /42
		mux.Handle(rt.Prefix+"/", http.StripPrefix(rt.Prefix, p.handler(proxy)))
		log.Printf("route %s -> %v", rt.Prefix, rt.Targets)
	}

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return logging(rateLimit(60, time.Minute, requireApiKey(apiKey, mux))), nil
}

// New builds an http.Handler that reverse-proxies each route prefix
// to its backend service.

/* func New(routes []config.Route, apiKey string) (http.Handler, error) {
	mux := http.NewServeMux()

	for _, rt := range routes {
		if len(rt.Targets) == 0 {
			return nil, fmt.Errorf("route %q has no targets", rt.Prefix)
		}

		targets := make([]*url.URL, 0, len(rt.Targets))
		for _, rt := range routes {
	if len(rt.Targets) == 0 {
		return nil, fmt.Errorf("route %q has no targets", rt.Prefix)
	}

	p, err := newPool(rt.Targets)
	if err != nil {
		return nil, fmt.Errorf("route %q: %w", rt.Prefix, err)
	}
	p.startHealthChecks(10 * time.Second)

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			b := pr.In.Context().Value(backendKey{}).(*backend)
			pr.SetURL(b.url)
			pr.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("proxy error for %s: %v", r.URL.Path, err)
			http.Error(w, "bad gateway", http.StatusBadGateway)
		},
	}

	// /users/42 -> backend receives /42
	mux.Handle(rt.Prefix+"/", http.StripPrefix(rt.Prefix, p.handler(proxy)))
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
} */
