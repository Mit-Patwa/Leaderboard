package authorization

import (
	"database/sql"
	"leaderboard/models"
)

type authorizationPostgresRepo struct {
	Client *sql.DB
}

func NewPostgresAuthorizationRepo(c *sql.DB) UserRepo {
	return &authorizationPostgresRepo{
		Client: c,
	}
}

func (repo *authorizationPostgresRepo) CreateUserWithPassword(username, passwordHash string) error {
	query := `INSERT INTO users (username, password_hash) VALUES ($1, $2)`
	_, err := repo.Client.Exec(query, username, passwordHash)
	if err != nil {
		return err
	}
	return nil
}
func (repo *authorizationPostgresRepo) GetUserByUsername(username, passwordHash string) (*models.User, error) {
	query := `SELECT id, username, password_hash FROM users WHERE username = $1`
	row := repo.Client.QueryRow(query, username)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // user not found or password mismatch
		}
		return nil, err
	}

	return &user, nil
}
