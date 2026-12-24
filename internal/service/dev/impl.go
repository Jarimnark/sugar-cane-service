package devsvc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/gamemap"
	gamerepo "github.com/Jarimnark/sugar-cane-service/internal/repository/game"
	userrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/user"
	"github.com/Jarimnark/sugar-cane-service/internal/richtext"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

type svc struct {
	games gamerepo.Repository
	users userrepo.Repository
}

func New(games gamerepo.Repository, users userrepo.Repository) Service {
	return &svc{games: games, users: users}
}

func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, err
	}
	return u, nil
}

func optionalText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func coalesceStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// ListMyGames is every game the user owns, newest edit first, with genres for the row meta.
func (s *svc) ListMyGames(ctx context.Context, userID pgtype.UUID) ([]gamedto.GameResponse, error) {
	games, err := s.games.ListByOwner(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ListMyGames: %w", err)
	}
	resp := gamemap.ToResponses(games)
	if len(resp) == 0 {
		return resp, nil
	}
	genres, err := s.games.OwnerGenres(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ListMyGames genres: %w", err)
	}
	byGame := map[string][]gamedto.OptionItem{}
	for _, g := range genres {
		id := g.GameID.String()
		byGame[id] = append(byGame[id], gamedto.OptionItem{ID: g.ID.String(), Name: g.Name, Slug: g.Slug})
	}
	for i := range resp {
		resp[i].Genres = byGame[resp[i].ID]
	}
	return resp, nil
}

// resolveDev returns the dev name to persist. If the client omits it, fall back
// to the signed-in user's display_name per the new design.
func (s *svc) resolveDev(ctx context.Context, userID pgtype.UUID, reqDev string) (string, error) {
	if reqDev != "" {
		return reqDev, nil
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("resolveDev: %w", err)
	}
	return user.DisplayName, nil
}

// validatePublishReady enforces the design's publish rules. Drafts save with
// missing fields; publish requires banner, play_style, ≥1 link, ≥1 genre, ≥1
// platform.
func validatePublishReady(req gamedto.CreateOrUpdateGameRequest) error {
	var missing []string
	if strings.TrimSpace(req.Pitch) == "" {
		missing = append(missing, "pitch")
	}
	if req.Banner == "" {
		missing = append(missing, "banner")
	}
	if len(req.PlayStyleIDs) == 0 {
		missing = append(missing, "play_style")
	}
	if req.LinkWeb == "" && req.LinkAndroid == "" && req.LinkIos == "" {
		missing = append(missing, "link")
	}
	if len(req.GenreIDs) == 0 {
		missing = append(missing, "genre")
	}
	if len(req.PlatformIDs) == 0 {
		missing = append(missing, "platform")
	}
	if len(missing) == 0 {
		return nil
	}
	return domain.Invalid("cannot publish; missing: "+strings.Join(missing, ", "), missing, nil).WithKind("publish_incomplete")
}

func (s *svc) CreateOrUpdateGame(ctx context.Context, userID pgtype.UUID, req gamedto.CreateOrUpdateGameRequest, publish bool) (*gamedto.GameResponse, error) {
	if publish {
		if err := validatePublishReady(req); err != nil {
			return nil, err
		}
	}

	dev, err := s.resolveDev(ctx, userID, req.Dev)
	if err != nil {
		return nil, err
	}

	// Every writer (web editor, REST, MCP) goes through here, so this is where HTML is made safe.
	desc, descChars := richtext.Clean(req.Description)
	if descChars > richtext.MaxTextChars {
		return nil, domain.Invalid(fmt.Sprintf("description is longer than %d characters", richtext.MaxTextChars), []string{"description"}, nil).WithKind("too_long")
	}
	descJSON, err := json.Marshal(desc)
	if err != nil {
		return nil, domain.BadRequest("invalid description", err)
	}

	var game sqlcgen.Game

	if req.ID == "" {
		slug, slugErr := s.freeSlug(ctx, req.Slug, req.Name)
		if slugErr != nil {
			return nil, slugErr
		}
		game, err = s.games.Create(ctx, sqlcgen.CreateGameParams{
			OwnerID:     userID,
			Slug:        slug,
			LinkWeb:     optionalText(req.LinkWeb),
			LinkAndroid: optionalText(req.LinkAndroid),
			LinkIos:     optionalText(req.LinkIos),
			Name:        req.Name,
			Dev:         optionalText(dev),
			Pitch:       req.Pitch,
			Description: descJSON,
			Bg:          optionalText(req.Bg),
			Players:     optionalText(req.Players),
			Tags:        coalesceStrings(req.Tags),
			VideoLinks:  coalesceStrings(req.VideoLinks),
			Screenshots: coalesceStrings(req.Screenshots),
			BannerUrl:   optionalText(req.Banner),
		})
		if err != nil {
			return nil, fmt.Errorf("CreateOrUpdateGame create: %w", err)
		}
	} else {
		gameID, parseErr := parseUUID(req.ID)
		if parseErr != nil {
			return nil, domain.BadRequest("invalid game ID", parseErr)
		}
		game, err = s.games.Update(ctx, sqlcgen.UpdateGameParams{
			ID:          gameID,
			OwnerID:     userID,
			Name:        req.Name,
			Pitch:       req.Pitch,
			Description: descJSON,
			LinkWeb:     optionalText(req.LinkWeb),
			LinkAndroid: optionalText(req.LinkAndroid),
			LinkIos:     optionalText(req.LinkIos),
			Bg:          optionalText(req.Bg),
			Players:     optionalText(req.Players),
			Tags:        coalesceStrings(req.Tags),
			VideoLinks:  coalesceStrings(req.VideoLinks),
			Screenshots: coalesceStrings(req.Screenshots),
			BannerUrl:   optionalText(req.Banner),
			Dev:         optionalText(dev),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, domain.NotFound("game not found")
			}
			return nil, fmt.Errorf("CreateOrUpdateGame update: %w", err)
		}
	}

	// Each list replaces what is saved, so an empty list clears it.
	{
		genreUUIDs := make([]pgtype.UUID, len(req.GenreIDs))
		for i, id := range req.GenreIDs {
			if err := genreUUIDs[i].Scan(id); err != nil {
				return nil, domain.BadRequest("invalid genre ID", err)
			}
		}
		if err := s.games.UpsertGenres(ctx, game.ID, genreUUIDs); err != nil {
			return nil, fmt.Errorf("UpsertGenres: %w", err)
		}
	}
	{
		platformUUIDs := make([]pgtype.UUID, len(req.PlatformIDs))
		for i, id := range req.PlatformIDs {
			if err := platformUUIDs[i].Scan(id); err != nil {
				return nil, domain.BadRequest("invalid platform ID", err)
			}
		}
		if err := s.games.UpsertPlatforms(ctx, game.ID, platformUUIDs); err != nil {
			return nil, fmt.Errorf("UpsertPlatforms: %w", err)
		}
	}
	{
		if len(req.PlayStyleIDs) > 3 {
			return nil, domain.BadRequest("pick at most 3 play styles", nil)
		}
		playStyleUUIDs := make([]pgtype.UUID, len(req.PlayStyleIDs))
		for i, id := range req.PlayStyleIDs {
			if err := playStyleUUIDs[i].Scan(id); err != nil {
				return nil, domain.BadRequest("invalid play style ID", err)
			}
		}
		if err := s.games.UpsertPlayStyles(ctx, game.ID, playStyleUUIDs); err != nil {
			return nil, fmt.Errorf("UpsertPlayStyles: %w", err)
		}
	}

	if publish && game.Status != "published" {
		game, err = s.games.Publish(ctx, sqlcgen.PublishGameParams{
			ID:      game.ID,
			OwnerID: userID,
		})
		if err != nil {
			return nil, fmt.Errorf("CreateOrUpdateGame publish: %w", err)
		}
	}

	resp := gamemap.ToResponse(game)
	return &resp, nil
}

func (s *svc) GetMyGame(ctx context.Context, userID pgtype.UUID, gameID string) (*gamedto.GameResponse, error) {
	gid, err := parseUUID(gameID)
	if err != nil {
		return nil, domain.BadRequest("invalid game ID", err)
	}
	game, err := s.games.GetByID(ctx, gid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NotFound("game not found")
		}
		return nil, fmt.Errorf("GetMyGame: %w", err)
	}
	if game.OwnerID != userID {
		return nil, domain.Forbidden("you don't own this game")
	}
	genres, err := s.games.GetGenres(ctx, game.ID)
	if err != nil {
		return nil, fmt.Errorf("GetMyGame genres: %w", err)
	}
	platforms, err := s.games.GetPlatforms(ctx, game.ID)
	if err != nil {
		return nil, fmt.Errorf("GetMyGame platforms: %w", err)
	}
	playStyles, err := s.games.GetPlayStyles(ctx, game.ID)
	if err != nil {
		return nil, fmt.Errorf("GetMyGame play_styles: %w", err)
	}
	resp := gamemap.ToResponseWithDetails(game, genres, platforms, playStyles)
	return &resp, nil
}

func (s *svc) DeleteMyGame(ctx context.Context, userID pgtype.UUID, gameID string) error {
	gid, err := parseUUID(gameID)
	if err != nil {
		return domain.BadRequest("invalid game ID", err)
	}
	err = s.games.Delete(ctx, sqlcgen.DeleteGameParams{ID: gid, OwnerID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NotFound("game not found")
	}
	return err
}

// PublishMyGame publishes a saved draft as it is, after the same checks as the form's Publish.
func (s *svc) PublishMyGame(ctx context.Context, userID pgtype.UUID, gameID string) (*gamedto.GameResponse, error) {
	cur, err := s.GetMyGame(ctx, userID, gameID)
	if err != nil {
		return nil, err
	}
	check := gamedto.CreateOrUpdateGameRequest{
		Pitch:  cur.Pitch,
		Banner: cur.Banner, LinkWeb: cur.LinkWeb, LinkAndroid: cur.LinkAndroid, LinkIos: cur.LinkIos,
		GenreIDs: optionIDs(cur.Genres), PlatformIDs: optionIDs(cur.Platforms), PlayStyleIDs: optionIDs(cur.PlayStyles),
	}
	if err := validatePublishReady(check); err != nil {
		return nil, err
	}
	gid, _ := parseUUID(gameID)
	g, err := s.games.Publish(ctx, sqlcgen.PublishGameParams{ID: gid, OwnerID: userID})
	if err != nil {
		return nil, fmt.Errorf("PublishMyGame: %w", err)
	}
	cur.Status, cur.UpdatedAt = g.Status, g.UpdatedAt.Time
	return cur, nil
}

// UnpublishMyGame turns a published game back into a draft; likes, comments and saves stay.
func (s *svc) UnpublishMyGame(ctx context.Context, userID pgtype.UUID, gameID string) (*gamedto.GameResponse, error) {
	gid, err := parseUUID(gameID)
	if err != nil {
		return nil, domain.BadRequest("invalid game ID", err)
	}
	g, err := s.games.Unpublish(ctx, sqlcgen.UnpublishGameParams{ID: gid, OwnerID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NotFound("game not found")
	}
	if err != nil {
		return nil, fmt.Errorf("UnpublishMyGame: %w", err)
	}
	resp := gamemap.ToResponse(g)
	return &resp, nil
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// freeSlug picks the URL slug for a new game: the requested one, else the
// Latin letters and digits of the name, else "game"; a random suffix is added
// when it's taken. Thai-only names therefore get "game-xxxxxx".
func (s *svc) freeSlug(ctx context.Context, requested, name string) (string, error) {
	base := requested
	if base == "" {
		base = name
	}
	base = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(base), "-"), "-")
	if len(base) > 60 {
		base = strings.TrimRight(base[:60], "-")
	}
	if len(base) < 2 {
		base = "game"
	}
	for i := 0; i < 5; i++ {
		slug := base
		if i > 0 || base == "game" {
			slug = base + "-" + randomSuffix()
		}
		_, err := s.games.GetBySlug(ctx, slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return slug, nil
		}
		if err != nil {
			return "", fmt.Errorf("freeSlug: %w", err)
		}
	}
	return "", domain.Conflict("could not find a free URL for this game; try another name")
}

func randomSuffix() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func optionIDs(items []gamedto.OptionItem) []string {
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	return ids
}
