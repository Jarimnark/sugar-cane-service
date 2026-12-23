package config

import (
	"strings"
	"testing"
)

func setRequired(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"DATABASE_URL":        "postgres://u:p@db:5432/x",
		"CORS_ORIGIN":         "https://example.test",
		"S3_ENDPOINT":         "http://minio:9000",
		"S3_BUCKET":           "b",
		"S3_ACCESS_KEY":       "k",
		"S3_SECRET_KEY":       "s",
		"OAUTH_REDIRECT_BASE": "https://example.test",
		"FRONTEND_URL":        "https://example.test",
	} {
		t.Setenv(k, v)
	}
}

func TestLoadCookieDomainOptional(t *testing.T) {
	setRequired(t)
	t.Setenv("COOKIE_DOMAIN", "")
	c, err := Load()
	if err != nil {
		t.Fatalf("Load() without COOKIE_DOMAIN: %v", err)
	}
	if c.CookieDomain != "" {
		t.Fatalf("CookieDomain = %q, want empty (host-only cookie)", c.CookieDomain)
	}

	t.Setenv("COOKIE_DOMAIN", "staging.example.test")
	c, err = Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if c.CookieDomain != "staging.example.test" {
		t.Fatalf("CookieDomain = %q, want staging.example.test", c.CookieDomain)
	}
}

func TestOAuthProviders(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want string
	}{
		{"none", Config{}, ""},
		{"google only", Config{GoogleClientID: "id", GoogleClientSecret: "s"}, "google"},
		{"id without secret is off", Config{GoogleClientID: "id", DiscordClientID: "d", DiscordClientSecret: "s"}, "discord"},
		{"all", Config{GoogleClientID: "g", GoogleClientSecret: "s", FacebookAppID: "f", FacebookAppSecret: "s", DiscordClientID: "d", DiscordClientSecret: "s"}, "google,facebook,discord"},
	}
	for _, tc := range cases {
		got := strings.Join(tc.cfg.OAuthProviders(), ",")
		if got != tc.want {
			t.Errorf("%s: OAuthProviders() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
