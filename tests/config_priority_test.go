package tests

import (
	"os"
	"path/filepath"
	"testing"

	"frame3/internal/config"
)

func TestConfigPriority_FileThenEnvThenCLI(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "appsettings.json")
	fileContent := `{
  "app": {
    "mode": "учебный",
    "port": 3000,
    "trustedOrigins": ["http://localhost:5173"],
    "rateLimits": { "readPerMinute": 60, "writePerMinute": 20 },
    "routeLimits": { "itemsReadPerMinute": 40, "itemsWritePerMinute": 15 }
  }
}`

	if err := os.WriteFile(configPath, []byte(fileContent), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	env := map[string]string{
		"APP_MODE":                  "боевой",
		"APP_PORT":                  "8080",
		"APP_TRUSTED_ORIGINS":       "http://env.local:5173",
		"APP_READ_PER_MINUTE":       "120",
		"APP_WRITE_PER_MINUTE":      "50",
		"APP_READ_PER_MINUTE_ITEMS": "70",
	}
	argv := []string{
		"--mode=учебный",
		"--port=9090",
		"--trusted-origins=http://cli.local:5173,https://cli.second",
		"--read-per-minute=180",
		"--write-per-minute=80",
		"--read-per-minute-items=90",
		"--write-per-minute-items=30",
	}

	cfg, err := config.ResolveConfigFromThreeSources(configPath, env, argv)
	if err != nil {
		t.Fatalf("ResolveConfigFromThreeSources failed: %v", err)
	}

	if cfg.App.Mode != "учебный" {
		t.Fatalf("expected CLI mode to win, got %q", cfg.App.Mode)
	}
	if cfg.App.Port != 9090 {
		t.Fatalf("expected CLI port to win, got %d", cfg.App.Port)
	}
	if len(cfg.App.TrustedOrigins) != 2 || cfg.App.TrustedOrigins[0] != "http://cli.local:5173" {
		t.Fatalf("expected CLI trusted origins to win, got %#v", cfg.App.TrustedOrigins)
	}
	if cfg.App.RateLimits.ReadPerMinute != 180 || cfg.App.RateLimits.WritePerMinute != 80 {
		t.Fatalf("expected CLI rate limits to win, got %#v", cfg.App.RateLimits)
	}
	if cfg.App.RouteLimits.ItemsReadPerMinute != 90 || cfg.App.RouteLimits.ItemsWritePerMinute != 30 {
		t.Fatalf("expected CLI items route limits to win, got %#v", cfg.App.RouteLimits)
	}
}

func TestValidate_BlocksInvalidConfiguration(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		App: config.AppConfig{
			Mode:           "debug",
			Port:           70000,
			TrustedOrigins: []string{"ftp://bad.host", "bad-origin"},
			RateLimits: config.RateLimits{
				ReadPerMinute:  0,
				WritePerMinute: 10,
			},
			RouteLimits: config.RouteLimits{
				ItemsReadPerMinute:  5,
				ItemsWritePerMinute: 6,
			},
		},
	}

	validationErrors := config.Validate(cfg)
	if len(validationErrors) < 5 {
		t.Fatalf("expected multiple validation errors, got %v", validationErrors)
	}
}
