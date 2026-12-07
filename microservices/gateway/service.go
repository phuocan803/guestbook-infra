package main

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// route maps a URL prefix to the service that owns it.
type route struct {
	prefix string
	target *url.URL
}

func newHandler(routes []route, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range routes {
		proxy := httputil.NewSingleHostReverseProxy(rt.target)
		name := rt.target.Host
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Error("upstream unavailable", "service", name, "path", r.URL.Path, "err", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(`{"error":"` + name + ` unavailable"}`))
		}
		mux.Handle(rt.prefix, proxy)
		if !strings.HasSuffix(rt.prefix, "/") {
			mux.Handle(rt.prefix+"/", proxy)
		}
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	return mux
}
