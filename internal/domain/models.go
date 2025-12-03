package domain

import (
	"time"

	"github.com/google/uuid"
)

// CompetitionType defines the type of league competition.
type CompetitionType string

const (
	RoundRobin       CompetitionType = "round_robin"
	DoubleRoundRobin CompetitionType = "double_round_robin"
)

// MatchStatus defines the status of a match.
type MatchStatus string

const (
	StatusScheduled MatchStatus = "scheduled"
	StatusFinished  MatchStatus = "finished"
	StatusPostponed MatchStatus = "postponed"
)

// League represents a football league.
type League struct {
	ID              uuid.UUID       `db:"id"`
	Name            string          `db:"name"`
	CompetitionType CompetitionType `db:"competition_type"`
	CreatedAt       time.Time       `db:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at"`
}

// Team represents a football team in a league.
type Team struct {
	ID        uuid.UUID `db:"id"`
	LeagueID  uuid.UUID `db:"league_id"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Match represents a match between two teams.
type Match struct {
	ID         uuid.UUID   `db:"id"`
	LeagueID   uuid.UUID   `db:"league_id"`
	Round      *int        `db:"round"`
	HomeTeamID uuid.UUID   `db:"home_team_id"`
	AwayTeamID uuid.UUID   `db:"away_team_id"`
	HomeScore  *int        `db:"home_score"`
	AwayScore  *int        `db:"away_score"`
	MatchDate  *time.Time  `db:"match_date"`
	Status     MatchStatus `db:"status"`
	CreatedAt  time.Time   `db:"created_at"`
	UpdatedAt  time.Time   `db:"updated_at"`
}

// StandingRow represents a single row in the league standings.
// This is a calculated struct, not a direct table mapping.
type StandingRow struct {
	TeamID         uuid.UUID `json:"team_id"`
	TeamName       string    `json:"team_name"`
	Played         int       `json:"played"`
	Won            int       `json:"won"`
	Drawn          int       `json:"drawn"`
	Lost           int       `json:"lost"`
	GoalsFor       int       `json:"goals_for"`
	GoalsAgainst   int       `json:"goals_against"`
	GoalDifference int       `json:"goal_difference"`
	Points         int       `json:"points"`
}
