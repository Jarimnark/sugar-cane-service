package authsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/Jarimnark/sugar-cane-service/internal/config"
	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	usersvc "github.com/Jarimnark/sugar-cane-service/internal/service/user"
	userdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/user"
)

type svc struct {
	users usersvc.Service
	cfg   *config.Config
}

func New(users usersvc.Service, cfg *config.Config) Service {
	return &svc{users: users, cfg: cfg}
}

func (s *svc) OAuthStart(_ context.Context, provider, state string) (string, error) {
	cfg, err := s.oauthConfig(provider)
	if err != nil {
		return "", err
	}
	return cfg.AuthCodeURL(state, oauth2.AccessTypeOnline), nil
}

func (s *svc) OAuthCallback(ctx context.Context, provider, code, ip, userAgent string) (*userdto.LoginOutput, error) {
	u, err := s.exchange(ctx, provider, code)
	if err != nil {
		return nil, err
	}
	return s.users.LoginWithOAuth(ctx, provider, u.id, u.email, u.name, u.photo, ip, userAgent)
}

// OAuthLink finishes a Settings → Connect flow for an already logged-in user.
func (s *svc) OAuthLink(ctx context.Context, userID pgtype.UUID, provider, code string) error {
	u, err := s.exchange(ctx, provider, code)
	if err != nil {
		return err
	}
	return s.users.LinkOAuth(ctx, userID, provider, u.id)
}

type providerUser struct{ id, email, name, photo string }

func (s *svc) exchange(ctx context.Context, provider, code string) (providerUser, error) {
	oauthCfg, err := s.oauthConfig(provider)
	if err != nil {
		return providerUser{}, err
	}
	token, err := oauthCfg.Exchange(ctx, code)
	if err != nil {
		return providerUser{}, domain.BadRequest("OAuth code exchange failed", err).WithKind("oauth_failed")
	}
	id, email, name, photo, err := fetchProviderUser(ctx, provider, token, oauthCfg)
	if err != nil {
		return providerUser{}, domain.Internal(fmt.Errorf("fetch provider user: %w", err))
	}
	return providerUser{id: id, email: email, name: name, photo: photo}, nil
}

func (s *svc) Me(ctx context.Context, userID pgtype.UUID) (*userdto.UserResponse, error) {
	return s.users.Me(ctx, userID)
}

func (s *svc) Logout(ctx context.Context, sessionID string) error {
	return s.users.Logout(ctx, sessionID)
}

// oauthConfig returns the provider-specific oauth2.Config or a 400 error.
func (s *svc) oauthConfig(provider string) (*oauth2.Config, error) {
	callbackURL := fmt.Sprintf("%s/api/v1/auth/%s/callback", s.cfg.OAuthRedirectBase, provider)
	switch provider {
	case "google":
		if s.cfg.GoogleClientID == "" {
			return nil, domain.BadRequest("Google OAuth is not configured", nil)
		}
		return &oauth2.Config{
			ClientID:     s.cfg.GoogleClientID,
			ClientSecret: s.cfg.GoogleClientSecret,
			RedirectURL:  callbackURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}, nil
	case "facebook":
		if s.cfg.FacebookAppID == "" {
			return nil, domain.BadRequest("Facebook OAuth is not configured", nil)
		}
		return &oauth2.Config{
			ClientID:     s.cfg.FacebookAppID,
			ClientSecret: s.cfg.FacebookAppSecret,
			RedirectURL:  callbackURL,
			Scopes:       []string{"email", "public_profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://www.facebook.com/dialog/oauth",
				TokenURL: "https://graph.facebook.com/oauth/access_token",
			},
		}, nil
	case "discord":
		if s.cfg.DiscordClientID == "" {
			return nil, domain.BadRequest("Discord OAuth is not configured", nil)
		}
		return &oauth2.Config{
			ClientID:     s.cfg.DiscordClientID,
			ClientSecret: s.cfg.DiscordClientSecret,
			RedirectURL:  callbackURL,
			Scopes:       []string{"identify", "email"},
			Endpoint: oauth2.Endpoint{
				AuthURL:   "https://discord.com/oauth2/authorize",
				TokenURL:  "https://discord.com/api/oauth2/token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		}, nil
	default:
		return nil, domain.BadRequest(fmt.Sprintf("unknown OAuth provider: %s", provider), nil)
	}
}

// fetchProviderUser retrieves (id, email, displayName, photoURL) from the provider API.
func fetchProviderUser(ctx context.Context, provider string, token *oauth2.Token, cfg *oauth2.Config) (id, email, displayName, photoURL string, err error) {
	client := cfg.Client(ctx, token)
	switch provider {
	case "google":
		return fetchGoogleUser(client)
	case "facebook":
		return fetchFacebookUser(client)
	case "discord":
		return fetchDiscordUser(client)
	default:
		return "", "", "", "", fmt.Errorf("fetchProviderUser: unknown provider %s", provider)
	}
}

func fetchGoogleUser(client *http.Client) (id, email, displayName, photoURL string, err error) {
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchGoogleUser: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", fmt.Errorf("fetchGoogleUser: provider returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchGoogleUser: read body: %w", err)
	}

	var info struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return "", "", "", "", fmt.Errorf("fetchGoogleUser: parse response: %w", err)
	}
	if info.ID == "" {
		return "", "", "", "", fmt.Errorf("fetchGoogleUser: provider returned empty user id")
	}
	return info.ID, info.Email, info.Name, info.Picture, nil
}

func fetchFacebookUser(client *http.Client) (id, email, displayName, photoURL string, err error) {
	resp, err := client.Get("https://graph.facebook.com/me?fields=id,name,email,picture")
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchFacebookUser: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", fmt.Errorf("fetchFacebookUser: provider returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchFacebookUser: read body: %w", err)
	}

	var info struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		Picture struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return "", "", "", "", fmt.Errorf("fetchFacebookUser: parse response: %w", err)
	}
	if info.ID == "" {
		return "", "", "", "", fmt.Errorf("fetchFacebookUser: provider returned empty user id")
	}
	return info.ID, info.Email, info.Name, info.Picture.Data.URL, nil
}

func fetchDiscordUser(client *http.Client) (id, email, displayName, photoURL string, err error) {
	resp, err := client.Get("https://discord.com/api/users/@me")
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchDiscordUser: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", fmt.Errorf("fetchDiscordUser: provider returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", "", fmt.Errorf("fetchDiscordUser: read body: %w", err)
	}
	return parseDiscordUser(body)
}

// parseDiscordUser keeps the email only when Discord says it is verified, so
// an unverified address can never be used to match an existing account.
func parseDiscordUser(body []byte) (id, email, displayName, photoURL string, err error) {
	var info struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Email      string `json:"email"`
		Verified   bool   `json:"verified"`
		Avatar     string `json:"avatar"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return "", "", "", "", fmt.Errorf("fetchDiscordUser: parse response: %w", err)
	}
	if info.ID == "" {
		return "", "", "", "", fmt.Errorf("fetchDiscordUser: provider returned empty user id")
	}
	name := info.GlobalName
	if name == "" {
		name = info.Username
	}
	if info.Verified {
		email = info.Email
	}
	if info.Avatar != "" {
		photoURL = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", info.ID, info.Avatar)
	}
	return info.ID, email, name, photoURL, nil
}
