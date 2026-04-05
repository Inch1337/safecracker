package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"safecracker/bot"
	"safecracker/config"
	"safecracker/control"
	"safecracker/state"
	"safecracker/storage"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	appState := state.New(cfg.BotPrefix, cfg.CodeLength)
	store := storage.NewRedisStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := store.Ping(ctx); err != nil {
		logger.Error("Failed to connect to redis", "error", err)
		os.Exit(1)
	}

	sb := bot.New(cfg, appState, store, logger)

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	if cfg.LocalControlAddr != "" {
		go func() {
			if err := control.Run(rootCtx, cfg.LocalControlAddr, cfg.LocalControlToken, sb, logger); err != nil {
				logger.Error("Local control server error", "error", err)
			}
		}()
	}

	go func() {
		if err := sb.Connect(); err != nil {
			logger.Error("Twitch client stopped with error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("SafeCracker Bot started",
		"channel", cfg.TwitchChannel,
		"admin", cfg.AdminUsername,
		"code_length", cfg.CodeLength,
		"auto_start", cfg.AutoStartGenerator,
		"local_control", cfg.LocalControlAddr != "",
	)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	logger.Info("Shutdown signal received")
	rootCancel()
	sb.StopGenerator()
	sb.Disconnect()
	if err := store.Close(); err != nil {
		logger.Error("Failed to close redis", "error", err)
	}
	logger.Info("SafeCracker Bot stopped")
}
