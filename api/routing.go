package api

import (
	"leaderboard/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, service services.CombinedLeaderboardService, authservice services.AuthorizationService) {
	router.POST("/login", LoginHandler(authservice))
	router.POST("/signup", SignupHandler(authservice))
	// router.POST("/signup",SignupHandler)
	leaderboard := router.Group("/leaderboard")
	leaderboard.Use(AuthMiddleware())
	{
		leaderboard.POST("/:leaderboard", AddPlayerHandler(&service))
		leaderboard.PUT("/:leaderboard", UpdatePlayerHandler(&service))
		leaderboard.DELETE("/:leaderboard/:id", DeletePlayerHandler(&service))
		leaderboard.GET("/:leaderboard/top/:x", GetTopXHandler(&service))
		leaderboard.GET("/:leaderboard/bottom/:x", GetBottomXHandler(&service))
		leaderboard.GET("/:leaderboard", DisplayLeaderboardHandler(&service))
	}
}
