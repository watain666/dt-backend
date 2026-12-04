package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestTelegramLanguageDefaultAndConfig(t *testing.T) {
	cfg := NewConfig()
	if cfg.Telegram.Language != "en" {
		t.Fatalf("default language = %q", cfg.Telegram.Language)
	}
	parser := viper.New()
	parser.SetConfigType("yaml")
	if err := parser.ReadConfig(strings.NewReader("telegram:\n  language: zh-TW\n")); err != nil {
		t.Fatal(err)
	}
	if err := parser.Unmarshal(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Telegram.Language != "zh-TW" {
		t.Fatalf("configured language = %q", cfg.Telegram.Language)
	}
}

func TestTelegramLanguageEnvironmentOverride(t *testing.T) {
	cfg := NewConfig()
	t.Setenv("DONETICK_TELEGRAM_LANGUAGE", "zh-TW")
	configEnvironmentOverrides(cfg)
	if cfg.Telegram.Language != "zh-TW" {
		t.Fatalf("environment language = %q", cfg.Telegram.Language)
	}
	t.Setenv("DONETICK_TELEGRAM_LANGUAGE", "")
	configEnvironmentOverrides(cfg)
	if cfg.Telegram.Language != "zh-TW" {
		t.Fatal("empty environment replaced configured language")
	}
}
