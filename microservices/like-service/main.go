// like-service owns like counters in its own Redis and learns about entries from NATS events.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"
)

type redisStore struct{ rdb *redis.Client }

func (s *redisStore) Remember(ctx context.Context, id string) error {
	return s.rdb.SAdd(ctx, knownKey, id).Err()
}

func (s *redisStore) Known(ctx context.Context, id string) (bool, error) {
	return s.rdb.SIsMember(ctx, knownKey, id).Result()
}

func (s *redisStore) Like(ctx context.Context, id string) (int64, error) {
	return s.rdb.HIncrBy(ctx, countKey, id, 1).Result()
}

func (s *redisStore) All(ctx context.Context) (map[string]int64, error) {
	raw, err := s.rdb.HGetAll(ctx, countKey).Result()
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(raw))
	for id, v := range raw {
		n, _ := strconv.ParseInt(v, 10, 64)
		out[id] = n
	}
	return out, nil
}

func (s *redisStore) Ping(ctx context.Context) error { return s.rdb.Ping(ctx).Err() }

func startConsumer(ctx context.Context, js jetstream.JetStream) (jetstream.Consumer, error) {
	var lastErr error
	for i := 0; i < 30; i++ {
		_, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:     streamName,
			Subjects: []string{"guestbook.>"},
			Storage:  jetstream.FileStorage,
			MaxAge:   7 * 24 * time.Hour,
		})
		if err == nil {
			return js.CreateOrUpdateConsumer(ctx, streamName, jetstream.ConsumerConfig{
				Durable:       durable,
				FilterSubject: subject,
				AckPolicy:     jetstream.AckExplicitPolicy,
				DeliverPolicy: jetstream.DeliverAllPolicy,
			})
		}
		lastErr = err
		time.Sleep(2 * time.Second)
	}
	return nil, lastErr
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
		nats.Name("like-service"), nats.MaxReconnects(-1), nats.RetryOnFailedConnect(true))
	if err != nil {
		log.Error("connect NATS", "err", err)
		os.Exit(1)
	}
	defer nc.Drain()

	svc := &service{
		store:     &redisStore{rdb: redis.NewClient(&redis.Options{Addr: getenv("REDIS_ADDR", "like-redis:6379")})},
		log:       log,
		connected: nc.IsConnected,
	}
	js, err := jetstream.New(nc)
	if err != nil {
		log.Error("JetStream", "err", err)
		os.Exit(1)
	}
	cons, err := startConsumer(context.Background(), js)
	if err != nil {
		log.Error("consumer", "err", err)
		os.Exit(1)
	}
	cc, err := cons.Consume(func(m jetstream.Msg) {
		if svc.handleEvent(m.Data()) {
			_ = m.Ack()
		} else {
			_ = m.NakWithDelay(2 * time.Second)
		}
	})
	if err != nil {
		log.Error("consume", "err", err)
		os.Exit(1)
	}
	defer cc.Stop()

	srv := &http.Server{Addr: ":" + getenv("PORT", "8082"), Handler: svc.routes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("like-service listening", "addr", srv.Addr, "subject", subject)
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
