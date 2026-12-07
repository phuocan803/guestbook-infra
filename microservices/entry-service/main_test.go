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
	"time"
)

type fakeStore struct {
	items []Entry
	err   error
}

func (f *fakeStore) Add(_ context.Context, e Entry) error {
	if f.err != nil {
		return f.err
	}
	f.items = append(f.items, e)
	return nil
}
func (f *fakeStore) List(context.Context) ([]Entry, error) {
	return append([]Entry{}, f.items...), f.err
}
func (f *fakeStore) Ping(context.Context) error { return f.err }

type fakePublisher struct {
	sent []Entry
	err  error
}

func (f *fakePublisher) Publish(e Entry) error {
	f.sent = append(f.sent, e)
	return f.err
}

func newTestServer(st Store, p Publisher) http.Handler {
	return (&server{
		store: st, events: p,
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		now: func() time.Time { return time.Date(2026, 12, 7, 7, 0, 0, 0, time.UTC) },
	}).routes()
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestAddSavesAndPublishes(t *testing.T) {
	st, pub := &fakeStore{}, &fakePublisher{}
	h := newTestServer(st, pub)
	if rec := do(h, "POST", "/api/entries", `{"message":"  hello EKS "}`); rec.Code != http.StatusCreated {
		t.Fatalf("POST = %d %s", rec.Code, rec.Body)
	}
	if len(st.items) != 1 || len(pub.sent) != 1 || pub.sent[0].ID != st.items[0].ID || st.items[0].Message != "hello EKS" {
		t.Fatalf("store=%+v events=%+v", st.items, pub.sent)
	}
	rec := do(h, "GET", "/api/entries", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"message":"hello EKS"`) {
		t.Fatalf("GET = %d %s", rec.Code, rec.Body)
	}
}

func TestValidation(t *testing.T) {
	st, pub := &fakeStore{}, &fakePublisher{}
	h := newTestServer(st, pub)
	for name, body := range map[string]string{
		"blank":    `{"message":"   "}`,
		"too long": `{"message":"` + strings.Repeat("a", 281) + `"}`,
	} {
		if rec := do(h, "POST", "/api/entries", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", name, rec.Code)
		}
	}
	if len(st.items) != 0 || len(pub.sent) != 0 {
		t.Fatalf("invalid input was saved or published")
	}
}

func TestBrokerDownStillSaves(t *testing.T) {
	st := &fakeStore{}
	rec := do(newTestServer(st, &fakePublisher{err: errors.New("nats down")}), "POST", "/api/entries", `{"message":"hi"}`)
	if rec.Code != http.StatusCreated || len(st.items) != 1 {
		t.Fatalf("status=%d saved=%d", rec.Code, len(st.items))
	}
}

func TestStorageDown(t *testing.T) {
	h := newTestServer(&fakeStore{err: errors.New("down")}, &fakePublisher{})
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/entries", ""},
		{"POST", "/api/entries", `{"message":"hi"}`},
		{"GET", "/readyz", ""},
	} {
		if rec := do(h, c.method, c.path, c.body); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: status = %d", c.method, c.path, rec.Code)
		}
	}
}

func TestBadJSONAndHealth(t *testing.T) {
	h := newTestServer(&fakeStore{}, &fakePublisher{})
	if rec := do(h, "POST", "/api/entries", "nope"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad JSON = %d", rec.Code)
	}
	for _, p := range []string{"/healthz", "/readyz"} {
		if rec := do(h, "GET", p, ""); rec.Code != http.StatusOK {
			t.Errorf("%s = %d", p, rec.Code)
		}
	}
}
