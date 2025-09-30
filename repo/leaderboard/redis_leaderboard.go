package leaderboard

import (
	"context"
	"fmt"
	"math/rand"

	"leaderboard/models"
	"leaderboard/utils"

	"github.com/redis/go-redis/v9"
)

type leaderboardRedisRepo struct {
	Client *redis.Client
}

func NewRedisLeaderboardRepo(c *redis.Client) LeaderboardRepo {
	return &leaderboardRedisRepo{
		Client: c,
	}
}

func (repo *leaderboardRedisRepo) AddPlayerScore(ctx context.Context, whichleaderboard string, playerID, score int) error {
	_, err := repo.Client.ZAdd(ctx, whichleaderboard, redis.Z{
		Score:  float64(score),
		Member: playerID,
	}).Result()
	return err
}
func (repo *leaderboardRedisRepo) GenerateRandomSamples(ctx context.Context, whichleaderboard string, numSamples int) error {
	for i := 0; i < numSamples; i++ {
		playerID := i + 1
		score := rand.Intn(100)
		err := repo.AddPlayerScore(ctx, whichleaderboard, playerID, score)
		if err != nil {
			return err
		}
	}
	return nil
}
func (repo *leaderboardRedisRepo) DisplayLB(ctx context.Context, leaderboard string) ([]models.Player, error) {
	script := `
		return redis.call('ZREVRANGE', KEYS[1], 0, -1, 'WITHSCORES')
	`

	res, err := repo.Client.Eval(ctx, script, []string{leaderboard}).Result()
	if err != nil {
		return nil, err
	}

	raw, ok := res.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected result type")
	}

	players, err := utils.ConvertLuaResultToPlayers(raw)
	if err != nil {
		return nil, err
	}

	ranked := utils.SkipRank(players, 1)
	return ranked, nil
}

func (repo *leaderboardRedisRepo) UpdatePlayerScore(ctx context.Context, whichleaderboard string, playerID, score int) error {
	_, err := repo.Client.ZAddArgs(ctx, whichleaderboard, redis.ZAddArgs{
		XX: true,
		Members: []redis.Z{
			{
				Score:  float64(score),
				Member: playerID,
			},
		},
	}).Result()

	return err
}

func (repo *leaderboardRedisRepo) Delete(ctx context.Context, whichleaderboard string, playerID int) error {
	_, err := repo.Client.ZRem(ctx, whichleaderboard, playerID).Result()
	return err
}

func (repo *leaderboardRedisRepo) GetTopXPlayers(ctx context.Context, leaderboard string, x int) ([]models.Player, error) {
	script := `
    if redis.call('EXISTS', KEYS[1]) == 0 then
        return redis.error_reply("Leaderboard does not exist")
    end
    return redis.call('ZREVRANGE', KEYS[1], 0, tonumber(ARGV[1]) - 1, 'WITHSCORES')
`
	res, err := repo.Client.Eval(ctx, script, []string{leaderboard}, x).Result()
	if err != nil {
		return nil, err
	}
	// Convert response to []models.Player
	raw, ok := res.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected result type")
	}
	players, err := utils.ConvertLuaResultToPlayers(raw)
	if err != nil {
		return nil, err
	}

	ranked := utils.SkipRank(players, 1)
	return ranked, nil
}

func (repo *leaderboardRedisRepo) GetBottomXPlayers(ctx context.Context, leaderboard string, x int) ([]models.Player, error) {
	count, err := repo.Client.ZCard(ctx, leaderboard).Result()
	if err != nil {
		return nil, err
	}

	start := count - int64(x)
	if start < 0 {
		start = 0
	}

	script := `
		return redis.call('ZREVRANGE', KEYS[1], tonumber(ARGV[1]), -1, 'WITHSCORES')
	`

	res, err := repo.Client.Eval(ctx, script, []string{leaderboard}, start).Result()
	if err != nil {
		return nil, err
	}

	raw, ok := res.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected result type")
	}

	players, err := utils.ConvertLuaResultToPlayers(raw)
	if err != nil {
		return nil, err
	}

	ranked := utils.SkipRank(players, int(start)+1)
	return ranked, nil
}

func (repo *leaderboardRedisRepo) GetRangeXY(ctx context.Context, leaderboard string, x, y int) ([]models.Player, error) {
	script := `
		return redis.call('ZREVRANGE', KEYS[1], tonumber(ARGV[1]), tonumber(ARGV[2]), 'WITHSCORES')
	`

	res, err := repo.Client.Eval(ctx, script, []string{leaderboard}, x-1, y-1).Result()
	if err != nil {
		return nil, err
	}

	raw, ok := res.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected result type")
	}

	players, err := utils.ConvertLuaResultToPlayers(raw)
	if err != nil {
		return nil, err
	}

	ranked := utils.SkipRank(players, x)
	return ranked, nil
}
