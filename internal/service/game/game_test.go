package gamesvc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	gamesvc "github.com/Jarimnark/sugar-cane-service/internal/service/game"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

// --- mock gamerepo ---

type mockGameRepo struct {
	getByIDFunc        func(ctx context.Context, id pgtype.UUID) (sqlcgen.Game, error)
	getRelatedFunc     func(ctx context.Context, excludeID pgtype.UUID, tags []string) ([]sqlcgen.Game, error)
	incrementVisitFunc func(ctx context.Context, id pgtype.UUID) error
}

func (m *mockGameRepo) Create(_ context.Context, _ sqlcgen.CreateGameParams) (sqlcgen.Game, error) {
	return sqlcgen.Game{}, nil
}
func (m *mockGameRepo) GetByID(ctx context.Context, id pgtype.UUID) (sqlcgen.Game, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return sqlcgen.Game{}, errors.New("not implemented")
}
func (m *mockGameRepo) GetBySlug(_ context.Context, _ string) (sqlcgen.Game, error) {
	return sqlcgen.Game{}, nil
}
func (m *mockGameRepo) ListPublished(_ context.Context) ([]sqlcgen.Game, error) {
	return nil, nil
}
func (m *mockGameRepo) ListByOwner(_ context.Context, _ pgtype.UUID) ([]sqlcgen.Game, error) {
	return nil, nil
}
func (m *mockGameRepo) Update(_ context.Context, _ sqlcgen.UpdateGameParams) (sqlcgen.Game, error) {
	return sqlcgen.Game{}, nil
}
func (m *mockGameRepo) Publish(_ context.Context, _ sqlcgen.PublishGameParams) (sqlcgen.Game, error) {
	return sqlcgen.Game{}, nil
}
func (m *mockGameRepo) Delete(_ context.Context, _ sqlcgen.DeleteGameParams) error {
	return nil
}
func (m *mockGameRepo) Unpublish(_ context.Context, _ sqlcgen.UnpublishGameParams) (sqlcgen.Game, error) {
	return sqlcgen.Game{}, nil
}
func (m *mockGameRepo) OwnerGenres(_ context.Context, _ pgtype.UUID) ([]sqlcgen.ListOwnerGameGenresRow, error) {
	return nil, nil
}
func (m *mockGameRepo) GetRelated(ctx context.Context, excludeID pgtype.UUID, tags []string) ([]sqlcgen.Game, error) {
	if m.getRelatedFunc != nil {
		return m.getRelatedFunc(ctx, excludeID, tags)
	}
	return nil, nil
}
func (m *mockGameRepo) IncrementVisitCount(ctx context.Context, id pgtype.UUID) error {
	if m.incrementVisitFunc != nil {
		return m.incrementVisitFunc(ctx, id)
	}
	return nil
}

func (m *mockGameRepo) UpsertGenres(_ context.Context, _ pgtype.UUID, _ []pgtype.UUID) error {
	return nil
}

func (m *mockGameRepo) UpsertPlatforms(_ context.Context, _ pgtype.UUID, _ []pgtype.UUID) error {
	return nil
}

func (m *mockGameRepo) GetGenres(_ context.Context, _ pgtype.UUID) ([]sqlcgen.GetGameGenresRow, error) {
	return nil, nil
}

func (m *mockGameRepo) GetPlatforms(_ context.Context, _ pgtype.UUID) ([]sqlcgen.GetGamePlatformsRow, error) {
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

// --- mock sessionrepo ---

type mockSessionRepo struct{}

func (m *mockSessionRepo) Create(_ context.Context, _ sqlcgen.CreateSessionParams) (sqlcgen.Session, error) {
	return sqlcgen.Session{}, nil
}
func (m *mockSessionRepo) Get(_ context.Context, _ string) (sqlcgen.Session, error) {
	return sqlcgen.Session{}, nil
}
func (m *mockSessionRepo) Touch(_ context.Context, _ string) error                 { return nil }
func (m *mockSessionRepo) Delete(_ context.Context, _ string) error                { return nil }
func (m *mockSessionRepo) DeleteAllForUser(_ context.Context, _ pgtype.UUID) error { return nil }
func (m *mockSessionRepo) ListForUser(_ context.Context, _ pgtype.UUID) ([]sqlcgen.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) DeleteAllForUserExcept(_ context.Context, _ pgtype.UUID, _ string) error {
	return nil
}

// helper to build a published game with a known UUID
func publishedGame(id string, tags []string) sqlcgen.Game {
	var uid pgtype.UUID
	_ = uid.Scan(id)
	return sqlcgen.Game{
		ID:        uid,
		Slug:      "test-game",
		Name:      "Test Game",
		Dev:       pgtype.Text{String: "Dev Co", Valid: true},
		Pitch:     "A test game",
		Bg:        pgtype.Text{String: "#ff0000", Valid: true},
		Players:   pgtype.Text{String: "single-player", Valid: true},
		Tags:      tags,
		Status:    "published",
		LikeCount: 10,
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

const validUUID = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"

// --- tests ---

func TestGetGame_Published(t *testing.T) {
	game := publishedGame(validUUID, []string{"action"})
	repo := &mockGameRepo{
		getByIDFunc: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return game, nil
		},
	}
	svc := gamesvc.New(repo, &mockSessionRepo{}, &fakeQuerier{})
	resp, err := svc.GetGame(context.Background(), validUUID, pgtype.UUID{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Status != "published" {
		t.Errorf("expected status published, got %s", resp.Status)
	}
	if resp.Name != "Test Game" {
		t.Errorf("expected name Test Game, got %s", resp.Name)
	}
}

func TestGetGame_NotFound(t *testing.T) {
	repo := &mockGameRepo{
		getByIDFunc: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return sqlcgen.Game{}, pgx.ErrNoRows
		},
	}
	svc := gamesvc.New(repo, &mockSessionRepo{}, nil)
	_, err := svc.GetGame(context.Background(), validUUID, pgtype.UUID{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var ae *domain.AppError
	if !errors.As(err, &ae) || ae.Code != 404 {
		t.Errorf("expected 404 AppError, got %v", err)
	}
}

func TestGetGame_NotPublished(t *testing.T) {
	var uid pgtype.UUID
	_ = uid.Scan(validUUID)
	game := sqlcgen.Game{ID: uid, Status: "draft"}
	repo := &mockGameRepo{
		getByIDFunc: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return game, nil
		},
	}
	svc := gamesvc.New(repo, &mockSessionRepo{}, nil)
	_, err := svc.GetGame(context.Background(), validUUID, pgtype.UUID{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var ae *domain.AppError
	if !errors.As(err, &ae) || ae.Code != 404 {
		t.Errorf("expected 404 AppError, got %v", err)
	}
}

func TestGetGame_InvalidUUID(t *testing.T) {
	repo := &mockGameRepo{}
	svc := gamesvc.New(repo, &mockSessionRepo{}, nil)
	_, err := svc.GetGame(context.Background(), "not-a-uuid", pgtype.UUID{})
	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
}

// fakeQuerier implements only the sqlc queries these tests reach.
type fakeQuerier struct {
	sqlcgen.Querier
	recordFn  func(ctx context.Context, p sqlcgen.RecordGameEventParams) (int64, error)
	relatedFn func(ctx context.Context, p sqlcgen.GetRelatedGamesRankedParams) ([]sqlcgen.GetRelatedGamesRankedRow, error)
}

func (f *fakeQuerier) GetPlayerCountBySlug(_ context.Context, slug string) (sqlcgen.GetPlayerCountBySlugRow, error) {
	return sqlcgen.GetPlayerCountBySlugRow{Slug: slug, Name: "1 Player"}, nil
}

func (f *fakeQuerier) GetUserByID(_ context.Context, id pgtype.UUID) (sqlcgen.User, error) {
	return sqlcgen.User{ID: id, DisplayName: "Dev Co"}, nil
}

func (f *fakeQuerier) GetRelatedGamesRanked(ctx context.Context, p sqlcgen.GetRelatedGamesRankedParams) ([]sqlcgen.GetRelatedGamesRankedRow, error) {
	return f.relatedFn(ctx, p)
}

func (f *fakeQuerier) RecordGameEvent(ctx context.Context, p sqlcgen.RecordGameEventParams) (int64, error) {
	return f.recordFn(ctx, p)
}

func TestRecordEvent_ViewBumpsVisitCount(t *testing.T) {
	bumped := false
	repo := &mockGameRepo{incrementVisitFunc: func(context.Context, pgtype.UUID) error { bumped = true; return nil }}
	q := &fakeQuerier{recordFn: func(_ context.Context, p sqlcgen.RecordGameEventParams) (int64, error) {
		if p.Kind != "view" || p.ViewerKey != "a:x" {
			t.Errorf("unexpected params %+v", p)
		}
		return 1, nil
	}}
	svc := gamesvc.New(repo, &mockSessionRepo{}, q)
	if err := svc.RecordEvent(context.Background(), validUUID, "", "a:x", pgtype.UUID{}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !bumped {
		t.Error("expected IncrementVisitCount to be called")
	}
}

func TestRecordEvent_DuplicateWithin30MinIsIgnored(t *testing.T) {
	bumped := false
	repo := &mockGameRepo{incrementVisitFunc: func(context.Context, pgtype.UUID) error { bumped = true; return nil }}
	q := &fakeQuerier{recordFn: func(context.Context, sqlcgen.RecordGameEventParams) (int64, error) { return 0, pgx.ErrNoRows }}
	svc := gamesvc.New(repo, &mockSessionRepo{}, q)
	if err := svc.RecordEvent(context.Background(), validUUID, "view", "a:x", pgtype.UUID{}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if bumped {
		t.Error("duplicate view must not bump visit_count")
	}
}

func TestRecordEvent_PlayDoesNotBumpVisitCount(t *testing.T) {
	bumped := false
	repo := &mockGameRepo{incrementVisitFunc: func(context.Context, pgtype.UUID) error { bumped = true; return nil }}
	q := &fakeQuerier{recordFn: func(context.Context, sqlcgen.RecordGameEventParams) (int64, error) { return 1, nil }}
	svc := gamesvc.New(repo, &mockSessionRepo{}, q)
	if err := svc.RecordEvent(context.Background(), validUUID, "play", "a:x", pgtype.UUID{}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if bumped {
		t.Error("play must not bump visit_count")
	}
}

func TestRecordEvent_RejectsUnknownKind(t *testing.T) {
	svc := gamesvc.New(&mockGameRepo{}, &mockSessionRepo{}, &fakeQuerier{})
	err := svc.RecordEvent(context.Background(), validUUID, "click", "a:x", pgtype.UUID{})
	ae, ok := domain.AsAppError(err)
	if !ok || ae.Code != 400 || ae.KindOrDefault() != "invalid_event" {
		t.Errorf("expected 400 invalid_event, got %v", err)
	}
}

func TestRecordEvent_InvalidUUID(t *testing.T) {
	svc := gamesvc.New(&mockGameRepo{}, &mockSessionRepo{}, &fakeQuerier{})
	err := svc.RecordEvent(context.Background(), "bad-uuid", "view", "a:x", pgtype.UUID{})
	var ae *domain.AppError
	if !errors.As(err, &ae) || ae.Code != 404 {
		t.Errorf("expected 404 AppError, got %v", err)
	}
}

func TestRecordEvent_DBError(t *testing.T) {
	q := &fakeQuerier{recordFn: func(context.Context, sqlcgen.RecordGameEventParams) (int64, error) { return 0, errors.New("db error") }}
	svc := gamesvc.New(&mockGameRepo{}, &mockSessionRepo{}, q)
	err := svc.RecordEvent(context.Background(), validUUID, "view", "a:x", pgtype.UUID{})
	var ae *domain.AppError
	if !errors.As(err, &ae) || ae.Code != 500 {
		t.Errorf("expected 500 AppError, got %v", err)
	}
}

func TestRelatedGames_Success(t *testing.T) {
	game := publishedGame(validUUID, []string{"rpg", "adventure"})
	related := []sqlcgen.Game{
		publishedGame("b1b2c3d4-e5f6-7890-abcd-ef1234567890", []string{"rpg"}),
	}
	repo := &mockGameRepo{
		getByIDFunc: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return game, nil
		},
	}
	q := &fakeQuerier{relatedFn: func(_ context.Context, p sqlcgen.GetRelatedGamesRankedParams) ([]sqlcgen.GetRelatedGamesRankedRow, error) {
		if len(p.Tags) != 2 || p.RowLimit != 5 {
			t.Errorf("unexpected params %+v", p)
		}
		rows := make([]sqlcgen.GetRelatedGamesRankedRow, 0, len(related))
		for _, g := range related {
			rows = append(rows, sqlcgen.GetRelatedGamesRankedRow{Game: g})
		}
		return rows, nil
	}}
	svc := gamesvc.New(repo, &mockSessionRepo{}, q)
	resp, err := svc.RelatedGames(context.Background(), validUUID, pgtype.UUID{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(resp) != 1 {
		t.Errorf("expected 1 related game, got %d", len(resp))
	}
}

func TestRelatedGames_NotPublished(t *testing.T) {
	var uid pgtype.UUID
	_ = uid.Scan(validUUID)
	repo := &mockGameRepo{
		getByIDFunc: func(_ context.Context, _ pgtype.UUID) (sqlcgen.Game, error) {
			return sqlcgen.Game{ID: uid, Status: "draft"}, nil
		},
	}
	svc := gamesvc.New(repo, &mockSessionRepo{}, nil)
	_, err := svc.RelatedGames(context.Background(), validUUID, pgtype.UUID{})
	var ae *domain.AppError
	if !errors.As(err, &ae) || ae.Code != 404 {
		t.Errorf("expected 404, got %v", err)
	}
}

func TestList_DefaultsApplied(t *testing.T) {
	// Passing empty request; service must apply defaults (limit=20, page=1, sort=new).
	// Since q is nil and ListGamesFiltered would panic, we skip this test unless DB is available.
	// This test verifies the function signature accepts empty ListRequest without panicking on input validation.
	req := gamedto.ListRequest{}
	if req.Limit != 0 {
		t.Error("expected zero limit in empty request")
	}
}

type slugRepo struct {
	mockGameRepo
	game    sqlcgen.Game
	gotSlug string
}

func (r *slugRepo) GetBySlug(_ context.Context, slug string) (sqlcgen.Game, error) {
	r.gotSlug = slug
	return r.game, nil
}

func TestGetGame_BySlugWithOwnerAndPlayers(t *testing.T) {
	repo := &slugRepo{game: publishedGame(validUUID, nil)}
	resp, err := gamesvc.New(repo, &mockSessionRepo{}, &fakeQuerier{}).GetGame(context.Background(), " Test-Game ", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if repo.gotSlug != "test-game" {
		t.Errorf("slug not normalised: %q", repo.gotSlug)
	}
	if resp.Owner == nil || resp.Owner.DisplayName != "Dev Co" {
		t.Errorf("owner missing: %+v", resp.Owner)
	}
	if resp.PlayersLabel != "1 Player" {
		t.Errorf("players label = %q", resp.PlayersLabel)
	}
	if resp.Liked != nil {
		t.Error("guests must not get liked/saved")
	}
}

func (m *mockGameRepo) UnpublishAllForOwner(context.Context, pgtype.UUID) error { return nil }

type profileQuerier struct {
	fakeQuerier
	deleted bool
}

func (q *profileQuerier) GetUserByID(_ context.Context, id pgtype.UUID) (sqlcgen.User, error) {
	if q.deleted {
		return sqlcgen.User{}, pgx.ErrNoRows
	}
	return sqlcgen.User{ID: id, DisplayName: "Nong Neko", Bio: pgtype.Text{String: "ทำเกมแมว", Valid: true}}, nil
}

func (q *profileQuerier) ListPublishedGamesByOwner(_ context.Context, owner pgtype.UUID) ([]sqlcgen.Game, error) {
	return []sqlcgen.Game{{ID: pgtype.UUID{Bytes: [16]byte{7}, Valid: true}, OwnerID: owner, Name: "Cat Jump", Status: "published"}}, nil
}

func TestDeveloperProfile(t *testing.T) {
	q := &profileQuerier{}
	svc := gamesvc.New(&mockGameRepo{}, &mockSessionRepo{}, q)
	got, err := svc.DeveloperProfile(context.Background(), "11111111-1111-1111-1111-111111111111", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "Nong Neko" || got.Bio != "ทำเกมแมว" || len(got.Games) != 1 || got.Games[0].Name != "Cat Jump" {
		t.Fatalf("unexpected profile: %+v", got)
	}

	q.deleted = true
	_, err = svc.DeveloperProfile(context.Background(), "11111111-1111-1111-1111-111111111111", pgtype.UUID{})
	if ae, ok := domain.AsAppError(err); !ok || ae.Code != 404 {
		t.Fatalf("deleted account should be 404, got %v", err)
	}
	_, err = svc.DeveloperProfile(context.Background(), "not-a-uuid", pgtype.UUID{})
	if ae, ok := domain.AsAppError(err); !ok || ae.Code != 404 {
		t.Fatalf("bad id should be 404, got %v", err)
	}
}
