package main

import (
	"fmt"
	"net/http"
	"os"

	"frame3/internal/config"
	"frame3/internal/http/handler"
	"frame3/internal/http/middleware"
	"frame3/internal/store"
)

func main() {
	cfg, err := config.ResolveConfigFromOS(config.DefaultConfigPath(), os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	validationErrors := config.Validate(cfg)
	if len(validationErrors) > 0 {
		fmt.Fprintln(os.Stderr, config.FormatValidationErrors(validationErrors))
		os.Exit(1)
	}

	repo := store.NewMemoryStore()
	app := handler.NewRouter(cfg, repo)

	pipeline := middleware.SecurityHeaders(
		middleware.CORS(
			cfg.App.TrustedOrigins,
			middleware.NewRateLimiter(cfg).Middleware(app),
		),
	)

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	fmt.Printf("Служба запущена на порту %d\n", cfg.App.Port)
	if err := http.ListenAndServe(addr, pipeline); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
