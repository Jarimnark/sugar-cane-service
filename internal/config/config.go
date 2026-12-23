package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL     string
	Port            string
	CookieDomain    string
	CookieSecure    bool
	CORSOrigin      string
	S3Endpoint      string
	S3PublicBaseURL string
	S3Bucket        string
	S3AccessKey     string
	S3SecretKey     string

	// OAuth
	GoogleClientID      string
	GoogleClientSecret  string
	FacebookAppID       string
	FacebookAppSecret   string
	DiscordClientID     string
	DiscordClientSecret string
	OAuthRedirectBase   string
	FrontendURL         string

	// MCP endpoint (optional). Empty MCPToken = endpoint disabled.
	MCPToken  string
	MCPUserID string
}

func Load() (*Config, error) {
	c := &Config{}

	var err error
	if c.DatabaseURL, err = require("DATABASE_URL"); err != nil {
		return nil, err
	}
	// Optional. Empty (recommended) = host-only cookie: the session is sent only to the
	// host that set it, so a prod login never reaches staging.<domain> or media.<domain>.
	c.CookieDomain = os.Getenv("COOKIE_DOMAIN")
	if c.CORSOrigin, err = require("CORS_ORIGIN"); err != nil {
		return nil, err
	}
	if c.S3Endpoint, err = require("S3_ENDPOINT"); err != nil {
		return nil, err
	}
	if c.S3Bucket, err = require("S3_BUCKET"); err != nil {
		return nil, err
	}
	if c.S3AccessKey, err = require("S3_ACCESS_KEY"); err != nil {
		return nil, err
	}
	if c.S3SecretKey, err = require("S3_SECRET_KEY"); err != nil {
		return nil, err
	}

	if c.OAuthRedirectBase, err = require("OAUTH_REDIRECT_BASE"); err != nil {
		return nil, err
	}
	if c.FrontendURL, err = require("FRONTEND_URL"); err != nil {
		return nil, err
	}

	// OAuth provider credentials are optional; missing = provider disabled.
	c.GoogleClientID = os.Getenv("GOOGLE_CLIENT_ID")
	c.GoogleClientSecret = os.Getenv("GOOGLE_CLIENT_SECRET")
	c.FacebookAppID = os.Getenv("FACEBOOK_APP_ID")
	c.FacebookAppSecret = os.Getenv("FACEBOOK_APP_SECRET")
	c.DiscordClientID = os.Getenv("DISCORD_CLIENT_ID")
	c.DiscordClientSecret = os.Getenv("DISCORD_CLIENT_SECRET")

	// Optional. When set, backend returns this base in upload URLs instead of
	// S3Endpoint so browsers can reach objects through a public hostname
	// while the backend itself connects to the storage via the internal one.
	c.S3PublicBaseURL = os.Getenv("S3_PUBLIC_BASE_URL")

	// Optional MCP endpoint. When MCP_TOKEN is set, MCP_USER_ID (the Hopbu
	// account the MCP tools act as) is required and the token must be long.
	c.MCPToken = os.Getenv("MCP_TOKEN")
	c.MCPUserID = os.Getenv("MCP_USER_ID")
	if c.MCPToken != "" {
		if len(c.MCPToken) < 32 {
			return nil, fmt.Errorf("MCP_TOKEN must be at least 32 characters")
		}
		if c.MCPUserID == "" {
			return nil, fmt.Errorf("MCP_USER_ID is required when MCP_TOKEN is set")
		}
	}

	c.CookieSecure = os.Getenv("COOKIE_SECURE") == "true"
	if c.Port = os.Getenv("PORT"); c.Port == "" {
		c.Port = "8080"
	}

	return c, nil
}

func require(key string) (string, error) {
	if v := os.Getenv(key); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("required env var %s is not set", key)
}

// OAuthProviders lists the login providers with both credentials set, in the order the
// login page shows them, so the web never offers a button that would fail.
func (c *Config) OAuthProviders() []string {
	out := []string{}
	if c.GoogleClientID != "" && c.GoogleClientSecret != "" {
		out = append(out, "google")
	}
	if c.FacebookAppID != "" && c.FacebookAppSecret != "" {
		out = append(out, "facebook")
	}
	if c.DiscordClientID != "" && c.DiscordClientSecret != "" {
		out = append(out, "discord")
	}
	return out
}
