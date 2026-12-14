package gamesvc

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	"github.com/Jarimnark/sugar-cane-service/internal/gamemap"
	gamerepo "github.com/Jarimnark/sugar-cane-service/internal/repository/game"
	sessionrepo "github.com/Jarimnark/sugar-cane-service/internal/repository/session"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

const homeRowSize = 10

// Event kinds accepted by RecordEvent.
const (
	EventView = "view"
	EventPlay = "play"
)

type svc struct {
	games    gamerepo.Repository
	sessions sessionrepo.Repository
	q        sqlcgen.Querier
}

func New(games gamerepo.Repository, sessions sessionrepo.Repository, q sqlcgen.Querier) Service {
	return &svc{games: games, sessions: sessions, q: q}
}

// parseOptionalUUID parses an optional UUID filter. Empty string → invalid pgtype.UUID
// (meaning "no filter"). A non-empty but malformed UUID returns a BadRequest.
func parseOptionalUUID(s string) (pgtype.UUID, error) {
	if s == "" {
		return pgtype.UUID{}, nil
	}
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, domain.BadRequest("invalid UUID", err)
	}
	return u, nil
}

// parseRequiredUUID parses a required UUID path param. Any failure → NotFound,
// since we don't want to leak whether a resource exists for an unparseable ID.
func parseRequiredUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if s == "" {
		return pgtype.UUID{}, domain.NotFound("game not found")
	}
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, domain.NotFound("game not found")
	}
	return u, nil
}

func (s *svc) Home(ctx context.Context, viewer pgtype.UUID) (*gamedto.HomeResponse, error) {
	// Trending gets one extra: the web shows #1 as the hero and the rest as a row.
	trending, err := s.q.GetHomeTrendingRecent(ctx, homeRowSize+1)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("Home trending: %w", err))
	}
	mostLiked, err := s.q.GetHomeMostLiked(ctx, homeRowSize)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("Home most liked: %w", err))
	}
	newGames, err := s.q.GetHomeNew(ctx, homeRowSize)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("Home new: %w", err))
	}
	resp := &gamedto.HomeResponse{
		Trending:  gamemap.ToResponses(trending),
		MostLiked: gamemap.ToResponses(mostLiked),
		New:       gamemap.ToResponses(newGames),
	}
	if err := s.applyViewerState(ctx, viewer, resp.Trending, resp.MostLiked, resp.New); err != nil {
		return nil, err
	}
	return resp, nil
}

// applyViewerState fills Liked/Saved for a logged-in viewer so Like and Save
// render pressed; guests (invalid viewer) get neither field.
func (s *svc) applyViewerState(ctx context.Context, viewer pgtype.UUID, lists ...[]gamedto.GameResponse) error {
	if !viewer.Valid {
		return nil
	}
	var ids []pgtype.UUID
	seen := map[string]bool{}
	for _, list := range lists {
		for _, g := range list {
			if seen[g.ID] {
				continue
			}
			var id pgtype.UUID
			if err := id.Scan(g.ID); err != nil {
				continue
			}
			seen[g.ID] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.q.GetViewerGameState(ctx, sqlcgen.GetViewerGameStateParams{UserID: viewer, GameIds: ids})
	if err != nil {
		return domain.Internal(fmt.Errorf("viewer state: %w", err))
	}
	state := make(map[string]sqlcgen.GetViewerGameStateRow, len(rows))
	for _, r := range rows {
		state[r.GameID.String()] = r
	}
	for _, list := range lists {
		for i := range list {
			if st, ok := state[list[i].ID]; ok {
				liked, saved := st.Liked, st.Saved
				list[i].Liked, list[i].Saved = &liked, &saved
			}
		}
	}
	return nil
}

func (s *svc) MasterOption(ctx context.Context) (*gamedto.MasterOptionResponse, error) {
	genres, err := s.q.ListGenres(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("MasterOption genres: %w", err))
	}
	platforms, err := s.q.ListPlatforms(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("MasterOption platforms: %w", err))
	}
	playStyles, err := s.q.ListPlayStyles(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("MasterOption play_styles: %w", err))
	}
	playerCounts, err := s.q.ListPlayerCounts(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("MasterOption player_counts: %w", err))
	}

	genreItems := make([]gamedto.OptionItem, 0, len(genres))
	for _, g := range genres {
		genreItems = append(genreItems, gamedto.OptionItem{
			ID:   g.ID.String(),
			Name: g.Name,
			Slug: g.Slug,
		})
	}

	platformItems := make([]gamedto.OptionItem, 0, len(platforms))
	for _, p := range platforms {
		platformItems = append(platformItems, gamedto.OptionItem{
			ID:   p.ID.String(),
			Name: p.Name,
			Slug: p.Slug,
		})
	}

	playStyleItems := make([]gamedto.OptionItem, 0, len(playStyles))
	for _, ps := range playStyles {
		playStyleItems = append(playStyleItems, gamedto.OptionItem{
			ID:   ps.ID.String(),
			Name: ps.Name,
			Slug: ps.Slug,
		})
	}

	playerCountItems := make([]gamedto.OptionItem, 0, len(playerCounts))
	for _, pc := range playerCounts {
		playerCountItems = append(playerCountItems, gamedto.OptionItem{
			ID:   pc.ID.String(),
			Name: pc.Name,
			Slug: pc.Slug,
		})
	}

	return &gamedto.MasterOptionResponse{
		Genres:       genreItems,
		Platforms:    platformItems,
		PlayStyles:   playStyleItems,
		PlayerCounts: playerCountItems,
	}, nil
}

func (s *svc) CategoryDetail(ctx context.Context) (*gamedto.CategoryDetailResponse, error) {
	genres, err := s.q.CountGamesByGenre(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("CategoryDetail genres: %w", err))
	}
	platforms, err := s.q.CountGamesByPlatform(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("CategoryDetail platforms: %w", err))
	}
	styles, err := s.q.CountGamesByPlayStyle(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("CategoryDetail play styles: %w", err))
	}
	players, err := s.q.CountGamesByPlayers(ctx)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("CategoryDetail players: %w", err))
	}

	resp := &gamedto.CategoryDetailResponse{
		Genres:     make([]gamedto.CategoryItem, 0, len(genres)),
		Platforms:  make([]gamedto.CategoryItem, 0, len(platforms)),
		PlayStyles: make([]gamedto.CategoryItem, 0, len(styles)),
		Players:    make([]gamedto.CategoryItem, 0, len(players)),
	}
	for _, r := range genres {
		resp.Genres = append(resp.Genres, categoryItem(r.ID, r.Name, r.Slug, r.GameCount))
	}
	for _, r := range platforms {
		resp.Platforms = append(resp.Platforms, categoryItem(r.ID, r.Name, r.Slug, r.GameCount))
	}
	for _, r := range styles {
		resp.PlayStyles = append(resp.PlayStyles, categoryItem(r.ID, r.Name, r.Slug, r.GameCount))
	}
	for _, r := range players {
		resp.Players = append(resp.Players, categoryItem(r.ID, r.Name, r.Slug, r.GameCount))
	}
	return resp, nil
}

func categoryItem(id pgtype.UUID, name, slug string, count int32) gamedto.CategoryItem {
	return gamedto.CategoryItem{ID: id.String(), Name: name, Slug: slug, GameCount: int(count)}
}

// likeEscaper makes user search text match literally inside ILIKE '%…%'.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (s *svc) List(ctx context.Context, req gamedto.ListRequest, viewer pgtype.UUID) (*gamedto.ListResponse, error) {
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	page := max(req.Page, 1)

	sort := req.Sort
	switch sort {
	case "popular", "most_liked", "newest":
	default:
		sort = "popular"
	}

	rows, err := s.q.ListGamesFiltered(ctx, sqlcgen.ListGamesFilteredParams{
		Genres:     cleanSlugs(req.Genres),
		Platforms:  cleanSlugs(req.Platforms),
		PlayStyles: cleanSlugs(req.PlayStyles),
		Players:    cleanSlugs(req.Players),
		Tag:        strings.TrimSpace(req.Tag),
		Words:      searchWords(req.Q),
		Sort:       sort,
		RowLimit:   int32(limit),
		RowOffset:  int32((page - 1) * limit),
	})
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("List: %w", err))
	}

	games := make([]sqlcgen.Game, 0, len(rows))
	total := 0
	for _, r := range rows {
		games = append(games, r.Game)
		total = int(r.Total)
	}
	items := gamemap.ToResponses(games)
	if err := s.applyViewerState(ctx, viewer, items); err != nil {
		return nil, err
	}
	return &gamedto.ListResponse{Total: total, Items: items}, nil
}

// maxSearchWords keeps a pasted paragraph from turning into dozens of LIKE scans.
const maxSearchWords = 5

// searchWords splits a search on spaces (Thai words inside a run are matched as
// substrings) and LIKE-escapes each word; never nil.
func searchWords(q string) []string {
	out := make([]string, 0, maxSearchWords)
	seen := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(q)) {
		if seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, likeEscaper.Replace(w))
		if len(out) == maxSearchWords {
			break
		}
	}
	return out
}

// cleanSlugs drops blanks and duplicates; never nil, so the SQL cardinality check sees an empty array.
func cleanSlugs(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, v := range in {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func (s *svc) Suggest(ctx context.Context, q string) ([]gamedto.SuggestItem, error) {
	rows, err := s.q.SuggestGames(ctx, searchWords(q))
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("Suggest: %w", err))
	}
	out := make([]gamedto.SuggestItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, gamedto.SuggestItem{
			ID:     r.ID.String(),
			Slug:   r.Slug,
			Name:   r.Name,
			Dev:    r.Dev.String,
			Banner: r.BannerUrl.String,
			Genre:  r.Genre,
		})
	}
	return out, nil
}

const relatedSize = 5

// publishedGame finds a published game by ID or slug; drafts are not found.
func (s *svc) publishedGame(ctx context.Context, idOrSlug string) (sqlcgen.Game, error) {
	var (
		game sqlcgen.Game
		err  error
	)
	if uid, perr := parseRequiredUUID(idOrSlug); perr == nil {
		game, err = s.games.GetByID(ctx, uid)
	} else {
		game, err = s.games.GetBySlug(ctx, strings.ToLower(strings.TrimSpace(idOrSlug)))
	}
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && game.Status != "published") {
		return sqlcgen.Game{}, domain.NotFound("game not found")
	}
	if err != nil {
		return sqlcgen.Game{}, domain.Internal(fmt.Errorf("find game: %w", err))
	}
	return game, nil
}

func (s *svc) GetGame(ctx context.Context, idOrSlug string, viewer pgtype.UUID) (*gamedto.GameResponse, error) {
	game, err := s.publishedGame(ctx, idOrSlug)
	if err != nil {
		return nil, err
	}
	genres, err := s.games.GetGenres(ctx, game.ID)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("GetGame genres: %w", err))
	}
	platforms, err := s.games.GetPlatforms(ctx, game.ID)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("GetGame platforms: %w", err))
	}
	styles, err := s.games.GetPlayStyles(ctx, game.ID)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("GetGame play styles: %w", err))
	}
	resp := gamemap.ToResponseWithDetails(game, genres, platforms, styles)

	if game.Players.Valid && game.Players.String != "" {
		pc, err := s.q.GetPlayerCountBySlug(ctx, game.Players.String)
		switch {
		case err == nil:
			resp.PlayersLabel = pc.Name
		case !errors.Is(err, pgx.ErrNoRows):
			return nil, domain.Internal(fmt.Errorf("GetGame players: %w", err))
		}
	}

	// A deleted owner just means no profile link; the game stays visible.
	owner, err := s.q.GetUserByID(ctx, game.OwnerID)
	switch {
	case err == nil:
		resp.Owner = &gamedto.OwnerSummary{ID: owner.ID.String(), DisplayName: owner.DisplayName, PhotoURL: owner.PhotoUrl.String}
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, domain.Internal(fmt.Errorf("GetGame owner: %w", err))
	}

	one := []gamedto.GameResponse{resp}
	if err := s.applyViewerState(ctx, viewer, one); err != nil {
		return nil, err
	}
	return &one[0], nil
}

func (s *svc) RelatedGames(ctx context.Context, id string, viewer pgtype.UUID) ([]gamedto.GameResponse, error) {
	game, err := s.publishedGame(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.GetRelatedGamesRanked(ctx, sqlcgen.GetRelatedGamesRankedParams{
		Tags:     game.Tags,
		GameID:   game.ID,
		RowLimit: relatedSize,
	})
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("RelatedGames: %w", err))
	}
	games := make([]sqlcgen.Game, 0, len(rows))
	for _, r := range rows {
		games = append(games, r.Game)
	}
	items := gamemap.ToResponses(games)
	if err := s.applyViewerState(ctx, viewer, items); err != nil {
		return nil, err
	}
	return items, nil
}

// DeveloperProfile is a person's public page: name, photo, bio and their published games.
// Deleted accounts and unknown ids are 404.
func (s *svc) DeveloperProfile(ctx context.Context, userID string, viewer pgtype.UUID) (*gamedto.DeveloperProfile, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return nil, domain.NotFound("user not found")
	}
	u, err := s.q.GetUserByID(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NotFound("user not found")
	}
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("DeveloperProfile: user: %w", err))
	}
	games, err := s.q.ListPublishedGamesByOwner(ctx, uid)
	if err != nil {
		return nil, domain.Internal(fmt.Errorf("DeveloperProfile: games: %w", err))
	}
	items := gamemap.ToResponses(games)
	if err := s.applyViewerState(ctx, viewer, items); err != nil {
		return nil, err
	}
	return &gamedto.DeveloperProfile{
		ID:          u.ID.String(),
		DisplayName: u.DisplayName,
		Bio:         u.Bio.String,
		PhotoURL:    u.PhotoUrl.String,
		Games:       items,
	}, nil
}

// RecordEvent logs a page view or a Play click. Repeats from the same viewer
// within 30 minutes are ignored, so refreshes don't inflate Trending.
// A new view also bumps the all-time visit_count used by the Popular sort.
func (s *svc) RecordEvent(ctx context.Context, id, kind, viewerKey string, userID pgtype.UUID) error {
	uid, err := parseRequiredUUID(id)
	if err != nil {
		return err
	}
	if kind == "" {
		kind = EventView
	}
	if kind != EventView && kind != EventPlay {
		return domain.BadRequest("invalid event type", nil).WithKind("invalid_event")
	}
	if viewerKey == "" {
		return domain.BadRequest("missing viewer", nil)
	}
	_, err = s.q.RecordGameEvent(ctx, sqlcgen.RecordGameEventParams{
		GameID:    uid,
		Kind:      kind,
		ViewerKey: viewerKey,
		UserID:    userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.NotFound("game not found")
		}
		return domain.Internal(fmt.Errorf("RecordEvent: %w", err))
	}
	if kind == EventView {
		if err := s.games.IncrementVisitCount(ctx, uid); err != nil {
			return domain.Internal(fmt.Errorf("RecordEvent visit_count: %w", err))
		}
	}
	return nil
}
