package bot

import (
	"context"
	"errors"
	"fmt"

	"safecracker/state"
)

func (b *Bot) StateSnapshot() state.Snapshot {
	return b.state.Snapshot()
}

func (b *Bot) ClearCodesCurrent(ctx context.Context) error {
	length := b.state.CodeLength()
	if err := b.store.ClearCodes(ctx, length, b.cfg.RequiredDigit); err != nil {
		return err
	}
	b.log.Info("Codes cleared", "length", length)
	return nil
}

func (b *Bot) WriteStatusLog(ctx context.Context) {
	s := b.state.Snapshot()
	count, err := b.store.GetCodesCount(ctx, s.CodeLength, b.cfg.RequiredDigit)
	if err != nil {
		b.log.Error("Failed to get status from redis", "error", err)
		return
	}
	b.log.Info("Bot status",
		"is_running", s.IsRunning,
		"prefix", s.CommandPrefix,
		"code_length", s.CodeLength,
		"pending_code", s.PendingCode,
		"known_codes", count,
	)
}

type StatusPayload struct {
	IsRunning   bool   `json:"is_running"`
	Prefix      string `json:"prefix"`
	CodeLength  int    `json:"code_length"`
	PendingCode string `json:"pending_code"`
	KnownCodes  int64  `json:"known_codes"`
}

func (b *Bot) StatusPayload(ctx context.Context) (StatusPayload, error) {
	s := b.state.Snapshot()
	n, err := b.store.GetCodesCount(ctx, s.CodeLength, b.cfg.RequiredDigit)
	if err != nil {
		return StatusPayload{}, err
	}
	return StatusPayload{
		IsRunning:   s.IsRunning,
		Prefix:      s.CommandPrefix,
		CodeLength:  s.CodeLength,
		PendingCode: s.PendingCode,
		KnownCodes:  n,
	}, nil
}

func (b *Bot) AdminSetCodeLength(length int) error {
	if length < 3 || length > 5 {
		return errors.New("length must be 3, 4, or 5")
	}
	b.state.SetCodeLength(length)
	b.log.Info("Code length updated", "length", length)
	return nil
}

func (b *Bot) AdminSetPrefix(prefix string) {
	b.state.SetCommandPrefix(prefix)
	b.log.Info("Command prefix updated", "prefix", prefix)
}

func (b *Bot) AdminLenFromString(s string) error {
	var n int
	if _, err := fmt.Sscan(s, &n); err != nil {
		return err
	}
	return b.AdminSetCodeLength(n)
}
