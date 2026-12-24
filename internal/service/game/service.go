package gamesvc

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	gamedto "github.com/Jarimnark/sugar-cane-service/pkg/dto/game"
)

type Service interface {
	Home(ctx context.Context, viewer pgtype.UUID) (*gamedto.HomeResponse, error)
	MasterOption(ctx context.Context) (*gamedto.MasterOptionResponse, error)
	CategoryDetail(ctx context.Context) (*gamedto.CategoryDetailResponse, error)
	List(ctx context.Context, req gamedto.ListRequest, viewer pgtype.UUID) (*gamedto.ListResponse, error)
	Suggest(ctx context.Context, q string) ([]gamedto.SuggestItem, error)
	// GetGame accepts a game ID or its slug.
	GetGame(ctx context.Context, idOrSlug string, viewer pgtype.UUID) (*gamedto.GameResponse, error)
	RelatedGames(ctx context.Context, id string, viewer pgtype.UUID) ([]gamedto.GameResponse, error)
	DeveloperProfile(ctx context.Context, userID string, viewer pgtype.UUID) (*gamedto.DeveloperProfile, error)
	RecordEvent(ctx context.Context, id, kind, viewerKey string, userID pgtype.UUID) error
}
