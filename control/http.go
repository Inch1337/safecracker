package control

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"safecracker/bot"
	"strings"
	"time"
)

func onlyMethod(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func Run(ctx context.Context, addr, token string, b *bot.Bot, log *slog.Logger) error {
	if addr == "" || token == "" {
		return errors.New("control: addr and token required")
	}

	mux := http.NewServeMux()

	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !authorize(r, token) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("/v1/status", auth(onlyMethod(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		payload, err := b.StatusPayload(r.Context())
		if err != nil {
			http.Error(w, "redis error", http.StatusInternalServerError)
			log.Error("local control status", "error", err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(payload)
	})))

	mux.HandleFunc("/v1/start", auth(onlyMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		b.StartGenerator()
		w.WriteHeader(http.StatusNoContent)
	})))

	mux.HandleFunc("/v1/stop", auth(onlyMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		b.StopGenerator()
		w.WriteHeader(http.StatusNoContent)
	})))

	mux.HandleFunc("/v1/clear", auth(onlyMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		if err := b.ClearCodesCurrent(r.Context()); err != nil {
			http.Error(w, "redis error", http.StatusInternalServerError)
			log.Error("local control clear", "error", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})))

	mux.HandleFunc("/v1/len", auth(onlyMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(r.URL.Query().Get("length"))
		if raw == "" {
			http.Error(w, "missing length", http.StatusBadRequest)
			return
		}
		if err := b.AdminLenFromString(raw); err != nil {
			http.Error(w, "invalid length (use 3-5)", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})))

	mux.HandleFunc("/v1/prefix", auth(onlyMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		prefix := strings.TrimSpace(r.URL.Query().Get("prefix"))
		if prefix == "" {
			http.Error(w, "missing prefix", http.StatusBadRequest)
			return
		}
		b.AdminSetPrefix(prefix)
		w.WriteHeader(http.StatusNoContent)
	})))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("Local control listening (not visible in Twitch chat)", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return nil
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func authorize(r *http.Request, token string) bool {
	got := strings.TrimSpace(r.Header.Get("X-Control-Token"))
	if got == "" {
		got = strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Authorization")), "Bearer ")
		got = strings.TrimSpace(got)
	}
	if len(got) != len(token) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}
