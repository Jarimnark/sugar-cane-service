package gamedto

import "time"

type CreateGameRequest struct {
	Slug        string   `json:"slug"        validate:"required,min=2,max=255,alphanum"`
	Name        string   `json:"name"        validate:"required,min=2,max=255"`
	Dev         string   `json:"dev"         validate:"required,min=2,max=255"`
	Pitch       string   `json:"pitch"       validate:"required,min=10"`
	Description string   `json:"description" validate:"required,min=10"`
	Bg          string   `json:"bg"          validate:"required,len=7"`
	Players     string   `json:"players"     validate:"required,max=20"`
	Tags        []string `json:"tags"`
}

type UpdateGameRequest struct {
	Name        string   `json:"name"         validate:"required,min=2,max=255"`
	Pitch       string   `json:"pitch"        validate:"required,min=10"`
	Description string   `json:"description"  validate:"required,min=10"`
	LinkWeb     string   `json:"link_web"     validate:"omitempty,url"`
	LinkAndroid string   `json:"link_android" validate:"omitempty,url"`
	LinkIos     string   `json:"link_ios"     validate:"omitempty,url"`
	Bg          string   `json:"bg"           validate:"required,len=7"`
	Players     string   `json:"players"      validate:"required,max=20"`
	Tags        []string `json:"tags"`
}

// CreateOrUpdateGameRequest is used for POST /me/game.
// If ID is empty, a new game is created. If ID is set, the existing game is updated.
// Dev and Bg are now optional — the server fills Dev from the session user's
// display_name when empty, and Bg is no longer user-facing (reserved for seeds).
// Banner and PlayStyle are required at publish time; drafts may omit them.
type CreateOrUpdateGameRequest struct {
	ID   string `json:"id"`
	Slug string `json:"slug"         validate:"omitempty,min=2,max=255"`
	Name string `json:"name"         validate:"required,min=2,max=100"`
	Dev  string `json:"dev"          validate:"omitempty,min=2,max=255"`
	// Pitch is required to publish (validatePublishReady), not to save a draft (D10).
	Pitch        string   `json:"pitch"        validate:"max=120"`
	Description  string   `json:"description"  validate:"max=20000"`
	LinkWeb      string   `json:"link_web"     validate:"omitempty,url"`
	LinkAndroid  string   `json:"link_android" validate:"omitempty,url"`
	LinkIos      string   `json:"link_ios"     validate:"omitempty,url"`
	Bg           string   `json:"bg"           validate:"omitempty,len=7"`
	Banner       string   `json:"banner"         validate:"omitempty,url"`
	Players      string   `json:"players"        validate:"omitempty,oneof=single-player local-2p online-multiplayer"`
	Tags         []string `json:"tags"`
	GenreIDs     []string `json:"genre_ids"`
	PlatformIDs  []string `json:"platform_ids"`
	PlayStyleIDs []string `json:"play_style_ids" validate:"omitempty,max=3,dive,uuid"`
	VideoLinks   []string `json:"video_links"    validate:"max=3,dive,url"`
	Screenshots  []string `json:"screenshots"    validate:"max=8,dive,url"`
}

type GameResponse struct {
	ID          string       `json:"id"`
	OwnerID     string       `json:"owner_id"`
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	Dev         string       `json:"dev,omitempty"`
	Pitch       string       `json:"pitch"`
	Description string       `json:"description"`
	LinkWeb     string       `json:"link_web,omitempty"`
	LinkAndroid string       `json:"link_android,omitempty"`
	LinkIos     string       `json:"link_ios,omitempty"`
	Bg          string       `json:"bg,omitempty"`
	Banner      string       `json:"banner,omitempty"`
	PlayStyles  []OptionItem `json:"play_styles,omitempty"`
	Players     string       `json:"players"`
	Tags        []string     `json:"tags"`
	Status      string       `json:"status"`
	LikeCount   int32        `json:"like_count"`
	VisitCount  int32        `json:"visit_count"`
	Badge       string       `json:"badge,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	Genres      []OptionItem `json:"genres,omitempty"`
	Platforms   []OptionItem `json:"platforms,omitempty"`
	VideoLinks  []string     `json:"video_links,omitempty"`
	Screenshots []string     `json:"screenshots,omitempty"`
	UpdatedAt   time.Time    `json:"updated_at"`
	// PlayersLabel is the display name for Players (game page facts only).
	PlayersLabel string `json:"players_label,omitempty"`
	// Owner is the developer's public profile (game page only).
	Owner *OwnerSummary `json:"owner,omitempty"`
	// Liked and Saved are only sent to a logged-in viewer.
	Liked *bool `json:"liked,omitempty"`
	Saved *bool `json:"saved,omitempty"`
}

// OwnerSummary is what a game page shows about its developer.
// DeveloperProfile is the public page of a person who publishes games.
type DeveloperProfile struct {
	ID          string         `json:"id"`
	DisplayName string         `json:"display_name"`
	Bio         string         `json:"bio,omitempty"`
	PhotoURL    string         `json:"photo_url,omitempty"`
	Games       []GameResponse `json:"games"`
}

type OwnerSummary struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	PhotoURL    string `json:"photo_url,omitempty"`
}

// ListRequest is the Browse query. Filters take option slugs; several values in
// one filter match any of them, and different filters must all match.
type ListRequest struct {
	Sort       string   `json:"sort"`
	Genres     []string `json:"genres"`
	Platforms  []string `json:"platforms"`
	PlayStyles []string `json:"play_styles"`
	Players    []string `json:"players"`
	Tag        string   `json:"tag"`
	Q          string   `json:"q"`
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
}

// ListResponse is one page of Browse results; Total counts every match.
type ListResponse struct {
	Total int            `json:"total"`
	Items []GameResponse `json:"items"`
}

// HomeResponse holds the three Home rows (D14, D24): Trending = views in the
// last 7 days, Most liked = all-time likes, New = newest published.
type HomeResponse struct {
	Trending  []GameResponse `json:"trending"`
	MostLiked []GameResponse `json:"most_liked"`
	New       []GameResponse `json:"new"`
}

type MasterOptionResponse struct {
	Genres       []OptionItem `json:"genres"`
	Platforms    []OptionItem `json:"platforms"`
	PlayStyles   []OptionItem `json:"play_styles"`
	PlayerCounts []OptionItem `json:"player_counts"`
}

// CategoryDetailResponse holds the Browse filter options with published-game counts.
type CategoryDetailResponse struct {
	Genres     []CategoryItem `json:"genres"`
	Platforms  []CategoryItem `json:"platforms"`
	PlayStyles []CategoryItem `json:"play_styles"`
	Players    []CategoryItem `json:"players"`
}

type OptionItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategoryItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	GameCount int    `json:"game_count"`
}

// SuggestItem is one header-search suggestion.
type SuggestItem struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Dev    string `json:"dev"`
	Banner string `json:"banner"`
	Genre  string `json:"genre"`
}
