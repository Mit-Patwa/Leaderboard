package services

import (
	"context"
	"leaderboard/models"
	"leaderboard/repo/leaderboard"
)

type LeaderboardService interface {
	AddPlayer(leaderboardName string, player models.Player) error
	UpdatePlayer(leaderboardName string, player models.Player) error
	DeletePlayer(leaderboardName string, playerID int) error
	GetTopX(leaderboardName string, x int) ([]models.Player, error)
	GetBottomX(leaderboardName string, x int) ([]models.Player, error)
	DisplayLeaderboard(leaderboardName string) ([]models.Player, error)
}

type leaderboardService struct {
	repo leaderboard.LeaderboardRepo
}

func NewLeaderboardService(repo leaderboard.LeaderboardRepo) LeaderboardService {
	return &leaderboardService{repo: repo}
}

func (s *leaderboardService) AddPlayer(leaderboardName string, player models.Player) error {
	return s.repo.AddPlayerScore(context.Background(), leaderboardName, player.PlayerID, player.Score)
}

func (s *leaderboardService) UpdatePlayer(leaderboardName string, player models.Player) error {
	return s.repo.UpdatePlayerScore(context.Background(), leaderboardName, player.PlayerID, player.Score)
}

func (s *leaderboardService) DeletePlayer(leaderboardName string, playerID int) error {
	return s.repo.Delete(context.Background(), leaderboardName, playerID)
}

func (s *leaderboardService) GetTopX(leaderboardName string, x int) ([]models.Player, error) {
	return s.repo.GetTopXPlayers(context.Background(), leaderboardName, x)
}

func (s *leaderboardService) GetBottomX(leaderboardName string, x int) ([]models.Player, error) {
	return s.repo.GetBottomXPlayers(context.Background(), leaderboardName, x)
}

func (s *leaderboardService) DisplayLeaderboard(leaderboardName string) ([]models.Player, error) {
	return s.repo.DisplayLB(context.Background(), leaderboardName)
}
