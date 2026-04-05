package bot

import (
	"context"
	"fmt"
	"time"
)

func (b *Bot) runGenerator(ctx context.Context) {
	for {
		if ctx.Err() != nil || !b.state.IsRunning() {
			return
		}

		s := b.state.Snapshot()
		requiredDigit := b.cfg.RequiredDigit

		validCodesTotal := powInt(10, s.CodeLength) - powInt(9, s.CodeLength)

		count, err := b.store.GetCodesCount(ctx, s.CodeLength, requiredDigit)
		if err != nil {
			b.log.Error("Failed to get codes count", "error", err, "length", s.CodeLength)
			b.waitWithCancel(ctx, 5*time.Second)
			continue
		}

		if count == 0 && b.cfg.SeedFromLegacyKey {
			if err := b.store.SeedDigitFromLegacy(ctx, s.CodeLength, requiredDigit); err != nil {
				b.log.Error("Failed to seed from legacy redis set", "error", err)
			}
			count, _ = b.store.GetCodesCount(ctx, s.CodeLength, requiredDigit)
		}
		if count >= validCodesTotal {
			b.log.Warn("All possible codes are exhausted, stopping generator", "length", s.CodeLength, "count", count)
			b.state.SetRunning(false)
			return
		}

		code, err := b.generateUniqueCode(ctx, s.CodeLength, requiredDigit)
		if err != nil {
			b.log.Error("Failed to generate unique code", "error", err)
			b.waitWithCancel(ctx, 5*time.Second)
			continue
		}

		if err := b.store.AddCode(ctx, s.CodeLength, requiredDigit, code); err != nil {
			b.log.Error("Failed to save generated code", "error", err, "code", code)
			b.waitWithCancel(ctx, 5*time.Second)
			continue
		}

		command := fmt.Sprintf("%s %s", s.CommandPrefix, code)
		b.client.Say(b.cfg.TwitchChannel, command)
		b.state.SetPendingCode(code)
		b.log.Info("Code sent", "command", command, "code", code)

		if b.waitForDeliveryOrRollback(ctx, s.CodeLength, code) {
			return
		}

		jitterSeconds := 10 + b.rng.Intn(11)
		cooldown := 240*time.Second + time.Duration(jitterSeconds)*time.Second
		if b.waitWithCancel(ctx, cooldown) {
			return
		}
	}
}

func (b *Bot) generateUniqueCode(ctx context.Context, length int, requiredDigit int) (string, error) {
	reqChar := byte('0' + requiredDigit)

	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		pos := b.rng.Intn(length)
		digits := make([]byte, length)
		for i := 0; i < length; i++ {
			if i == pos {
				digits[i] = reqChar
			} else {
				digits[i] = byte('0' + b.rng.Intn(10))
			}
		}
		code := string(digits)

		exists, err := b.store.IsCodeExists(ctx, length, requiredDigit, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
}

func (b *Bot) waitForDeliveryOrRollback(ctx context.Context, length int, code string) bool {
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return true
	case <-timer.C:
		if b.state.PendingCode() == code {
			if err := b.store.RemoveCode(context.Background(), length, b.cfg.RequiredDigit, code); err != nil {
				b.log.Error("Failed to rollback pending code", "error", err, "code", code)
			}
			b.state.ClearPendingCodeIfMatches(code)
			b.log.Warn("Message likely lost (shadowban/timeout), code rolled back", "code", code)
		}
		return false
	}
}

func (b *Bot) waitWithCancel(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return true
	case <-timer.C:
		return false
	}
}

func powInt(base int64, exp int) int64 {
	res := int64(1)
	for i := 0; i < exp; i++ {
		res *= base
	}
	return res
}
