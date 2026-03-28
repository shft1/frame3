package config

import (
	"fmt"
	"net/url"
	"strings"
)

func Validate(cfg Config) []string {
	var errors []string

	mode := cfg.ModeOrDefault()
	if mode != ModeStudy && mode != ModeProd {
		errors = append(errors, "режим задан неверно, допустимы учебный и боевой")
	}

	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		errors = append(errors, "порт задан неверно, значение должно быть в диапазоне 1..65535")
	}

	if len(cfg.App.TrustedOrigins) == 0 {
		errors = append(errors, "список доверенных источников пуст")
	}

	for _, origin := range cfg.App.TrustedOrigins {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host == "" {
			errors = append(errors, fmt.Sprintf("доверенный источник задан неверно: %s", origin))
			continue
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			errors = append(errors, fmt.Sprintf("доверенный источник должен иметь схему http или https: %s", origin))
		}
	}

	if cfg.App.RateLimits.ReadPerMinute <= 0 {
		errors = append(errors, "лимит чтения должен быть больше нуля")
	}
	if cfg.App.RateLimits.WritePerMinute <= 0 {
		errors = append(errors, "лимит записи должен быть больше нуля")
	}
	if cfg.App.RateLimits.WritePerMinute > cfg.App.RateLimits.ReadPerMinute {
		errors = append(errors, "лимит записи не должен быть выше лимита чтения")
	}

	if cfg.App.RouteLimits.ItemsReadPerMinute < 0 {
		errors = append(errors, "маршрутный лимит чтения для items не может быть отрицательным")
	}
	if cfg.App.RouteLimits.ItemsWritePerMinute < 0 {
		errors = append(errors, "маршрутный лимит записи для items не может быть отрицательным")
	}
	if cfg.App.RouteLimits.ItemsReadPerMinute > 0 &&
		cfg.App.RouteLimits.ItemsWritePerMinute > 0 &&
		cfg.App.RouteLimits.ItemsWritePerMinute > cfg.App.RouteLimits.ItemsReadPerMinute {
		errors = append(errors, "маршрутный лимит записи для items не должен быть выше маршрутного лимита чтения")
	}

	return errors
}

func FormatValidationErrors(errors []string) string {
	if len(errors) == 0 {
		return ""
	}
	lines := make([]string, 0, len(errors)+1)
	lines = append(lines, "запуск остановлен из-за некорректных настроек:")
	for _, msg := range errors {
		lines = append(lines, "- "+msg)
	}
	return strings.Join(lines, "\n")
}
