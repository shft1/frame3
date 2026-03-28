package tests

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"frame3/internal/config"
	"frame3/internal/http/handler"
	"frame3/internal/http/middleware"
	"frame3/internal/store"
)

func TestSecurityHeadersPresent(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(newTestServer("учебный"))
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL + "/api/mode")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("X-Content-Type-Options header is missing")
	}
	if resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("X-Frame-Options header is missing")
	}
}

func TestCORS_AllowsTrustedAndBlocksUntrusted(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(newTestServer("учебный"))
	t.Cleanup(server.Close)

	reqAllowed, _ := http.NewRequest(http.MethodGet, server.URL+"/api/mode", nil)
	reqAllowed.Header.Set("Origin", "http://trusted.local")
	respAllowed, err := http.DefaultClient.Do(reqAllowed)
	if err != nil {
		t.Fatalf("allowed origin request failed: %v", err)
	}
	t.Cleanup(func() { _ = respAllowed.Body.Close() })
	if respAllowed.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for trusted origin, got %d", respAllowed.StatusCode)
	}
	if respAllowed.Header.Get("Access-Control-Allow-Origin") != "http://trusted.local" {
		t.Fatalf("expected allow-origin header for trusted request")
	}

	reqBlocked, _ := http.NewRequest(http.MethodGet, server.URL+"/api/mode", nil)
	reqBlocked.Header.Set("Origin", "http://evil.local")
	respBlocked, err := http.DefaultClient.Do(reqBlocked)
	if err != nil {
		t.Fatalf("untrusted origin request failed: %v", err)
	}
	t.Cleanup(func() { _ = respBlocked.Body.Close() })
	if respBlocked.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted origin, got %d", respBlocked.StatusCode)
	}
}

func TestRateLimit_Returns429WhenExceeded(t *testing.T) {
	t.Parallel()

	cfg := baseTestConfig("учебный")
	cfg.App.RateLimits.ReadPerMinute = 3
	cfg.App.RouteLimits.ItemsReadPerMinute = 2

	server := httptest.NewServer(newPipeline(cfg))
	t.Cleanup(server.Close)

	for i := 0; i < 2; i++ {
		resp, err := http.Get(server.URL + "/api/items")
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i, resp.StatusCode)
		}
	}

	resp, err := http.Get(server.URL + "/api/items")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding limit, got %d", resp.StatusCode)
	}
}

func TestModeAffectsErrorDetail(t *testing.T) {
	t.Parallel()

	studyServer := httptest.NewServer(newTestServer("учебный"))
	t.Cleanup(studyServer.Close)
	prodServer := httptest.NewServer(newTestServer("боевой"))
	t.Cleanup(prodServer.Close)

	body := []byte(`{"name":"","price":3}`)
	respStudy, err := http.Post(studyServer.URL+"/api/items", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("study request failed: %v", err)
	}
	rawStudy, _ := io.ReadAll(respStudy.Body)
	_ = respStudy.Body.Close()

	respProd, err := http.Post(prodServer.URL+"/api/items", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("prod request failed: %v", err)
	}
	rawProd, _ := io.ReadAll(respProd.Body)
	_ = respProd.Body.Close()

	if !strings.Contains(string(rawStudy), "поле name") {
		t.Fatalf("study mode should return detailed message, got: %s", string(rawStudy))
	}
	if strings.Contains(string(rawProd), "поле name") {
		t.Fatalf("prod mode should hide detailed message, got: %s", string(rawProd))
	}
}

func newTestServer(mode string) http.Handler {
	cfg := baseTestConfig(mode)
	return newPipeline(cfg)
}

func newPipeline(cfg config.Config) http.Handler {
	repo := store.NewMemoryStore()
	app := handler.NewRouter(cfg, repo)
	return middleware.SecurityHeaders(
		middleware.CORS(
			cfg.App.TrustedOrigins,
			middleware.NewRateLimiter(cfg).Middleware(app),
		),
	)
}

func baseTestConfig(mode string) config.Config {
	return config.Config{
		App: config.AppConfig{
			Mode:           mode,
			Port:           3000,
			TrustedOrigins: []string{"http://trusted.local"},
			RateLimits: config.RateLimits{
				ReadPerMinute:  100,
				WritePerMinute: 50,
			},
			RouteLimits: config.RouteLimits{
				ItemsReadPerMinute:  80,
				ItemsWritePerMinute: 40,
			},
		},
	}
}
