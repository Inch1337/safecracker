package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TwitchUsername       string
	TwitchOAuth          string
	TwitchChannel        string
	AdminUsername        string
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	BotPrefix            string
	CodeLength           int
	RequiredDigit        int
	SeedFromLegacyKey   bool
	AutoStartGenerator   bool
	LocalControlAddr     string
	LocalControlToken    string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		TwitchUsername: strings.ToLower(strings.TrimSpace(os.Getenv("TWITCH_USERNAME"))),
		TwitchOAuth:    normalizeOAuth(strings.TrimSpace(os.Getenv("TWITCH_OAUTH_TOKEN"))),
		TwitchChannel:  strings.ToLower(strings.TrimSpace(os.Getenv("TWITCH_CHANNEL"))),
		AdminUsername:  strings.TrimSpace(os.Getenv("ADMIN_USERNAME")),
		RedisAddr:      strings.TrimSpace(os.Getenv("REDIS_ADDR")),
		RedisPassword:  os.Getenv("REDIS_PASSWORD"),
		BotPrefix:      strings.TrimSpace(os.Getenv("BOT_PREFIX")),
	}

	if cfg.BotPrefix == "" {
		cfg.BotPrefix = "!safe"
	}

	dRaw := strings.TrimSpace(os.Getenv("REQUIRED_DIGIT"))
	if dRaw == "" {
		cfg.RequiredDigit = 7
	} else {
		d, err := strconv.Atoi(dRaw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid REQUIRED_DIGIT: %w", err)
		}
		cfg.RequiredDigit = d
	}

	seedLegacy := os.Getenv("SEED_FROM_LEGACY_KEY")
	if strings.TrimSpace(seedLegacy) == "" {
		cfg.SeedFromLegacyKey = true
	} else {
		cfg.SeedFromLegacyKey = parseEnvBool(seedLegacy)
	}

	cfg.AutoStartGenerator = parseEnvBool(os.Getenv("AUTO_START_GENERATOR"))
	cfg.LocalControlAddr = strings.TrimSpace(os.Getenv("LOCAL_CONTROL_ADDR"))
	cfg.LocalControlToken = strings.TrimSpace(os.Getenv("LOCAL_CONTROL_TOKEN"))

	dbRaw := strings.TrimSpace(os.Getenv("REDIS_DB"))
	if dbRaw == "" {
		cfg.RedisDB = 0
	} else {
		db, err := strconv.Atoi(dbRaw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid REDIS_DB: %w", err)
		}
		cfg.RedisDB = db
	}

	lenRaw := strings.TrimSpace(os.Getenv("CODE_LENGTH"))
	if lenRaw == "" {
		cfg.CodeLength = 4
	} else {
		codeLength, err := strconv.Atoi(lenRaw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid CODE_LENGTH: %w", err)
		}
		cfg.CodeLength = codeLength
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseEnvBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func normalizeOAuth(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	const prefix = "oauth:"
	if strings.HasPrefix(strings.ToLower(token), prefix) {
		return prefix + strings.TrimSpace(token[len(prefix):])
	}
	return prefix + token
}

func (c Config) Validate() error {
	var missing []string
	if c.TwitchUsername == "" {
		missing = append(missing, "TWITCH_USERNAME")
	}
	if c.TwitchOAuth == "" {
		missing = append(missing, "TWITCH_OAUTH_TOKEN")
	}
	if c.TwitchChannel == "" {
		missing = append(missing, "TWITCH_CHANNEL")
	}
	if c.AdminUsername == "" {
		missing = append(missing, "ADMIN_USERNAME")
	}
	if c.RedisAddr == "" {
		missing = append(missing, "REDIS_ADDR")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required env keys: %s", strings.Join(missing, ", "))
	}
	if c.CodeLength < 3 || c.CodeLength > 5 {
		return errors.New("CODE_LENGTH must be between 3 and 5")
	}

	if c.RequiredDigit < 0 || c.RequiredDigit > 9 {
		return errors.New("REQUIRED_DIGIT must be between 0 and 9")
	}

	addr := c.LocalControlAddr != ""
	tok := c.LocalControlToken != ""
	if addr != tok {
		return errors.New("set both LOCAL_CONTROL_ADDR and LOCAL_CONTROL_TOKEN, or leave both empty")
	}
	return nil
}
