package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestServesStaticFiles(t *testing.T) {
	for path, want := range map[string]string{
		"/":          "Guestbook",
		"/app.js":    "/api/likes",
		"/style.css": "font-family",
	} {
		rec := get(path)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s = %d, missing %q", path, rec.Code, want)
		}
	}
}

func TestHealthAndNotFound(t *testing.T) {
	if rec := get("/healthz"); rec.Code != http.StatusOK {
		t.Errorf("healthz = %d", rec.Code)
	}
	if rec := get("/nope.html"); rec.Code != http.StatusNotFound {
		t.Errorf("missing file = %d", rec.Code)
	}
}
