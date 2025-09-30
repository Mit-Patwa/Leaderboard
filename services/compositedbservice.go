package services

type CombinedLeaderboardService struct {
	RedisService    LeaderboardService
	PostgresService LeaderboardService
}

func NewCombinedLeaderboardService(redisSvc, postgresSvc LeaderboardService) *CombinedLeaderboardService {
	return &CombinedLeaderboardService{
		RedisService:    redisSvc,
		PostgresService: postgresSvc,
	}
}
