package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const (
	subject    = "guestbook.entry.created"
	streamName = "GUESTBOOK"
	durable    = "like-service"
	knownKey   = "likes:known-entries"
	countKey   = "likes:count"
)

type EntryCreated struct {
	ID string `json:"id"`
}

type Store interface {
	Remember(ctx context.Context, entryID string) error
	Known(ctx context.Context, entryID string) (bool, error)
	Like(ctx context.Context, entryID string) (int64, error)
	All(ctx context.Context) (map[string]int64, error)
	Ping(ctx context.Context) error
}

type service struct {
	store     Store
	log       *slog.Logger
	connected func() bool
}

// handleEvent records a known entry ID; it returns false when the event should be redelivered.
func (s *service) handleEvent(data []byte) bool {
	var ev EntryCreated
	if err := json.Unmarshal(data, &ev); err != nil || ev.ID == "" {
		s.log.Warn("ignoring malformed event", "err", err)
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.store.Remember(ctx, ev.ID); err != nil {
		s.log.Error("remember entry", "id", ev.ID, "err", err)
		return false
	}
	s.log.Info("entry registered", "id", ev.ID)
	return true
}

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/likes", s.listLikes)
	mux.HandleFunc("POST /api/likes/{id}", s.like)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if !s.connected() || s.store.Ping(ctx) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	return mux
}

func (s *service) listLikes(w http.ResponseWriter, r *http.Request) {
	likes, err := s.store.All(r.Context())
	if err != nil {
		s.log.Error("list likes", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "like storage unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]map[string]int64{"likes": likes})
}

func (s *service) like(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	known, err := s.store.Known(r.Context(), id)
	if err != nil {
		s.log.Error("check entry", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "like storage unavailable"})
		return
	}
	if !known {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "entry not found"})
		return
	}
	n, err := s.store.Like(r.Context(), id)
	if err != nil {
		s.log.Error("like", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "like storage unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "likes": n})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
