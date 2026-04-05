package bot

import (
	"context"
	"log/slog"
	"math/rand"
	"regexp"
	"sync"
	"time"

	twitch "github.com/gempir/go-twitch-irc/v4"

	"safecracker/config"
	"safecracker/state"
	"safecracker/storage"
)

type Bot struct {
	client *twitch.Client
	cfg    config.Config
	state  *state.AppState
	store  *storage.RedisStore
	log    *slog.Logger
	rng    *rand.Rand
	reFail *regexp.Regexp

	genMu     sync.Mutex
	genCancel context.CancelFunc
}

func New(cfg config.Config, appState *state.AppState, store *storage.RedisStore, logger *slog.Logger) *Bot {
	client := twitch.NewClient(cfg.TwitchUsername, cfg.TwitchOAuth)
	client.Join(cfg.TwitchChannel)

	b := &Bot{
		client: client,
		cfg:    cfg,
		state:  appState,
		store:  store,
		log:    logger,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
		reFail: regexp.MustCompile(`^@(\w+)\s+versucht\s+mit\s+(\d+)\s+den\s+Safe\s+zu\s+knacken.*falsch`),
	}

	client.OnConnect(func() {
		b.log.Info("Connected to Twitch IRC", "user", cfg.TwitchUsername, "channel", cfg.TwitchChannel)
		if cfg.AutoStartGenerator {
			b.StartGenerator()
		}
	})

	b.registerListeners()
	return b
}

func (b *Bot) Connect() error {
	return b.client.Connect()
}

func (b *Bot) Disconnect() {
	b.client.Disconnect()
}

func (b *Bot) StartGenerator() {
	b.genMu.Lock()
	defer b.genMu.Unlock()

	if b.state.IsRunning() {
		b.log.Info("Generator is already running")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	b.genCancel = cancel
	b.state.SetRunning(true)
	go b.runGenerator(ctx)
	go b.runProgress(ctx)
	b.log.Info("Generator started")
}

func (b *Bot) StopGenerator() {
	b.genMu.Lock()
	defer b.genMu.Unlock()

	if !b.state.IsRunning() {
		b.log.Info("Generator is already stopped")
		return
	}

	b.state.SetRunning(false)
	if b.genCancel != nil {
		b.genCancel()
		b.genCancel = nil
	}
	b.log.Info("Generator stopped")
}
