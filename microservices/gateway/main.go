// gateway is the single public entry point; it routes requests by URL prefix.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func mustURL(env, def string, log *slog.Logger) *url.URL {
	v := os.Getenv(env)
	if v == "" {
		v = def
	}
	u, err := url.Parse(v)
	if err != nil || u.Host == "" {
		log.Error("invalid URL", "env", env, "value", v)
		os.Exit(1)
	}
	return u
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	routes := []route{
		{prefix: "/api/entries", target: mustURL("ENTRY_SERVICE_URL", "http://entry-service:8080", log)},
		{prefix: "/api/likes", target: mustURL("LIKE_SERVICE_URL", "http://like-service:8082", log)},
		{prefix: "/", target: mustURL("WEB_URL", "http://web:3001", log)},
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	srv := &http.Server{Addr: ":" + port, Handler: newHandler(routes, log), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Info("gateway listening", "addr", srv.Addr)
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
