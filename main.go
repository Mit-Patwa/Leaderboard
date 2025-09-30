package main

import (
	"database/sql"
	"fmt"
	"leaderboard/api"
	"leaderboard/config"
	"leaderboard/kafka_consumer"
	"leaderboard/repo/authorization"
	"leaderboard/repo/leaderboard"
	"leaderboard/services"
	"log"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, _ := config.LoadConfig("config/config.yaml")
	redisclient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
	})
	connStr := fmt.Sprintf(
		"postgres://%s@%s:%d/%s?sslmode=%s",
		cfg.Postgres.User,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.DBname,
		cfg.Postgres.SSLmode,
	)

	postgresclient, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error opening DB connection: %v", err)
	}

	// Optional but recommended: actually test the DB connection
	if err := postgresclient.Ping(); err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	redisleaderboard := leaderboard.NewRedisLeaderboardRepo(redisclient)
	postgresleaderboard := leaderboard.NewPostgresLeaderboardRepo(postgresclient)
	postgresusers := authorization.NewPostgresAuthorizationRepo(postgresclient)
	redisservice := services.NewLeaderboardService(redisleaderboard)
	postgresservice := services.NewLeaderboardService(postgresleaderboard)
	authservice := services.NewauthorizationService(postgresusers)
	combinedservice := services.NewCombinedLeaderboardService(redisservice, postgresservice)
	go kafka_consumer.ConsumeKafkaAndUpdateRedis(redisservice)
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // frontend origin
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	api.SetupRoutes(router, *combinedservice, authservice)
	router.Run(":" + strconv.Itoa(cfg.Server.Port))

}
