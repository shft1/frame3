package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ModeStudy = "учебный"
	ModeProd  = "боевой"
)

type Config struct {
	App AppConfig `json:"app"`
}

type AppConfig struct {
	Mode           string      `json:"mode"`
	Port           int         `json:"port"`
	TrustedOrigins []string    `json:"trustedOrigins"`
	RateLimits     RateLimits  `json:"rateLimits"`
	RouteLimits    RouteLimits `json:"routeLimits"`
}

type RateLimits struct {
	ReadPerMinute  int `json:"readPerMinute"`
	WritePerMinute int `json:"writePerMinute"`
}

type RouteLimits struct {
	ItemsReadPerMinute  int `json:"itemsReadPerMinute"`
	ItemsWritePerMinute int `json:"itemsWritePerMinute"`
}

func DefaultConfigPath() string {
	return filepath.Join("config", "appsettings.json")
}

func ResolveConfigFromThreeSources(configPath string, env map[string]string, argv []string) (Config, error) {
	cfg, err := readFileConfig(configPath)
	if err != nil {
		return Config{}, err
	}

	args := parseArgs(argv)
	applyEnvOverrides(&cfg, env)
	applyArgsOverrides(&cfg, args)
	return cfg, nil
}

func ResolveConfigFromOS(configPath string, argv []string) (Config, error) {
	return ResolveConfigFromThreeSources(configPath, EnvMapFromEnviron(os.Environ()), argv)
}

func EnvMapFromEnviron(environ []string) map[string]string {
	result := make(map[string]string, len(environ))
	for _, line := range environ {
		idx := strings.Index(line, "=")
		if idx < 1 {
			continue
		}
		result[line[:idx]] = line[idx+1:]
	}
	return result
}

func parseArgs(argv []string) map[string]string {
	result := make(map[string]string)
	for _, arg := range argv {
		if !strings.HasPrefix(arg, "--") {
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(arg, "--"), "=", 2)
		if len(parts) != 2 {
			continue
		}
		result[parts[0]] = parts[1]
	}
	return result
}

func readFileConfig(configPath string) (Config, error) {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("не удалось прочитать файл настроек: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("файл настроек содержит некорректный JSON: %w", err)
	}
	return cfg, nil
}

func applyEnvOverrides(cfg *Config, env map[string]string) {
	if value, ok := env["APP_MODE"]; ok {
		cfg.App.Mode = value
	}
	if value, ok := env["APP_PORT"]; ok {
		cfg.App.Port = toIntOrZero(value)
	}
	if value, ok := env["APP_TRUSTED_ORIGINS"]; ok {
		cfg.App.TrustedOrigins = splitCSV(value)
	}
	if value, ok := env["APP_READ_PER_MINUTE"]; ok {
		cfg.App.RateLimits.ReadPerMinute = toIntOrZero(value)
	}
	if value, ok := env["APP_WRITE_PER_MINUTE"]; ok {
		cfg.App.RateLimits.WritePerMinute = toIntOrZero(value)
	}
	if value, ok := env["APP_READ_PER_MINUTE_ITEMS"]; ok {
		cfg.App.RouteLimits.ItemsReadPerMinute = toIntOrZero(value)
	}
	if value, ok := env["APP_WRITE_PER_MINUTE_ITEMS"]; ok {
		cfg.App.RouteLimits.ItemsWritePerMinute = toIntOrZero(value)
	}
}

func applyArgsOverrides(cfg *Config, args map[string]string) {
	if value, ok := args["mode"]; ok {
		cfg.App.Mode = value
	}
	if value, ok := args["port"]; ok {
		cfg.App.Port = toIntOrZero(value)
	}
	if value, ok := args["trusted-origins"]; ok {
		cfg.App.TrustedOrigins = splitCSV(value)
	}
	if value, ok := args["read-per-minute"]; ok {
		cfg.App.RateLimits.ReadPerMinute = toIntOrZero(value)
	}
	if value, ok := args["write-per-minute"]; ok {
		cfg.App.RateLimits.WritePerMinute = toIntOrZero(value)
	}
	if value, ok := args["read-per-minute-items"]; ok {
		cfg.App.RouteLimits.ItemsReadPerMinute = toIntOrZero(value)
	}
	if value, ok := args["write-per-minute-items"]; ok {
		cfg.App.RouteLimits.ItemsWritePerMinute = toIntOrZero(value)
	}
}

func splitCSV(value string) []string {
	chunks := strings.Split(value, ",")
	result := make([]string, 0, len(chunks))
	for _, item := range chunks {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func toIntOrZero(value string) int {
	v, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return v
}

func (cfg Config) EffectiveItemsReadLimit() int {
	if cfg.App.RouteLimits.ItemsReadPerMinute > 0 {
		return cfg.App.RouteLimits.ItemsReadPerMinute
	}
	return cfg.App.RateLimits.ReadPerMinute
}

func (cfg Config) EffectiveItemsWriteLimit() int {
	if cfg.App.RouteLimits.ItemsWritePerMinute > 0 {
		return cfg.App.RouteLimits.ItemsWritePerMinute
	}
	return cfg.App.RateLimits.WritePerMinute
}

func (cfg Config) ModeOrDefault() string {
	mode := strings.ToLower(strings.TrimSpace(cfg.App.Mode))
	if mode == "" {
		return ModeStudy
	}
	return mode
}

func (cfg Config) Clone() (Config, error) {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return Config{}, errors.New("не удалось сериализовать конфигурацию")
	}
	var out Config
	if err := json.Unmarshal(raw, &out); err != nil {
		return Config{}, errors.New("не удалось клонировать конфигурацию")
	}
	return out, nil
}
