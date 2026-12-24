package devsvc_test

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	devsvc "github.com/Jarimnark/sugar-cane-service/internal/service/dev"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

type stubUserRepo struct{}

func newStubUserRepo() *stubUserRepo { return &stubUserRepo{} }

func (s *stubUserRepo) Create(context.Context, sqlcgen.CreateUserParams) (sqlcgen.User, error) {
	return sqlcgen.User{}, nil
}
func (s *stubUserRepo) GetByID(_ context.Context, id pgtype.UUID) (sqlcgen.User, error) {
	return sqlcgen.User{ID: id, DisplayName: "Dev Studio"}, nil
}
func (s *stubUserRepo) GetByEmail(context.Context, string) (sqlcgen.User, error) {
	return sqlcgen.User{}, nil
}
func (s *stubUserRepo) UpdateProfile(context.Context, sqlcgen.UpdateUserProfileParams) (sqlcgen.User, error) {
	return sqlcgen.User{}, nil
}
func (s *stubUserRepo) UpdatePhoto(context.Context, sqlcgen.UpdateUserPhotoParams) (sqlcgen.User, error) {
	return sqlcgen.User{}, nil
}
func (s *stubUserRepo) VerifyEmail(context.Context, pgtype.UUID) error { return nil }
func (s *stubUserRepo) Anonymize(context.Context, pgtype.UUID, string) error { return nil }

// --- mock game repository ---

type mockGameRepo struct {
	unpublishFn       func(ctx context.Context, params sqlcgen.UnpublishGameParams) (sqlcgen.Game, error)
	ownerGenresFn     func(ctx context.Context, ownerID pgtype.UUID) ([]sqlcgen.ListOwnerGameGenresRow, error)
	createFn          func(ctx context.Context, params sqlcgen.CreateGameParams) (sqlcgen.Game, error)
	getByIDFn         func(ctx context.Context, id pgtype.UUID) (sqlcgen.Game, error)
	getBySlugFn       func(ctx context.Context, slug string) (sqlcgen.Game, error)
	listPublishedFn   func(ctx context.Context) ([]sqlcgen.Game, error)
	listByOwnerFn     func(ctx context.Context, ownerID pgtype.UUID) ([]sqlcgen.Game, error)
	updateFn          func(ctx context.Context, params sqlcgen.UpdateGameParams) (sqlcgen.Game, error)
	publishFn         func(ctx context.Context, params sqlcgen.PublishGameParams) (sqlcgen.Game, error)
	deleteFn          func(ctx context.Context, params sqlcgen.DeleteGameParams) error
	getRelatedFn      func(ctx context.Context, excludeID pgtype.UUID, tags []string) ([]sqlcgen.Game, error)
	incrementVisitFn  func(ctx context.Context, id pgtype.UUID) error
	upsertGenresFn    func(ctx context.Context, gameID pgtype.UUID, genreIDs []pgtype.UUID) error
	upsertPlatformsFn func(ctx context.Context, gameID pgtype.UUID, platformIDs []pgtype.UUID) error
	getGenresFn       func(ctx context.Context, gameID pgtype.UUID) ([]sqlcgen.GetGameGenresRow, error)
	getPlatformsFn    func(ctx context.Context, gameID pgtype.UUID) ([]sqlcgen.GetGamePlatformsRow, error)
}

func (m *mockGameRepo) Create(ctx context.Context, params sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
	return m.createFn(ctx, params)
}

func (m *mockGameRepo) GetByID(ctx context.Context, id pgtype.UUID) (sqlcgen.Game, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockGameRepo) GetBySlug(ctx context.Context, slug string) (sqlcgen.Game, error) {
	if m.getBySlugFn == nil {
		return sqlcgen.Game{}, pgx.ErrNoRows
	}
	return m.getBySlugFn(ctx, slug)
}

func (m *mockGameRepo) ListPublished(ctx context.Context) ([]sqlcgen.Game, error) {
	return m.listPublishedFn(ctx)
}

func (m *mockGameRepo) ListByOwner(ctx context.Context, ownerID pgtype.UUID) ([]sqlcgen.Game, error) {
	return m.listByOwnerFn(ctx, ownerID)
}

func (m *mockGameRepo) Update(ctx context.Context, params sqlcgen.UpdateGameParams) (sqlcgen.Game, error) {
	return m.updateFn(ctx, params)
}

func (m *mockGameRepo) Publish(ctx context.Context, params sqlcgen.PublishGameParams) (sqlcgen.Game, error) {
	return m.publishFn(ctx, params)
}

func (m *mockGameRepo) Delete(ctx context.Context, params sqlcgen.DeleteGameParams) error {
	return m.deleteFn(ctx, params)
}

func (m *mockGameRepo) Unpublish(ctx context.Context, params sqlcgen.UnpublishGameParams) (sqlcgen.Game, error) {
	return m.unpublishFn(ctx, params)
}

func (m *mockGameRepo) OwnerGenres(ctx context.Context, ownerID pgtype.UUID) ([]sqlcgen.ListOwnerGameGenresRow, error) {
	if m.ownerGenresFn == nil {
		return nil, nil
	}
	return m.ownerGenresFn(ctx, ownerID)
}

func (m *mockGameRepo) GetRelated(ctx context.Context, excludeID pgtype.UUID, tags []string) ([]sqlcgen.Game, error) {
	return m.getRelatedFn(ctx, excludeID, tags)
}

func (m *mockGameRepo) IncrementVisitCount(ctx context.Context, id pgtype.UUID) error {
	return m.incrementVisitFn(ctx, id)
}

func (m *mockGameRepo) UpsertGenres(ctx context.Context, gameID pgtype.UUID, genreIDs []pgtype.UUID) error {
	if m.upsertGenresFn != nil {
		return m.upsertGenresFn(ctx, gameID, genreIDs)
	}
	return nil
}

func (m *mockGameRepo) UpsertPlatforms(ctx context.Context, gameID pgtype.UUID, platformIDs []pgtype.UUID) error {
	if m.upsertPlatformsFn != nil {
		return m.upsertPlatformsFn(ctx, gameID, platformIDs)
	}
	return nil
}

func (m *mockGameRepo) GetGenres(ctx context.Context, gameID pgtype.UUID) ([]sqlcgen.GetGameGenresRow, error) {
	if m.getGenresFn != nil {
		return m.getGenresFn(ctx, gameID)
	}
	return nil, nil
}

func (m *mockGameRepo) GetPlatforms(ctx context.Context, gameID pgtype.UUID) ([]sqlcgen.GetGamePlatformsRow, error) {
	if m.getPlatformsFn != nil {
		return m.getPlatformsFn(ctx, gameID)
	}
	return nil, nil
}

func (m *mockGameRepo) UpdateDevForOwner(_ context.Context, _ pgtype.UUID, _ pgtype.Text) error {
	return nil
}

func (m *mockGameRepo) UpsertPlayStyles(_ context.Context, _ pgtype.UUID, _ []pgtype.UUID) error {
	return nil
}

func (m *mockGameRepo) GetPlayStyles(_ context.Context, _ pgtype.UUID) ([]sqlcgen.GetGamePlayStylesRow, error) {
	return nil, nil
}

// --- helpers ---

var (
	ownerID = pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	gameID  = pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
)

func makeGame(status string) sqlcgen.Game {
	return sqlcgen.Game{
		ID:          gameID,
		OwnerID:     ownerID,
		Slug:        "my-game",
		Name:        "My Game",
		Dev:         pgtype.Text{String: "Dev Studio", Valid: true},
		Pitch:       "A short pitch for the game.",
		Description: []byte("A longer description of the game."),
		Bg:          pgtype.Text{String: "#ffffff", Valid: true},
		Players:     pgtype.Text{String: "single-player", Valid: true},
		Tags:        []string{"action", "rpg"},
		Status:      status,
		CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

// --- ListMyGames ---

func TestListMyGames_ReturnsGames(t *testing.T) {
	repo := &mockGameRepo{
		listByOwnerFn: func(_ context.Context, uid pgtype.UUID) ([]sqlcgen.Game, error) {
			assert.Equal(t, ownerID, uid)
			return []sqlcgen.Game{makeGame("draft"), makeGame("published")}, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	result, err := svc.ListMyGames(context.Background(), ownerID)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, gameID.String(), result[0].ID)
}

func TestListMyGames_ReturnsEmptySliceWhenNone(t *testing.T) {
	repo := &mockGameRepo{
		listByOwnerFn: func(_ context.Context, _ pgtype.UUID) ([]sqlcgen.Game, error) {
			return nil, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	result, err := svc.ListMyGames(context.Background(), ownerID)
	require.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestListMyGames_PropagatesRepoError(t *testing.T) {
	wantErr := errors.New("db failure")
	repo := &mockGameRepo{
		listByOwnerFn: func(_ context.Context, _ pgtype.UUID) ([]sqlcgen.Game, error) {
			return nil, wantErr
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	_, err := svc.ListMyGames(context.Background(), ownerID)
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

// --- CreateOrUpdateGame (create path) ---

func TestCreateOrUpdateGame_Create_Success(t *testing.T) {
	createdGame := makeGame("draft")
	repo := &mockGameRepo{
		createFn: func(_ context.Context, p sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
			assert.Equal(t, ownerID, p.OwnerID)
			assert.Equal(t, "my-game", p.Slug)
			assert.Equal(t, "My Game", p.Name)
			return createdGame, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		Slug:        "my-game",
		Name:        "My Game",
		Dev:         "Dev Studio",
		Pitch:       "A short pitch for the game.",
		Description: "A longer description of the game.",
		Bg:          "#ffffff",
		Players:     "1-4",
		Tags:        []string{"action"},
	}
	resp, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	require.NoError(t, err)
	assert.Equal(t, gameID.String(), resp.ID)
	assert.Equal(t, "draft", resp.Status)
}

func TestCreateOrUpdateGame_Create_ThenPublish(t *testing.T) {
	createdGame := makeGame("draft")
	publishedGame := makeGame("published")
	repo := &mockGameRepo{
		createFn: func(_ context.Context, _ sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
			return createdGame, nil
		},
		publishFn: func(_ context.Context, p sqlcgen.PublishGameParams) (sqlcgen.Game, error) {
			assert.Equal(t, gameID, p.ID)
			assert.Equal(t, ownerID, p.OwnerID)
			return publishedGame, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		Slug:         "my-game",
		Name:         "My Game",
		Dev:          "Dev Studio",
		Pitch:        "A short pitch for the game.",
		Description:  "A longer description of the game.",
		Bg:           "#ffffff",
		Players:      "1-4",
		Banner:       "https://example.com/banner.jpg",
		PlayStyleIDs: []string{"33333333-3333-3333-3333-333333333333"},
		LinkWeb:      "https://example.com/play",
		GenreIDs:     []string{"11111111-1111-1111-1111-111111111111"},
		PlatformIDs:  []string{"22222222-2222-2222-2222-222222222222"},
	}
	resp, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, true)
	require.NoError(t, err)
	assert.Equal(t, "published", resp.Status)
}

func TestCreateOrUpdateGame_Create_PropagatesRepoError(t *testing.T) {
	wantErr := errors.New("insert failed")
	repo := &mockGameRepo{
		createFn: func(_ context.Context, _ sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
			return sqlcgen.Game{}, wantErr
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		Slug:        "my-game",
		Name:        "My Game",
		Dev:         "Dev Studio",
		Pitch:       "A short pitch for the game.",
		Description: "A longer description of the game.",
		Bg:          "#ffffff",
		Players:     "1-4",
	}
	_, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

// --- CreateOrUpdateGame (update path) ---

func TestCreateOrUpdateGame_Update_Success(t *testing.T) {
	updatedGame := makeGame("draft")
	repo := &mockGameRepo{
		updateFn: func(_ context.Context, p sqlcgen.UpdateGameParams) (sqlcgen.Game, error) {
			assert.Equal(t, gameID, p.ID)
			assert.Equal(t, ownerID, p.OwnerID)
			assert.Equal(t, "Updated Name", p.Name)
			return updatedGame, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		ID:          gameID.String(),
		Name:        "Updated Name",
		Dev:         "Dev Studio",
		Pitch:       "A short pitch for the game.",
		Description: "A longer description of the game.",
		Bg:          "#ffffff",
		Players:     "1-4",
	}
	resp, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	require.NoError(t, err)
	assert.Equal(t, gameID.String(), resp.ID)
}

func TestCreateOrUpdateGame_Update_InvalidID(t *testing.T) {
	repo := &mockGameRepo{}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		ID:          "not-a-uuid",
		Name:        "My Game",
		Dev:         "Dev Studio",
		Pitch:       "A short pitch for the game.",
		Description: "A longer description of the game.",
		Bg:          "#ffffff",
		Players:     "1-4",
	}
	_, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	require.Error(t, err)
}

func TestCreateOrUpdateGame_AlreadyPublished_SkipsPublish(t *testing.T) {
	alreadyPublished := makeGame("published")
	publishCalled := false
	repo := &mockGameRepo{
		updateFn: func(_ context.Context, _ sqlcgen.UpdateGameParams) (sqlcgen.Game, error) {
			return alreadyPublished, nil
		},
		publishFn: func(_ context.Context, _ sqlcgen.PublishGameParams) (sqlcgen.Game, error) {
			publishCalled = true
			return alreadyPublished, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	req := gamedto.CreateOrUpdateGameRequest{
		ID:           gameID.String(),
		Name:         "My Game",
		Dev:          "Dev Studio",
		Pitch:        "A short pitch for the game.",
		Description:  "A longer description of the game.",
		Bg:           "#ffffff",
		Players:      "1-4",
		Banner:       "https://example.com/banner.jpg",
		PlayStyleIDs: []string{"33333333-3333-3333-3333-333333333333"},
		LinkWeb:      "https://example.com/play",
		GenreIDs:     []string{"11111111-1111-1111-1111-111111111111"},
		PlatformIDs:  []string{"22222222-2222-2222-2222-222222222222"},
	}
	// publish=true but game is already published — Publish should not be called
	resp, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, true)
	require.NoError(t, err)
	assert.False(t, publishCalled, "Publish should not be called when game is already published")
	assert.Equal(t, "published", resp.Status)
}

// --- GetMyGame ---

func TestGetMyGame_Success(t *testing.T) {
	game := makeGame("draft")
	repo := &mockGameRepo{
		getByIDFn: func(_ context.Context, id pgtype.UUID) (sqlcgen.Game, error) {
			assert.Equal(t, gameID, id)
			return game, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	resp, err := svc.GetMyGame(context.Background(), ownerID, gameID.String())
	require.NoError(t, err)
	assert.Equal(t, gameID.String(), resp.ID)
}

func TestGetMyGame_InvalidID(t *testing.T) {
	repo := &mockGameRepo{}
	svc := devsvc.New(repo, newStubUserRepo())

	_, err := svc.GetMyGame(context.Background(), ownerID, "not-a-uuid")
	require.Error(t, err)
}

func TestGetMyGame_ForbiddenWhenNotOwner(t *testing.T) {
	otherOwner := pgtype.UUID{Bytes: [16]byte{99}, Valid: true}
	game := makeGame("draft") // game.OwnerID == ownerID
	repo := &mockGameRepo{
		getByIDFn: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return game, nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	_, err := svc.GetMyGame(context.Background(), otherOwner, gameID.String())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "don't own")
}

func TestGetMyGame_PropagatesRepoError(t *testing.T) {
	wantErr := errors.New("not found")
	repo := &mockGameRepo{
		getByIDFn: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return sqlcgen.Game{}, wantErr
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	_, err := svc.GetMyGame(context.Background(), ownerID, gameID.String())
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

// --- DeleteMyGame ---

func TestDeleteMyGame_Success(t *testing.T) {
	repo := &mockGameRepo{
		deleteFn: func(_ context.Context, p sqlcgen.DeleteGameParams) error {
			assert.Equal(t, gameID, p.ID)
			assert.Equal(t, ownerID, p.OwnerID)
			return nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	err := svc.DeleteMyGame(context.Background(), ownerID, gameID.String())
	require.NoError(t, err)
}

func TestDeleteMyGame_InvalidID(t *testing.T) {
	repo := &mockGameRepo{}
	svc := devsvc.New(repo, newStubUserRepo())

	err := svc.DeleteMyGame(context.Background(), ownerID, "bad-uuid")
	require.Error(t, err)
}

func TestDeleteMyGame_PropagatesRepoError(t *testing.T) {
	wantErr := errors.New("delete failed")
	repo := &mockGameRepo{
		deleteFn: func(_ context.Context, _ sqlcgen.DeleteGameParams) error {
			return wantErr
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())

	err := svc.DeleteMyGame(context.Background(), ownerID, gameID.String())
	require.ErrorIs(t, err, wantErr)
}

func TestCreateOrUpdateGame_Publish_ReportsMissingFields(t *testing.T) {
	svc := devsvc.New(&mockGameRepo{}, newStubUserRepo())
	req := gamedto.CreateOrUpdateGameRequest{
		Slug:    "my-game",
		Name:    "My Game",
		Banner:  "https://example.com/banner.jpg",
		LinkWeb: "https://example.com/play",
		Pitch:   "Jump across the clouds",
	}
	_, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, true)
	require.Error(t, err)
	ae, ok := domain.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "publish_incomplete", ae.KindOrDefault())
	assert.Equal(t, []string{"play_style", "genre", "platform"}, ae.Fields)
}

func TestDeleteMyGame_NotOwnedIsNotFound(t *testing.T) {
	repo := &mockGameRepo{
		deleteFn: func(context.Context, sqlcgen.DeleteGameParams) error { return pgx.ErrNoRows },
	}
	err := devsvc.New(repo, newStubUserRepo()).DeleteMyGame(context.Background(), ownerID, gameID.String())
	ae, ok := domain.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, 404, ae.Code)
}

func TestUnpublishMyGame(t *testing.T) {
	repo := &mockGameRepo{
		unpublishFn: func(_ context.Context, p sqlcgen.UnpublishGameParams) (sqlcgen.Game, error) {
			assert.Equal(t, ownerID, p.OwnerID, "ownership is checked in the query")
			return sqlcgen.Game{ID: gameID, OwnerID: ownerID, Status: "drafted"}, nil
		},
	}
	got, err := devsvc.New(repo, newStubUserRepo()).UnpublishMyGame(context.Background(), ownerID, gameID.String())
	require.NoError(t, err)
	assert.Equal(t, "drafted", got.Status)

	repo.unpublishFn = func(context.Context, sqlcgen.UnpublishGameParams) (sqlcgen.Game, error) {
		return sqlcgen.Game{}, pgx.ErrNoRows
	}
	_, err = devsvc.New(repo, newStubUserRepo()).UnpublishMyGame(context.Background(), ownerID, gameID.String())
	ae, ok := domain.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, 404, ae.Code)
}

func TestListMyGames_AttachesGenres(t *testing.T) {
	other := pgtype.UUID{Bytes: [16]byte{3}, Valid: true}
	genre := pgtype.UUID{Bytes: [16]byte{9}, Valid: true}
	repo := &mockGameRepo{
		listByOwnerFn: func(context.Context, pgtype.UUID) ([]sqlcgen.Game, error) {
			return []sqlcgen.Game{{ID: gameID, OwnerID: ownerID}, {ID: other, OwnerID: ownerID}}, nil
		},
		ownerGenresFn: func(context.Context, pgtype.UUID) ([]sqlcgen.ListOwnerGameGenresRow, error) {
			return []sqlcgen.ListOwnerGameGenresRow{{GameID: gameID, ID: genre, Name: "Puzzle", Slug: "puzzle"}}, nil
		},
	}
	got, err := devsvc.New(repo, newStubUserRepo()).ListMyGames(context.Background(), ownerID)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Len(t, got[0].Genres, 1)
	assert.Equal(t, "Puzzle", got[0].Genres[0].Name)
	assert.Empty(t, got[1].Genres)
}

func TestCreateOrUpdateGame_DraftNeedsOnlyName_SlugFromThaiName(t *testing.T) {
	var created sqlcgen.CreateGameParams
	var clearedGenres = []pgtype.UUID{{Valid: true}}
	repo := &mockGameRepo{
		createFn: func(_ context.Context, p sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
			created = p
			return sqlcgen.Game{ID: gameID, OwnerID: ownerID, Status: "drafted", Slug: p.Slug}, nil
		},
		upsertGenresFn: func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) error {
			clearedGenres = ids
			return nil
		},
	}
	_, err := devsvc.New(repo, newStubUserRepo()).CreateOrUpdateGame(context.Background(), ownerID,
		gamedto.CreateOrUpdateGameRequest{Name: "ลูกไก่ข้ามฟ้า", Dev: "Dev", LinkWeb: "https://example.com/play"}, false)
	require.NoError(t, err)
	assert.Regexp(t, `^game-[0-9a-f]{6}$`, created.Slug)
	assert.Equal(t, "https://example.com/play", created.LinkWeb.String, "links are kept on create")
	assert.Empty(t, clearedGenres, "an empty genre list clears saved genres")
}

func TestCreateOrUpdateGame_PublishNeedsPitch(t *testing.T) {
	_, err := devsvc.New(&mockGameRepo{}, newStubUserRepo()).CreateOrUpdateGame(context.Background(), ownerID,
		gamedto.CreateOrUpdateGameRequest{Name: "Game"}, true)
	ae, ok := domain.AsAppError(err)
	require.True(t, ok)
	assert.Contains(t, ae.Fields, "pitch")
}

func (m *mockGameRepo) UnpublishAllForOwner(context.Context, pgtype.UUID) error { return nil }

// Web editor, REST and MCP all save through CreateOrUpdateGame, so this is the one place
// descriptions are made safe.
func TestCreateOrUpdateGame_CleansDescription(t *testing.T) {
	var stored []byte
	repo := &mockGameRepo{
		createFn: func(_ context.Context, p sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
			stored = p.Description
			return makeGame("draft"), nil
		},
	}
	svc := devsvc.New(repo, newStubUserRepo())
	req := gamedto.CreateOrUpdateGameRequest{
		Slug: "my-game", Name: "My Game", Dev: "Dev Studio",
		Description: `<h2 style="x">วิธีเล่น</h2><p onclick="a()"><em>กด</em> <a href="javascript:x">A</a></p><script>alert(1)</script>`,
	}
	_, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	require.NoError(t, err)
	assert.JSONEq(t, `"<h2>วิธีเล่น</h2><p><em>กด</em> A</p>"`, string(stored))
}

func TestCreateOrUpdateGame_RejectsTooLongDescription(t *testing.T) {
	repo := &mockGameRepo{createFn: func(context.Context, sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
		t.Fatal("must not save")
		return sqlcgen.Game{}, nil
	}}
	svc := devsvc.New(repo, newStubUserRepo())
	req := gamedto.CreateOrUpdateGameRequest{Slug: "my-game", Name: "My Game", Dev: "Dev Studio",
		Description: "<p>" + strings.Repeat("ก", 5001) + "</p>"}
	_, err := svc.CreateOrUpdateGame(context.Background(), ownerID, req, false)
	ae, ok := domain.AsAppError(err)
	require.True(t, ok, "want AppError, got %v", err)
	assert.Equal(t, []string{"description"}, ae.Fields)
}
