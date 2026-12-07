package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func echo(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(name + " " + r.Method + " " + r.URL.Path))
	}))
}

func TestRoutesToOwningService(t *testing.T) {
	entry, like := echo("entry"), echo("like")
	defer entry.Close()
	defer like.Close()
	eu, _ := url.Parse(entry.URL)
	su, _ := url.Parse(like.URL)
	h := newHandler([]route{{"/api/entries", eu}, {"/api/likes", su}}, quiet)

	for path, want := range map[string]string{
		"/api/entries": "entry POST /api/entries",
		"/api/likes":   "like POST /api/likes",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader(`{}`)))
		if rec.Body.String() != want {
			t.Errorf("%s -> %q, want %q", path, rec.Body.String(), want)
		}
	}
}

func TestUpstreamDownGives502(t *testing.T) {
	dead, _ := url.Parse("http://127.0.0.1:1")
	h := newHandler([]route{{"/api/likes", dead}}, quiet)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/likes", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestWebAndHealth(t *testing.T) {
	web := echo("web")
	defer web.Close()
	wu, _ := url.Parse(web.URL)
	h := newHandler([]route{{"/", wu}}, quiet)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/app.js", nil))
	if rec.Body.String() != "web GET /app.js" {
		t.Fatalf("GET /app.js -> %q", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}
