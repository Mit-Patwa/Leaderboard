package leaderboard

import (
	"context"
	"leaderboard/models"
)

type LeaderboardRepo interface {
	AddPlayerScore(ctx context.Context, whichleaderboard string, playerID, score int) error
	GenerateRandomSamples(ctx context.Context, whichleaderboard string, numSamples int) error
	DisplayLB(ctx context.Context, whichleaderboard string) ([]models.Player, error)
	UpdatePlayerScore(ctx context.Context, whichleaderboard string, playerID, score int) error
	Delete(ctx context.Context, whichleaderboard string, playerID int) error
	GetTopXPlayers(ctx context.Context, whichleaderboard string, x int) ([]models.Player, error)
	GetBottomXPlayers(ctx context.Context, whichleaderboard string, x int) ([]models.Player, error)
	GetRangeXY(ctx context.Context, whichleaderboard string, x, y int) ([]models.Player, error)
}
