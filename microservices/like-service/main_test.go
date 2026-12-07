package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	known  map[string]bool
	counts map[string]int64
	err    error
}

func newFake() *fakeStore { return &fakeStore{known: map[string]bool{}, counts: map[string]int64{}} }

func (f *fakeStore) Remember(_ context.Context, id string) error {
	if f.err != nil {
		return f.err
	}
	f.known[id] = true
	return nil
}
func (f *fakeStore) Known(_ context.Context, id string) (bool, error) { return f.known[id], f.err }
func (f *fakeStore) Like(_ context.Context, id string) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.counts[id]++
	return f.counts[id], nil
}
func (f *fakeStore) All(context.Context) (map[string]int64, error) { return f.counts, f.err }
func (f *fakeStore) Ping(context.Context) error                    { return f.err }

func newSvc(st Store, connected bool) *service {
	return &service{store: st, log: slog.New(slog.NewTextHandler(io.Discard, nil)), connected: func() bool { return connected }}
}

func do(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestLikeKnownEntry(t *testing.T) {
	s := newSvc(newFake(), true)
	s.handleEvent([]byte(`{"id":"abc","message":"hi"}`))
	h := s.routes()
	do(h, "POST", "/api/likes/abc")
	rec := do(h, "POST", "/api/likes/abc")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"likes":2`) {
		t.Fatalf("like = %d %s", rec.Code, rec.Body)
	}
	rec = do(h, "GET", "/api/likes")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"likes\":{\"abc\":2}}\n" {
		t.Fatalf("list = %d %q", rec.Code, rec.Body)
	}
}

func TestUnknownEntryIs404(t *testing.T) {
	if rec := do(newSvc(newFake(), true).routes(), "POST", "/api/likes/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestMalformedEventsIgnored(t *testing.T) {
	st := newFake()
	s := newSvc(st, true)
	if !s.handleEvent([]byte(`not json`)) || !s.handleEvent([]byte(`{"message":"no id"}`)) {
		t.Error("malformed events must be acked, not redelivered")
	}
	if len(st.known) != 0 {
		t.Fatalf("known = %v", st.known)
	}
}

func TestStoreDown(t *testing.T) {
	st := newFake()
	st.err = errors.New("down")
	s := newSvc(st, true)
	if s.handleEvent([]byte(`{"id":"x"}`)) {
		t.Error("storage error must ask for redelivery")
	}
	h := s.routes()
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/likes"}, {"POST", "/api/likes/x"}, {"GET", "/readyz"},
	} {
		if rec := do(h, c.method, c.path); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s = %d", c.method, c.path, rec.Code)
		}
	}
}

func TestReadinessNeedsNATS(t *testing.T) {
	if rec := do(newSvc(newFake(), false).routes(), "GET", "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("NATS down: readyz = %d", rec.Code)
	}
	if rec := do(newSvc(newFake(), true).routes(), "GET", "/readyz"); rec.Code != http.StatusOK {
		t.Errorf("readyz = %d", rec.Code)
	}
	if rec := do(newSvc(newFake(), false).routes(), "GET", "/healthz"); rec.Code != http.StatusOK {
		t.Errorf("healthz = %d", rec.Code)
	}
}
