package services

import (
	"leaderboard/models"
	"leaderboard/repo/authorization"
)

type AuthorizationService interface {
	CreateUser(username, password string) error
	GetUser(username, password string) (*models.User, error) // returns JWT token
}

type authorizationService struct {
	repo authorization.UserRepo
}

func NewauthorizationService(repo authorization.UserRepo) AuthorizationService {
	return &authorizationService{repo: repo}
}

func (a authorizationService) CreateUser(username, hashedpassword string) error {
	return a.repo.CreateUserWithPassword(username, hashedpassword)
}

func (a authorizationService) GetUser(username, password string) (*models.User, error) {
	return a.repo.GetUserByUsername(username, password)
}
