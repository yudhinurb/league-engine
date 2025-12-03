package service

import (
	"context"
	"database/sql"
	"errors"
	"league-engine/internal/domain"
	"league-engine/internal/repository"
	"math/rand"
	"sort" // For sorting standings
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput         = errors.New("invalid input")
	ErrLeagueNotFound       = errors.New("league not found")
	ErrScheduleExists       = errors.New("schedule for this league already exists")
	ErrNotEnoughTeams       = errors.New("not enough teams to generate a schedule (minimum 2)")
	ErrMatchNotFound        = errors.New("match not found")
	ErrMatchAlreadyFinished = errors.New("match already finished")
	ErrInvalidScore         = errors.New("invalid score provided")
)

// Service defines the interface for the business logic layer.
type Service interface {
	CreateLeague(ctx context.Context, name string, compType domain.CompetitionType) (*domain.League, error)
	CreateTeam(ctx context.Context, leagueID uuid.UUID, name string) (*domain.Team, error)
	GenerateSchedule(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error)
	UpdateMatchResult(ctx context.Context, matchID uuid.UUID, homeScore, awayScore *int, status domain.MatchStatus) (*domain.Match, error)
	GetLeagueStandings(ctx context.Context, leagueID uuid.UUID) ([]domain.StandingRow, error)
	GetSchedule(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error)
	GetScheduleByRound(ctx context.Context, leagueID uuid.UUID, round int) ([]domain.Match, error)
	GetScheduleByTeam(ctx context.Context, leagueID uuid.UUID, teamID uuid.UUID) ([]domain.Match, error)
}

// leagueService is the concrete implementation of the Service interface.
type leagueService struct {
	repo repository.Repository
}

// NewService creates a new instance of the service.
func NewService(repo repository.Repository) Service {
	return &leagueService{repo: repo}
}

// CreateLeague creates a new league, including basic validation.
func (s *leagueService) CreateLeague(ctx context.Context, name string, compType domain.CompetitionType) (*domain.League, error) {
	if name == "" {
		return nil, ErrInvalidInput
	}
	if compType != domain.RoundRobin && compType != domain.DoubleRoundRobin {
		return nil, ErrInvalidInput
	}
	league := &domain.League{
		Name:            name,
		CompetitionType: compType,
	}
	err := s.repo.CreateLeague(ctx, league)
	if err != nil {
		return nil, err
	}
	return league, nil
}

// CreateTeam creates a new team and adds it to a league.
func (s *leagueService) CreateTeam(ctx context.Context, leagueID uuid.UUID, name string) (*domain.Team, error) {
	if name == "" {
		return nil, ErrInvalidInput
	}
	team := &domain.Team{
		LeagueID: leagueID,
		Name:     name,
	}
	if err := s.repo.CreateTeam(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

// GenerateSchedule creates a round-robin schedule for a league.
func (s *leagueService) GenerateSchedule(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error) {
	league, err := s.repo.GetLeagueByID(ctx, leagueID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrLeagueNotFound
		}
		return nil, err
	}

	exists, err := s.repo.HasMatches(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrScheduleExists
	}

	teams, err := s.repo.GetTeamsByLeagueID(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if len(teams) < 2 {
		return nil, ErrNotEnoughTeams
	}

	// Randomize teams to ensure non-monotonous schedule
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(teams), func(i, j int) { teams[i], teams[j] = teams[j], teams[i] })

	// If odd number of teams, add a dummy team for "bye"
	if len(teams)%2 != 0 {
		teams = append(teams, domain.Team{ID: uuid.Nil, Name: "BYE"})
	}

	numTeams := len(teams)
	numRounds := numTeams - 1
	matchesPerRound := numTeams / 2
	var allMatches []domain.Match

	// Round-Robin Algorithm Execution
	for round := 0; round < numRounds; round++ {
		for i := 0; i < matchesPerRound; i++ {
			home := teams[i]
			away := teams[numTeams-1-i]

			// Skip matches involving dummy team
			if home.ID == uuid.Nil || away.ID == uuid.Nil {
				continue
			}

			// Alternate home/away for the first team to balance
			if i == 0 && round%2 == 1 {
				home, away = away, home
			}

			match := domain.Match{
				ID:         uuid.New(),
				LeagueID:   leagueID,
				Round:      pointy(round + 1),
				HomeTeamID: home.ID,
				AwayTeamID: away.ID,
				Status:     domain.StatusScheduled,
			}
			allMatches = append(allMatches, match)
		}

		// Rotate teams for next round, keep first team fixed.
		// Example: [T1, T2, T3, T4, T5, T6] -> [T1, T6, T2, T3, T4, T5]
		teams = append(teams[:1], append([]domain.Team{teams[numTeams-1]}, teams[1:numTeams-1]...)...)
	}

	// Handle Double Round-Robin (second leg)
	if league.CompetitionType == domain.DoubleRoundRobin {
		secondLegMatches := make([]domain.Match, len(allMatches))
		for i, match := range allMatches {
			round := *match.Round + numRounds
			secondLegMatches[i] = domain.Match{
				ID:         uuid.New(),
				LeagueID:   leagueID,
				Round:      &round,
				HomeTeamID: match.AwayTeamID, // Swap home/away
				AwayTeamID: match.HomeTeamID,
				Status:     domain.StatusScheduled,
			}
		}
		allMatches = append(allMatches, secondLegMatches...)
	}

	if err := s.repo.CreateMatches(ctx, allMatches); err != nil {
		return nil, err
	}

	return allMatches, nil
}

// UpdateMatchResult updates match score and status.
func (s *leagueService) UpdateMatchResult(ctx context.Context, matchID uuid.UUID, homeScore, awayScore *int, status domain.MatchStatus) (*domain.Match, error) {
	match, err := s.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrMatchNotFound
		}
		return nil, err
	}

	// Cannot update finished match
	if match.Status == domain.StatusFinished {
		return nil, ErrMatchAlreadyFinished
	}

	// Validate score (must be non-negative if provided)
	if homeScore != nil && *homeScore < 0 || awayScore != nil && *awayScore < 0 {
		return nil, ErrInvalidScore
	}

	// Validate status
	if status != domain.StatusScheduled && status != domain.StatusFinished && status != domain.StatusPostponed {
		return nil, ErrInvalidInput
	}

	// Update match details
	match.HomeScore = homeScore
	match.AwayScore = awayScore
	match.Status = status
	// match.MatchDate can also be updated if postponed/rescheduled,
	// but for now only score and status are updated.

	if err := s.repo.UpdateMatch(ctx, match); err != nil {
		return nil, err
	}

	return match, nil
}

// GetLeagueStandings calculates and returns league standings.
// Uses Premier League rules: Points, Goal Difference, Goals For.
func (s *leagueService) GetLeagueStandings(ctx context.Context, leagueID uuid.UUID) ([]domain.StandingRow, error) {
	_, err := s.repo.GetLeagueByID(ctx, leagueID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrLeagueNotFound
		}
		return nil, err
	}

	// Get all matches for the league
	matches, err := s.repo.GetMatchesByLeagueID(ctx, leagueID)
	if err != nil {
		return nil, err
	}

	// Get all teams for the league
	teams, err := s.repo.GetTeamsByLeagueID(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if len(teams) == 0 {
		return []domain.StandingRow{}, nil // Empty league, no standings
	}

	teamMap := make(map[uuid.UUID]domain.Team)
	for _, team := range teams {
		teamMap[team.ID] = team
	}

	// Initialize Standings
	standingsMap := make(map[uuid.UUID]*domain.StandingRow)
	for _, team := range teams {
		standingsMap[team.ID] = &domain.StandingRow{
			TeamID:   team.ID,
			TeamName: team.Name,
		}
	}

	// Process Completed Matches
	for _, match := range matches {
		if match.Status != domain.StatusFinished || match.HomeScore == nil || match.AwayScore == nil {
			continue // Only process finished matches with scores
		}

		homeTeamStanding := standingsMap[match.HomeTeamID]
		awayTeamStanding := standingsMap[match.AwayTeamID]

		// Check if team is missing in standingsMap (e.g., team deleted after schedule generation)
		if homeTeamStanding == nil {
			// Defensive handling for missing teams
			homeTeamStanding = &domain.StandingRow{TeamID: match.HomeTeamID, TeamName: "Unknown Team"} // Default name
			if tn, ok := teamMap[match.HomeTeamID]; ok {
				homeTeamStanding.TeamName = tn.Name
			}
			standingsMap[match.HomeTeamID] = homeTeamStanding
		}
		if awayTeamStanding == nil {
			awayTeamStanding = &domain.StandingRow{TeamID: match.AwayTeamID, TeamName: "Unknown Team"}
			if tn, ok := teamMap[match.AwayTeamID]; ok {
				awayTeamStanding.TeamName = tn.Name
			}
			standingsMap[match.AwayTeamID] = awayTeamStanding
		}

		homeTeamStanding.Played++
		awayTeamStanding.Played++

		homeScore := *match.HomeScore
		awayScore := *match.AwayScore

		homeTeamStanding.GoalsFor += homeScore
		homeTeamStanding.GoalsAgainst += awayScore
		awayTeamStanding.GoalsFor += awayScore
		awayTeamStanding.GoalsAgainst += homeScore

		homeTeamStanding.GoalDifference = homeTeamStanding.GoalsFor - homeTeamStanding.GoalsAgainst
		awayTeamStanding.GoalDifference = awayTeamStanding.GoalsFor - awayTeamStanding.GoalsAgainst

		if homeScore > awayScore {
			homeTeamStanding.Won++
			awayTeamStanding.Lost++
			homeTeamStanding.Points += 3
		} else if homeScore < awayScore {
			awayTeamStanding.Won++
			homeTeamStanding.Lost++
			awayTeamStanding.Points += 3
		} else {
			homeTeamStanding.Drawn++
			awayTeamStanding.Drawn++
			homeTeamStanding.Points += 1
			awayTeamStanding.Points += 1
		}
	}

	// Convert map to slice and sort
	var standings []domain.StandingRow
	for _, sr := range standingsMap {
		standings = append(standings, *sr)
	}

	sort.Slice(standings, func(i, j int) bool {
		s1 := standings[i]
		s2 := standings[j]

		// Premier League tie-breakers:
		// 1. Points
		if s1.Points != s2.Points {
			return s1.Points > s2.Points
		}
		// 2. Goal Difference
		if s1.GoalDifference != s2.GoalDifference {
			return s1.GoalDifference > s2.GoalDifference
		}
		// 3. Goals For
		if s1.GoalsFor != s2.GoalsFor {
			return s1.GoalsFor > s2.GoalsFor
		}
		// 4. If still tied, teams are considered equal for mid-table positions.
		// For championship/relegation, a play-off match would be required,
		// which is out of scope for this calculation.
		return false // Maintain original order if fully tied
	})

	return standings, nil
}

// GetSchedule retrieves all matches for a league.
func (s *leagueService) GetSchedule(ctx context.Context, leagueID uuid.UUID) ([]domain.Match, error) {
	return s.repo.GetMatchesByLeagueID(ctx, leagueID)
}

// GetScheduleByRound retrieves matches for a specific round.
func (s *leagueService) GetScheduleByRound(ctx context.Context, leagueID uuid.UUID, round int) ([]domain.Match, error) {
	return s.repo.GetMatchesByLeagueIDAndRound(ctx, leagueID, round)
}

// GetScheduleByTeam retrieves matches for a specific team.
func (s *leagueService) GetScheduleByTeam(ctx context.Context, leagueID uuid.UUID, teamID uuid.UUID) ([]domain.Match, error) {
	return s.repo.GetMatchesByLeagueIDAndTeam(ctx, leagueID, teamID)
}

// pointy is a helper to get a pointer from an int.
func pointy(i int) *int {
	return &i
}
