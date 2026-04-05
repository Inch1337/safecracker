package bot

import (
	"context"
	"time"
)

func (b *Bot) runProgress(ctx context.Context) {
	b.logProgressOnce(ctx)

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			b.logProgressOnce(ctx)
		}
	}
}

func (b *Bot) logProgressOnce(ctx context.Context) {
	s := b.state.Snapshot()
	requiredDigit := b.cfg.RequiredDigit

	total := powInt(10, s.CodeLength) - powInt(9, s.CodeLength)
	found, err := b.store.GetCodesCount(ctx, s.CodeLength, requiredDigit)
	if err != nil {
		b.log.Error("Progress: failed to get codes count", "error", err)
		return
	}

	remaining := total - found
	if remaining < 0 {
		remaining = 0
	}

	b.log.Info("Code space progress",
		"code_length", s.CodeLength,
		"required_digit", requiredDigit,
		"found", found,
		"total", total,
		"remaining", remaining,
	)
}
