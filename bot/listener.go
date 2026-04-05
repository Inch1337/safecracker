package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	twitch "github.com/gempir/go-twitch-irc/v4"
)

func (b *Bot) registerListeners() {
	b.client.OnPrivateMessage(func(msg twitch.PrivateMessage) {
		b.handlePrivateMessage(msg)
	})
}

func (b *Bot) handlePrivateMessage(msg twitch.PrivateMessage) {
	b.handleFailedAttempt(msg)
	b.handleAdminCommand(msg)
}

func (b *Bot) handleFailedAttempt(msg twitch.PrivateMessage) {
	if !strings.EqualFold(msg.User.Name, "elmuchach0") {
		return
	}

	m := b.reFail.FindStringSubmatch(msg.Message)
	if len(m) != 3 {
		return
	}

	user := m[1]
	code := m[2]
	length := len(code)

	requiredDigitStr := strconv.Itoa(b.cfg.RequiredDigit)
	if !strings.Contains(code, requiredDigitStr) {
		return
	}

	ctx := context.Background()
	if err := b.store.AddCode(ctx, length, b.cfg.RequiredDigit, code); err != nil {
		b.log.Error("Failed to save rejected code", "error", err, "user", user, "code", code)
		return
	}

	b.log.Info("Code rejected", "user", user, "code", code)

	if strings.EqualFold(user, b.cfg.TwitchUsername) {
		if b.state.ClearPendingCodeIfMatches(code) {
			b.log.Info("Pending code confirmed by server", "code", code)
		}
	}
}

func (b *Bot) handleAdminCommand(msg twitch.PrivateMessage) {
	if !strings.EqualFold(msg.User.Name, b.cfg.AdminUsername) {
		return
	}
	if !strings.HasPrefix(msg.Message, "!bot_") {
		return
	}

	parts := strings.Fields(msg.Message)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "!bot_start":
		b.StartGenerator()
	case "!bot_stop":
		b.StopGenerator()
	case "!bot_clear":
		if err := b.ClearCodesCurrent(context.Background()); err != nil {
			b.log.Error("Failed to clear redis set", "error", err, "length", b.state.CodeLength())
		}
	case "!bot_len":
		if len(parts) < 2 {
			b.log.Warn("Usage: !bot_len [3-5]")
			return
		}
		if err := b.AdminLenFromString(parts[1]); err != nil {
			b.log.Warn("Invalid code length", "value", parts[1])
		}
	case "!bot_prefix":
		if len(parts) < 2 {
			b.log.Warn("Usage: !bot_prefix [prefix]")
			return
		}
		prefix := strings.TrimSpace(strings.Join(parts[1:], " "))
		b.AdminSetPrefix(prefix)
	case "!bot_status":
		b.WriteStatusLog(context.Background())
	default:
		b.log.Warn("Unknown admin command", "message", msg.Message)
	}

	b.log.Debug(fmt.Sprintf("Admin command processed: %s", msg.Message))
}
