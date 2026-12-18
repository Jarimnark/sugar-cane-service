package feedbacksvc_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Jarimnark/sugar-cane-service/internal/domain"
	feedbacksvc "github.com/Jarimnark/sugar-cane-service/internal/service/feedback"
	"github.com/Jarimnark/sugar-cane-service/internal/store/sqlcgen"
	feedbackdto "github.com/Jarimnark/sugar-cane-service/pkg/dto/feedback"
)

// --- mock repo ---

type mockFeedbackRepo struct {
	inserted  []sqlcgen.InsertFeedbackParams
	insertErr error
	listKind  string
	listLimit int32
	rows      []sqlcgen.ListFeedbackRow
}

func (m *mockFeedbackRepo) Insert(_ context.Context, arg sqlcgen.InsertFeedbackParams) (pgtype.UUID, error) {
	if m.insertErr != nil {
		return pgtype.UUID{}, m.insertErr
	}
	m.inserted = append(m.inserted, arg)
	return testFeedbackID, nil
}

func (m *mockFeedbackRepo) DetachUser(context.Context, pgtype.UUID) error { return nil }

func (m *mockFeedbackRepo) List(_ context.Context, kind string, limit int32) ([]sqlcgen.ListFeedbackRow, error) {
	m.listKind, m.listLimit = kind, limit
	return m.rows, nil
}

var (
	testFeedbackID  = pgtype.UUID{Bytes: [16]byte{99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99}, Valid: true}
	testFeedbackIDS = "63636363-6363-6363-6363-636363636363"
	testUserID      = pgtype.UUID{Bytes: [16]byte{16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, Valid: true}
)

// --- Create: validation ---

func TestCreate_Validation(t *testing.T) {
	cases := []struct {
		name      string
		req       feedbackdto.CreateFeedbackRequest
		wantField string
		wantKind  string
	}{
		{"missing kind", feedbackdto.CreateFeedbackRequest{Message: "hi"}, "kind", "invalid_field"},
		{"unknown kind", feedbackdto.CreateFeedbackRequest{Kind: "bug", Message: "hi"}, "kind", "invalid_field"},
		{"kind is case-sensitive", feedbackdto.CreateFeedbackRequest{Kind: "Idea", Message: "hi"}, "kind", "invalid_field"},
		{"empty message", feedbackdto.CreateFeedbackRequest{Kind: "idea"}, "message", "required"},
		{"blank message", feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: " \n\t "}, "message", "required"},
		{"message too long", feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: strings.Repeat("a", 1001)}, "message", "too_long"},
		{"thai message too long", feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: strings.Repeat("ก", 1001)}, "message", "too_long"},
		{"contact too long", feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi", Contact: strings.Repeat("x", 201)}, "contact", "too_long"},
		{"listing without contact", feedbackdto.CreateFeedbackRequest{Kind: "listing", Message: "list my game"}, "contact", "required"},
		{"listing with blank contact", feedbackdto.CreateFeedbackRequest{Kind: "listing", Message: "list my game", Contact: "   "}, "contact", "required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockFeedbackRepo{}
			_, err := feedbacksvc.New(repo).Create(context.Background(), pgtype.UUID{}, tc.req)
			require.Error(t, err)
			ae, ok := domain.AsAppError(err)
			require.True(t, ok, "want AppError, got %T", err)
			assert.Equal(t, 400, ae.Code)
			assert.Equal(t, tc.wantKind, ae.KindOrDefault())
			assert.Equal(t, []string{tc.wantField}, ae.Fields)
			assert.Empty(t, repo.inserted, "nothing is stored on a validation error")
		})
	}
}

func TestCreate_Valid(t *testing.T) {
	cases := []struct {
		name string
		req  feedbackdto.CreateFeedbackRequest
		want sqlcgen.InsertFeedbackParams
	}{
		{
			"idea, trimmed, contact optional",
			feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "  add dark mode \n", Page: " /game/lumi "},
			sqlcgen.InsertFeedbackParams{Kind: "idea", Message: "add dark mode", Page: "/game/lumi"},
		},
		{
			"listing with contact",
			feedbackdto.CreateFeedbackRequest{Kind: "listing", Message: "please list Tide", Contact: " line: @tide "},
			sqlcgen.InsertFeedbackParams{Kind: "listing", Message: "please list Tide", Contact: "line: @tide"},
		},
		{
			"message and contact at the limit (runes, not bytes)",
			feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: strings.Repeat("ก", 1000), Contact: strings.Repeat("ข", 200)},
			sqlcgen.InsertFeedbackParams{Kind: "idea", Message: strings.Repeat("ก", 1000), Contact: strings.Repeat("ข", 200)},
		},
		{
			"page not starting with / is dropped",
			feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi", Page: "https://evil.example/x"},
			sqlcgen.InsertFeedbackParams{Kind: "idea", Message: "hi"},
		},
		{
			"page over 300 chars is dropped",
			feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi", Page: "/" + strings.Repeat("p", 300)},
			sqlcgen.InsertFeedbackParams{Kind: "idea", Message: "hi"},
		},
		{
			"page of exactly 300 chars is kept",
			feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi", Page: "/" + strings.Repeat("p", 299)},
			sqlcgen.InsertFeedbackParams{Kind: "idea", Message: "hi", Page: "/" + strings.Repeat("p", 299)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockFeedbackRepo{}
			resp, err := feedbacksvc.New(repo).Create(context.Background(), pgtype.UUID{}, tc.req)
			require.NoError(t, err)
			assert.Equal(t, testFeedbackIDS, resp.ID)
			require.Len(t, repo.inserted, 1)
			assert.Equal(t, tc.want, repo.inserted[0])
		})
	}
}

func TestCreate_UserFromSessionOnly(t *testing.T) {
	repo := &mockFeedbackRepo{}
	_, err := feedbacksvc.New(repo).Create(context.Background(), testUserID, feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi"})
	require.NoError(t, err)
	require.Len(t, repo.inserted, 1)
	assert.Equal(t, testUserID, repo.inserted[0].UserID)

	_, err = feedbacksvc.New(repo).Create(context.Background(), pgtype.UUID{}, feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi"})
	require.NoError(t, err)
	assert.False(t, repo.inserted[1].UserID.Valid, "guest feedback has no user")
}

func TestCreate_InsertError(t *testing.T) {
	repo := &mockFeedbackRepo{insertErr: errors.New("db down")}
	_, err := feedbacksvc.New(repo).Create(context.Background(), pgtype.UUID{}, feedbackdto.CreateFeedbackRequest{Kind: "idea", Message: "hi"})
	require.Error(t, err)
	_, isApp := domain.AsAppError(err)
	assert.False(t, isApp, "db errors surface as 500, not as a validation error")
}

// --- List ---

func TestList(t *testing.T) {
	created := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	repo := &mockFeedbackRepo{rows: []sqlcgen.ListFeedbackRow{{
		ID: testFeedbackID, Kind: "listing", Message: "list Tide", Contact: "a@b.c", Page: "/",
		FromMember: true, CreatedAt: pgtype.Timestamptz{Time: created, Valid: true},
	}}}
	s := feedbacksvc.New(repo)

	items, err := s.List(context.Background(), "listing", 10)
	require.NoError(t, err)
	assert.Equal(t, "listing", repo.listKind)
	assert.Equal(t, int32(10), repo.listLimit)
	assert.Equal(t, []feedbackdto.FeedbackItem{{
		ID: testFeedbackIDS, Kind: "listing", Message: "list Tide", Contact: "a@b.c", Page: "/",
		FromMember: true, CreatedAt: created,
	}}, items)

	limits := map[int]int32{0: 50, -1: 50, 200: 200, 999: 200}
	for in, want := range limits {
		_, err := s.List(context.Background(), "", in)
		require.NoError(t, err)
		assert.Equal(t, want, repo.listLimit, "limit %d", in)
	}

	_, err = s.List(context.Background(), "bug", 10)
	require.Error(t, err)
}
