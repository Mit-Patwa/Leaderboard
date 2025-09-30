package authorization

import "leaderboard/models"

type UserRepo interface {
	CreateUserWithPassword(username, passwordHash string) error
	GetUserByUsername(username, password string) (*models.User, error)
}
