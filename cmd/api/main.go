package main

import (
	"log"
	"net/http"
	"os"

	"league-engine/internal/handler"
	"league-engine/internal/repository"
	"league-engine/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Driver postgres, blank import

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// --- CONFIGURATION & DATABASE CONNECTION ---
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get DSN from environment variable
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}

	log.Println("Connecting to database...")
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established successfully.")
	// ----------------------

	// --- DEPENDENCY INJECTION ---
	repo := repository.NewPostgresRepository(db)
	svc := service.NewService(repo)
	leagueHandler := handler.NewLeagueHandler(svc)
	// --------------------------

	// Initialize Gin router with default logger and recovery middleware
	router := gin.Default()

	// --- ROUTES ---
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "UP",
			"message": "League Engine is running!",
		})
	})

	// League Routes
	leagueRoutes := router.Group("/leagues")
	{
		leagueRoutes.POST("/", leagueHandler.CreateLeague)
		leagueRoutes.POST("/:id/teams", leagueHandler.CreateTeam)
		leagueRoutes.POST("/:id/schedule", leagueHandler.GenerateSchedule)
		leagueRoutes.GET("/:id/schedule", leagueHandler.GetSchedule)
		leagueRoutes.GET("/:id/teams/:teamId/schedule", leagueHandler.GetTeamSchedule)
		leagueRoutes.GET("/:id/standings", leagueHandler.GetLeagueStandings)
	}

	// Match Routes
	matchRoutes := router.Group("/matches")
	{
		matchRoutes.PUT("/:id/result", leagueHandler.UpdateMatchResult)
	}
	// --------------

	// --- SWAGGER ---
	// Serve static files for openapi.yaml
	router.Static("/docs", "./docs")

	// Swagger UI
	// The url pointing to API definition
	url := ginSwagger.URL("http://localhost:8080/docs/openapi.yaml")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, url))
	// ---------------

	log.Println("Starting server on port :8080")

	// Run server on port 8080
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
