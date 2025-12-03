package repository

import (
	"context"
	"league-engine/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// postgresRepository is a concrete implementation of the Repository interface for PostgreSQL.
type postgresRepository struct {
	db *sqlx.DB
}

// NewPostgresRepository creates a new instance of the PostgreSQL repository.
func NewPostgresRepository(db *sqlx.DB) Repository {
	return &postgresRepository{db: db}
}

// CreateLeague inserts a new league into the database.
func (r *postgresRepository) CreateLeague(ctx context.Context, league *domain.League) error {
	query := `INSERT INTO leagues (name, competition_type)
			   VALUES ($1, $2)
			   RETURNING id, created_at, updated_at`

	return r.db.GetContext(ctx, league, query, league.Name, league.CompetitionType)
}

// GetLeagueByID retrieves a league by its ID.
func (r *postgresRepository) GetLeagueByID(ctx context.Context, leagueID uuid.UUID) (*domain.League, error) {
	var league domain.League
	query := `SELECT * FROM leagues WHERE id = $1`
	if err := r.db.GetContext(ctx, &league, query, leagueID); err != nil {
		return nil, err
	}
	return &league, nil
}

// CreateTeam inserts a new team into the database.
func (r *postgresRepository) CreateTeam(ctx context.Context, team *domain.Team) error {
	query := `INSERT INTO teams (league_id, name)
			   VALUES ($1, $2)
			   RETURNING id, created_at, updated_at`

	return r.db.GetContext(ctx, team, query, team.LeagueID, team.Name)
}

// GetTeamsByLeagueID retrieves all teams in a league.
func (r *postgresRepository) GetTeamsByLeagueID(ctx context.Context, leagueID uuid.UUID) ([]domain.Team, error) {
	var teams []domain.Team
	query := `SELECT id, league_id, name, created_at, updated_at FROM teams WHERE league_id = $1 ORDER BY name`
	if err := r.db.SelectContext(ctx, &teams, query, leagueID); err != nil {
		return nil, err
	}
	return teams, nil
}

// GetMatchByID retrieves a match by its ID.
func (r *postgresRepository) GetMatchByID(ctx context.Context, matchID uuid.UUID) (*domain.Match, error) {
	var match domain.Match
	query := `SELECT * FROM matches WHERE id = $1`
	if err := r.db.GetContext(ctx, &match, query, matchID); err != nil {
		return nil, err
	}
	return &match, nil
}

// UpdateMatch updates match data in the database.
func (r *postgresRepository) UpdateMatch(ctx context.Context, match *domain.Match) error {
	query := `UPDATE matches SET
				home_score = $1,
				away_score = $2,
				status = $3,
				match_date = $4,
				updated_at = NOW()
			  WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query,
		match.HomeScore,
		match.AwayScore,
		match.Status,
		match.MatchDate,
		match.ID)
	return err
}

// GetMatchesByLeagueID retrieves all matches for a league.
func (r *postgresRepository) GetMatchesByLeagueID(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error) {
	var matches []domain.Match
	query := `SELECT * FROM matches WHERE league_id = $1 ORDER BY round, match_date`
	if err := r.db.SelectContext(ctx, &matches, query, leagueID); err != nil {
		return nil, err
	}
	return matches, nil
}

// CreateMatches performs a bulk insert for matches in a single transaction.
func (r *postgresRepository) CreateMatches(ctx context.Context, matches []domain.Match) error {
	if len(matches) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO matches (id, league_id, round, home_team_id, away_team_id, status) VALUES ($1, $2, $3, $4, $5, $6)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, match := range matches {
		if _, err := stmt.ExecContext(ctx, match.ID, match.LeagueID, match.Round, match.HomeTeamID, match.AwayTeamID, match.Status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// HasMatches checks if a league already has matches scheduled.
func (r *postgresRepository) HasMatches(ctx context.Context, leagueID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM matches WHERE league_id = $1)`
	if err := r.db.GetContext(ctx, &exists, query, leagueID); err != nil {
		return false, err
	}
	return exists, nil
}

// GetMatchesByLeagueIDAndRound retrieves matches for a specific round in a league.
func (r *postgresRepository) GetMatchesByLeagueIDAndRound(ctx context.Context, leagueID uuid.UUID, round int) ([]domain.Match, error) {
	var matches []domain.Match
	query := `SELECT * FROM matches WHERE league_id = $1 AND round = $2 ORDER BY match_date`
	if err := r.db.SelectContext(ctx, &matches, query, leagueID, round); err != nil {
		return nil, err
	}
	return matches, nil
}

// GetMatchesByLeagueIDAndTeam retrieves matches for a specific team in a league.
func (r *postgresRepository) GetMatchesByLeagueIDAndTeam(ctx context.Context, leagueID uuid.UUID, teamID uuid.UUID) ([]domain.Match, error) {
	var matches []domain.Match
	query := `SELECT * FROM matches WHERE league_id = $1 AND (home_team_id = $2 OR away_team_id = $2) ORDER BY round, match_date`
	if err := r.db.SelectContext(ctx, &matches, query, leagueID, teamID); err != nil {
		return nil, err
	}
	return matches, nil
}
