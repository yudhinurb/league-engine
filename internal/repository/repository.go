package repository

import (
	"context"
	"league-engine/internal/domain"

	"github.com/google/uuid"
)

// Repository mendefinisikan interface untuk semua operasi data.
// Dengan menggunakan interface, kita bisa menukar implementasi database di masa depan
// (misal: dari Postgres ke MySQL) tanpa harus mengubah logika bisnis.
type Repository interface {
	// League methods
	CreateLeague(ctx context.Context, league *domain.League) error
	GetLeagueByID(ctx context.Context, leagueID uuid.UUID) (*domain.League, error)

	// Team methods
	CreateTeam(ctx context.Context, team *domain.Team) error
	GetTeamsByLeagueID(ctx context.Context, leagueID uuid.UUID) ([]domain.Team, error)

	// Match methods
	CreateMatches(ctx context.Context, matches []domain.Match) error
	HasMatches(ctx context.Context, leagueID uuid.UUID) (bool, error)
	GetMatchByID(ctx context.Context, matchID uuid.UUID) (*domain.Match, error)
	UpdateMatch(ctx context.Context, match *domain.Match) error
	GetMatchesByLeagueID(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error)
	GetMatchesByLeagueIDAndRound(ctx context.Context, leagueID uuid.UUID, round int) ([]domain.Match, error)
	GetMatchesByLeagueIDAndTeam(ctx context.Context, leagueID uuid.UUID, teamID uuid.UUID) ([]domain.Match, error)
}
