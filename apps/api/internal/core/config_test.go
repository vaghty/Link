package core

import (
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestDeploymentGuards(t *testing.T) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, mode, env, app, admin, clock string
		valid                              bool
	}{
		{"local", "synthetic", "local", "http://localhost:9000", "", "", true},
		{"production-synthetic", "synthetic", "production", "", "", "", false},
		{"public-synthetic", "synthetic", "", "https://app.example.invalid", "", "", false},
		{"missing-mode", "", "", "", "", "", false},
		{"same-host", "real", "staging", "https://one.example.invalid", "https://one.example.invalid:443", "", false},
		{"http", "real", "production", "http://app.example.invalid", "https://admin.example.invalid", "", false},
		{"frozen", "real", "production", "https://app.example.invalid", "https://admin.example.invalid", "2027-01-03T08:00:00Z", false},
		{"path", "real", "production", "https://app.example.invalid/", "https://admin.example.invalid", "", false},
		{"real", "real", "staging", "https://app.example.invalid", "https://admin.example.invalid", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LINK_MODE", tt.mode)
			t.Setenv("LINK_ENV", tt.env)
			t.Setenv("LINK_NOW", tt.clock)
			t.Setenv("ADMIN_ORIGIN", tt.admin)
			t.Setenv("APP_ORIGIN", tt.app)
			t.Setenv("LINK_IDENTITY_KEY", base64.StdEncoding.EncodeToString(key))
			cfg, err := LoadConfig()
			if (err == nil) != tt.valid || (err == nil && cfg.Real != (tt.mode == "real")) {
				t.Fatalf("unexpected configuration result, err=%v", err)
			}
			if cfg.Real {
				t.Setenv("LINK_IDENTITY_KEY", "")
				if _, err = LoadConfig(); err == nil {
					t.Fatal("missing secret accepted")
				}
			}
		})
	}
}
