package api

import (
	"leaderboard/config"
	"leaderboard/models"
	"leaderboard/services"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func AddPlayerHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")
		var p models.Player

		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		// Write to both Redis and Postgres
		err1 := service.RedisService.AddPlayer(leaderboard, p)
		err2 := service.PostgresService.AddPlayer(leaderboard, p)
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"redis_error":    err1,
				"postgres_error": err2,
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Player added to MongoDB, Redis and Postgres"})
	}
}

func UpdatePlayerHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")
		var p models.Player

		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		errRedis := service.RedisService.UpdatePlayer(leaderboard, p)
		errPostgres := service.PostgresService.UpdatePlayer(leaderboard, p)
		if errRedis != nil || errPostgres != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"redis_error":    errRedis,
				"postgres_error": errPostgres,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Player updated in both Redis and Postgres"})
	}
}

func DeletePlayerHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid player ID"})
			return
		}

		errRedis := service.RedisService.DeletePlayer(leaderboard, id)
		errPostgres := service.PostgresService.DeletePlayer(leaderboard, id)

		if errRedis != nil || errPostgres != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"redis_error":    errRedis,
				"postgres_error": errPostgres,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Player deleted from both Redis and Postgres"})
	}
}

func GetTopXHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")
		xStr := c.Param("x")
		x, err := strconv.Atoi(xStr)
		if err != nil || x <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid number"})
			return
		}

		// Try Redis first
		players, err := service.RedisService.GetTopX(leaderboard, x)
		if err != nil || len(players) == 0 {
			// Redis miss - fallback to Postgres
			players, err = service.PostgresService.GetTopX(leaderboard, x)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// Write back to Redis
			for _, p := range players {
				_ = service.RedisService.AddPlayer(leaderboard, p) // ignore errors for now
			}
		}

		c.JSON(http.StatusOK, players)
	}
}

func GetBottomXHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")
		xStr := c.Param("x")
		x, err := strconv.Atoi(xStr)
		if err != nil || x <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid number"})
			return
		}

		players, err := service.RedisService.GetBottomX(leaderboard, x)
		if err != nil || len(players) == 0 {
			players, err = service.PostgresService.GetBottomX(leaderboard, x)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for _, p := range players {
				_ = service.RedisService.AddPlayer(leaderboard, p)
			}
		}

		c.JSON(http.StatusOK, players)
	}
}

func DisplayLeaderboardHandler(service *services.CombinedLeaderboardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		leaderboard := c.Param("leaderboard")

		players, err := service.RedisService.DisplayLeaderboard(leaderboard)
		if err != nil || len(players) == 0 {
			players, err = service.PostgresService.DisplayLeaderboard(leaderboard)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for _, p := range players {
				_ = service.RedisService.AddPlayer(leaderboard, p)
			}
		}

		c.JSON(http.StatusOK, players)
	}
}

// POST /login provides JWT TOKEN
func LoginHandler(authService services.AuthorizationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg, _ := config.LoadConfig("config/config.yaml")
		jwtKey := []byte(cfg.JWT.Secret)

		var creds Credentials
		if err := c.ShouldBindJSON(&creds); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
			return
		}

		// Call your service to check user credentials
		user, err := authService.GetUser(creds.Username, creds.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username"})
			return
		}
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
			return
		}
		expirationTime := time.Now().Add(time.Duration(cfg.JWT.ExpirationSecond) * time.Second)
		claims := &Claims{
			Username: creds.Username,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expirationTime),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString(jwtKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token":     tokenString,
			"expiresIn": expirationTime.Unix(),
		})
	}
}

func SignupHandler(authservice services.AuthorizationService) gin.HandlerFunc {
	return func(c *gin.Context) {

		var creds Credentials
		if err := c.ShouldBindJSON(&creds); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal(err)
		}
		err = authservice.CreateUser(creds.Username, string(hash))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Account created succesfully"})
	}
}
