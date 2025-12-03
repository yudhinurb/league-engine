package handler

import (
	"errors"
	"league-engine/internal/domain"
	"league-engine/internal/service"
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// LeagueHandler handles HTTP requests related to leagues.
type LeagueHandler struct {
	service service.Service
}

// NewLeagueHandler creates a new instance of LeagueHandler.
func NewLeagueHandler(svc service.Service) *LeagueHandler {
	return &LeagueHandler{service: svc}
}

// createLeagueRequest defines the JSON body for creating a league.
type createLeagueRequest struct {
	Name            string                 `json:"name" binding:"required"`
	CompetitionType domain.CompetitionType `json:"competition_type" binding:"required,oneof=round_robin double_round_robin"`
}

// CreateLeague is the Gin handler for POST /leagues.
func (h *LeagueHandler) CreateLeague(c *gin.Context) {
	var req createLeagueRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call service to create league
	league, err := h.service.CreateLeague(c.Request.Context(), req.Name, req.CompetitionType)
	if err != nil {
		// Distinguish between user input error (400) and internal server error (500)
		if errors.Is(err, service.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// For other errors, assume internal server error
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create league"})
		return
	}

	c.JSON(http.StatusCreated, league)
}

// createTeamRequest defines the JSON body for creating a team.
type createTeamRequest struct {
	Name string `json:"name" binding:"required"`
}

// CreateTeam is the Gin handler for POST /leagues/:id/teams.
func (h *LeagueHandler) CreateTeam(c *gin.Context) {
	// Get league_id from URL param
	leagueID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid league ID format"})
		return
	}

	var req createTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call service to create team
	team, err := h.service.CreateTeam(c.Request.Context(), leagueID, req.Name)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Other errors (e.g., league not found, duplicate name)
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, team)
}

// GenerateSchedule is the Gin handler for POST /leagues/:id/schedule.
func (h *LeagueHandler) GenerateSchedule(c *gin.Context) {
	leagueID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid league ID format"})
		return
	}

	matches, err := h.service.GenerateSchedule(c.Request.Context(), leagueID)
	if err != nil {
		if errors.Is(err, service.ErrLeagueNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrScheduleExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrNotEnoughTeams) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()}) // 422 Unprocessable Entity
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate schedule"})
		return
	}

	c.JSON(http.StatusCreated, matches)
}

// GetSchedule is the Gin handler for GET /leagues/:id/schedule.
// Supports query param ?round=X for filtering by gameweek.
func (h *LeagueHandler) GetSchedule(c *gin.Context) {
	leagueID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid league ID format"})
		return
	}

	roundQuery := c.Query("round")
	var matches []domain.Match
	var errSvc error

	if roundQuery != "" {
		round, err := strconv.Atoi(roundQuery)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid round format"})
			return
		}
		matches, errSvc = h.service.GetScheduleByRound(c.Request.Context(), leagueID, round)
	} else {
		matches, errSvc = h.service.GetSchedule(c.Request.Context(), leagueID)
	}

	if errSvc != nil {
		if errors.Is(errSvc, service.ErrLeagueNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": errSvc.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get schedule"})
		return
	}

	c.JSON(http.StatusOK, matches)
}

// GetTeamSchedule is the Gin handler for GET /leagues/:id/teams/:teamId/schedule.
func (h *LeagueHandler) GetTeamSchedule(c *gin.Context) {
	leagueID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid league ID format"})
		return
	}

	teamID, err := uuid.Parse(c.Param("teamId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid team ID format"})
		return
	}

	matches, err := h.service.GetScheduleByTeam(c.Request.Context(), leagueID, teamID)
	if err != nil {
		if errors.Is(err, service.ErrLeagueNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get team schedule"})
		return
	}

	c.JSON(http.StatusOK, matches)
}

// updateMatchResultRequest defines the JSON body for updating match results.
type updateMatchResultRequest struct {
	HomeScore *int               `json:"home_score"`
	AwayScore *int               `json:"away_score"`
	Status    domain.MatchStatus `json:"status" binding:"oneof=scheduled finished postponed"` // Validate status
}

// UpdateMatchResult is the Gin handler for PUT /matches/:id/result.
func (h *LeagueHandler) UpdateMatchResult(c *gin.Context) {
	matchID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID format"})
		return
	}

	var req updateMatchResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedMatch, err := h.service.UpdateMatchResult(c.Request.Context(), matchID, req.HomeScore, req.AwayScore, req.Status)
	if err != nil {
		if errors.Is(err, service.ErrMatchNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrMatchAlreadyFinished) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrInvalidScore) || errors.Is(err, service.ErrInvalidInput) { // ErrInvalidInput for status
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update match result"})
		return
	}

	c.JSON(http.StatusOK, updatedMatch)
}

// GetLeagueStandings is the Gin handler for GET /leagues/:id/standings.
func (h *LeagueHandler) GetLeagueStandings(c *gin.Context) {
	leagueID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid league ID format"})
		return
	}

	standings, err := h.service.GetLeagueStandings(c.Request.Context(), leagueID)
	if err != nil {
		if errors.Is(err, service.ErrLeagueNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get league standings"})
		return
	}

	if len(standings) == 0 {
		c.JSON(http.StatusOK, []domain.StandingRow{}) // Return empty array if no standings (e.g., no teams or no matches)
		return
	}

	c.JSON(http.StatusOK, standings)
}
