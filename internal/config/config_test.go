package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

const minimalConfig = `
app:
  name: test
  env: development
db:
  host: localhost
  port: 5432
  user: travel
  password: secret
  name: travel_db
  sslmode: disable
`

func TestIntegrationsDefaultsAndEnvOverrides(t *testing.T) {
	path := writeConfig(t, minimalConfig+`
integrations:
  connectors:
    - name: partner_rest
      protocol: rest
      url: https://old.example.com
      enabled: false
      capabilities: [tickets]
`)
	t.Setenv("MSP_URL_PARTNER_REST", "https://new.example.com")
	t.Setenv("MSP_API_KEY_PARTNER_REST", "k-123")
	t.Setenv("MSP_ENABLED_PARTNER_REST", "true")
	t.Setenv("MSP_GRPC_DEMO_ADDR", "127.0.0.1:19090")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Integrations.DemoREST.Addr != "127.0.0.1:9091" || !cfg.Integrations.DemoREST.IsEnabled() {
		t.Fatalf("demo rest defaults = %+v", cfg.Integrations.DemoREST)
	}
	if cfg.Integrations.DemoGRPC.Addr != "127.0.0.1:19090" {
		t.Fatalf("demo grpc addr = %q", cfg.Integrations.DemoGRPC.Addr)
	}
	if len(cfg.Integrations.Connectors) != 1 {
		t.Fatalf("connectors = %d", len(cfg.Integrations.Connectors))
	}
	c := cfg.Integrations.Connectors[0]
	if c.URL != "https://new.example.com" || c.APIKey != "k-123" || !c.IsEnabled() {
		t.Fatalf("connector env overrides not applied: %+v", c)
	}
	if info := c.Info(); !info.APIKeyConfigured || len(info.Capabilities) != 1 || info.Capabilities[0] != "tickets" {
		t.Fatalf("info = %+v", info)
	}
}

func TestLoadAppliesPoolDefaults(t *testing.T) {
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.MaxOpenConns != 25 {
		t.Fatalf("MaxOpenConns = %d, want 25", cfg.DB.MaxOpenConns)
	}
	if cfg.DB.MaxIdleConns != 10 {
		t.Fatalf("MaxIdleConns = %d, want 10", cfg.DB.MaxIdleConns)
	}
	if got := cfg.ConnMaxLifetimeDuration(); got != 5*time.Minute {
		t.Fatalf("ConnMaxLifetimeDuration = %v, want 5m", got)
	}
}

func TestLoadReadsPoolFromYAML(t *testing.T) {
	path := writeConfig(t, minimalConfig+`
  max_open_conns: 42
  max_idle_conns: 7
  conn_max_lifetime: 90s
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.MaxOpenConns != 42 || cfg.DB.MaxIdleConns != 7 {
		t.Fatalf("pool = %d/%d, want 42/7", cfg.DB.MaxOpenConns, cfg.DB.MaxIdleConns)
	}
	if got := cfg.ConnMaxLifetimeDuration(); got != 90*time.Second {
		t.Fatalf("ConnMaxLifetimeDuration = %v, want 90s", got)
	}
}

func TestLoadEnvOverridesPool(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "60")
	t.Setenv("DB_MAX_IDLE_CONNS", "15")
	t.Setenv("DB_CONN_MAX_LIFETIME", "2m")
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.MaxOpenConns != 60 {
		t.Fatalf("MaxOpenConns = %d, want 60", cfg.DB.MaxOpenConns)
	}
	if cfg.DB.MaxIdleConns != 15 {
		t.Fatalf("MaxIdleConns = %d, want 15", cfg.DB.MaxIdleConns)
	}
	if got := cfg.ConnMaxLifetimeDuration(); got != 2*time.Minute {
		t.Fatalf("ConnMaxLifetimeDuration = %v, want 2m", got)
	}
}

func TestLoadClampsIdleToOpen(t *testing.T) {
	path := writeConfig(t, minimalConfig+`
  max_open_conns: 5
  max_idle_conns: 50
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.MaxIdleConns != 5 {
		t.Fatalf("MaxIdleConns = %d, want clamped to 5", cfg.DB.MaxIdleConns)
	}
}

func TestInvalidLifetimeFallsBack(t *testing.T) {
	path := writeConfig(t, minimalConfig+`
  conn_max_lifetime: not-a-duration
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.ConnMaxLifetimeDuration(); got != 5*time.Minute {
		t.Fatalf("ConnMaxLifetimeDuration = %v, want fallback 5m", got)
	}
}

func TestLoadRejectsIncompleteDB(t *testing.T) {
	path := writeConfig(t, "app:\n  name: test\n")
	if _, err := Load(path); err == nil {
		t.Fatal("expected validation error for missing db config")
	}
}

func TestSecurityAndRateLimitDefaults(t *testing.T) {
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Security.EventRetentionDays != 180 {
		t.Fatalf("EventRetentionDays = %d, want 180", cfg.Security.EventRetentionDays)
	}
	if cfg.Security.MaxFailedLogins != 5 {
		t.Fatalf("MaxFailedLogins = %d, want 5", cfg.Security.MaxFailedLogins)
	}
	if cfg.Security.LockoutMinutes != 15 {
		t.Fatalf("LockoutMinutes = %d, want 15", cfg.Security.LockoutMinutes)
	}
	if !cfg.RateLimitEnabled() {
		t.Fatal("rate limiting should be enabled by default")
	}
	if cfg.RateLimit.RequestsPerMinute != 120 || cfg.RateLimit.AuthRequestsPerMinute != 10 {
		t.Fatalf("rate limits = %d/%d, want 120/10", cfg.RateLimit.RequestsPerMinute, cfg.RateLimit.AuthRequestsPerMinute)
	}
}

func TestHeaderAuthDisabledInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("ALLOW_HEADER_AUTH", "true")
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Security.AllowHeaderAuth {
		t.Fatal("header auth fallback must be disabled in production")
	}
}

func TestRateLimitCanBeDisabled(t *testing.T) {
	t.Setenv("RATE_LIMIT_ENABLED", "false")
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateLimitEnabled() {
		t.Fatal("rate limiting should be disabled by env")
	}
}

func TestSyncDefaults(t *testing.T) {
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.SyncEnabled() {
		t.Fatal("sync should be enabled by default")
	}
	if got := cfg.SyncInterval(); got != 60*time.Minute {
		t.Fatalf("SyncInterval = %v, want 60m", got)
	}
	if got := cfg.SyncTimeout(); got != 2*time.Minute {
		t.Fatalf("SyncTimeout = %v, want 2m", got)
	}
}

func TestSyncEnvOverrides(t *testing.T) {
	t.Setenv("SYNC_ENABLED", "false")
	t.Setenv("SYNC_INTERVAL_MINUTES", "15")
	t.Setenv("SYNC_ON_START", "true")
	t.Setenv("SYNC_TIMEOUT_SECONDS", "30")
	path := writeConfig(t, minimalConfig)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SyncEnabled() {
		t.Fatal("sync should be disabled by env")
	}
	if got := cfg.SyncInterval(); got != 15*time.Minute {
		t.Fatalf("SyncInterval = %v, want 15m", got)
	}
	if !cfg.Sync.OnStart {
		t.Fatal("Sync.OnStart should be enabled by env")
	}
	if got := cfg.SyncTimeout(); got != 30*time.Second {
		t.Fatalf("SyncTimeout = %v, want 30s", got)
	}
}

func TestAllowedOrigins(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{"default wildcard", "", []string{"*"}},
		{"explicit wildcard", "*", []string{"*"}},
		{"list", "http://localhost:3000, http://192.168.31.15:5173", []string{"http://localhost:3000", "http://192.168.31.15:5173"}},
		{"blank entries ignored", " , http://a.test , ", []string{"http://a.test"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Server: ServerConfig{Origin: tc.raw}}
			got := cfg.AllowedOrigins()
			if len(got) != len(tc.want) {
				t.Fatalf("AllowedOrigins = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("AllowedOrigins = %v, want %v", got, tc.want)
				}
			}
		})
	}
}
