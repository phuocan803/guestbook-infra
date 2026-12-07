// entry-service owns guestbook entries (Redis master/replica) and publishes entry.created to NATS.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"
)

type redisStore struct{ master, replica *redis.Client }

func (s *redisStore) Add(ctx context.Context, e Entry) error {
	b, _ := json.Marshal(e)
	return s.master.RPush(ctx, listKey, b).Err()
}

func (s *redisStore) List(ctx context.Context) ([]Entry, error) {
	raw, err := s.replica.LRange(ctx, listKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(raw))
	for _, r := range raw {
		var e Entry
		if json.Unmarshal([]byte(r), &e) == nil {
			out = append(out, e)
		}
	}
	return out, nil
}

func (s *redisStore) Ping(ctx context.Context) error {
	if err := s.master.Ping(ctx).Err(); err != nil {
		return err
	}
	return s.replica.Ping(ctx).Err()
}

type natsPublisher struct{ js jetstream.JetStream }

func (p *natsPublisher) Publish(e Entry) error {
	b, _ := json.Marshal(e)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := p.js.Publish(ctx, eventSubject, b, jetstream.WithMsgID(e.ID))
	return err
}

func ensureStream(ctx context.Context, js jetstream.JetStream) error {
	_, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     streamName,
		Subjects: []string{"guestbook.>"},
		Storage:  jetstream.FileStorage,
		MaxAge:   7 * 24 * time.Hour,
	})
	return err
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	nc, err := nats.Connect(getenv("NATS_URL", "nats://nats:4222"),
		nats.Name("entry-service"), nats.MaxReconnects(-1), nats.RetryOnFailedConnect(true))
	if err != nil {
		log.Error("connect NATS", "err", err)
		os.Exit(1)
	}
	defer nc.Drain()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Error("JetStream", "err", err)
		os.Exit(1)
	}
	if err := ensureStream(context.Background(), js); err != nil {
		log.Warn("create stream", "err", err)
	}

	s := &server{
		store: &redisStore{
			master:  redis.NewClient(&redis.Options{Addr: getenv("REDIS_MASTER_ADDR", "redis-master:6379")}),
			replica: redis.NewClient(&redis.Options{Addr: getenv("REDIS_REPLICA_ADDR", "redis-replica:6379")}),
		},
		events: &natsPublisher{js: js},
		log:    log,
		now:    time.Now,
	}
	srv := &http.Server{Addr: ":" + getenv("PORT", "8080"), Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Info("entry-service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	_ = srv.Shutdown(ctx)
}
