package leaderboard

import (
	"context"
	"database/sql"
	"fmt"
	"leaderboard/models"
)

type leaderboardPostgresRepo struct {
	Client *sql.DB
}

func NewPostgresLeaderboardRepo(c *sql.DB) LeaderboardRepo {
	return &leaderboardPostgresRepo{
		Client: c,
	}
}

func (repo *leaderboardPostgresRepo) Delete(ctx context.Context, leaderboard string, playerID int) error {
	query := `DELETE FROM leaderboard_scores WHERE leaderboard = $1 AND player_id = $2`
	_, err := repo.Client.ExecContext(ctx, query, leaderboard, playerID)
	if err != nil {
		return fmt.Errorf("failed to delete player %d from leaderboard %s: %w", playerID, leaderboard, err)
	}
	return nil
}

func (repo *leaderboardPostgresRepo) AddPlayerScore(ctx context.Context, leaderboard string, playerID int, score int) error {
	query := `
		INSERT INTO leaderboard_scores (leaderboard, player_id, score) 
		VALUES ($1, $2, $3)
		ON CONFLICT (leaderboard, player_id) DO NOTHING
	`
	_, err := repo.Client.ExecContext(ctx, query, leaderboard, playerID, score)
	if err != nil {
		return fmt.Errorf("failed to add player %d to leaderboard %s: %w", playerID, leaderboard, err)
	}
	return nil
}

func (repo *leaderboardPostgresRepo) UpdatePlayerScore(ctx context.Context, leaderboard string, playerID int, score int) error {
	query := `
		UPDATE leaderboard_scores 
		SET score = $3 
		WHERE leaderboard = $1 AND player_id = $2
	`
	result, err := repo.Client.ExecContext(ctx, query, leaderboard, playerID, score)
	if err != nil {
		return fmt.Errorf("failed to update score for player %d in leaderboard %s: %w", playerID, leaderboard, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("player %d not found in leaderboard %s", playerID, leaderboard)
	}

	return nil
}

func (repo *leaderboardPostgresRepo) GetTopXPlayers(ctx context.Context, leaderboard string, limit int) ([]models.Player, error) {
	query := `
		SELECT player_id, score FROM leaderboard_scores 
		WHERE leaderboard = $1 
		ORDER BY score DESC 
		LIMIT $2
	`
	rows, err := repo.Client.QueryContext(ctx, query, leaderboard, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top players for leaderboard %s: %w", leaderboard, err)
	}
	defer rows.Close()

	var results []models.Player
	for rows.Next() {
		var ps models.Player
		if err := rows.Scan(&ps.PlayerID, &ps.Score); err != nil {
			return nil, fmt.Errorf("failed to scan player score: %w", err)
		}
		results = append(results, ps)
	}
	return results, nil
}
func (repo *leaderboardPostgresRepo) DisplayLB(ctx context.Context, whichlb string) ([]models.Player, error) {
	query := `SELECT player_id, score FROM leaderboard_scores WHERE leaderboard = $1 ORDER BY score DESC`
	rows, err := repo.Client.QueryContext(ctx, query, whichlb)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []models.Player
	for rows.Next() {
		var p models.Player
		if err := rows.Scan(&p.PlayerID, &p.Score); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, rows.Err()
}

func (repo *leaderboardPostgresRepo) GetBottomXPlayers(ctx context.Context, whichleaderboard string, x int) ([]models.Player, error) {
	query := `SELECT player_id, score FROM leaderboard_scores WHERE leaderboard = $1 ORDER BY score DESC LIMIT $2`
	rows, err := repo.Client.QueryContext(ctx, query, whichleaderboard, x)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []models.Player
	for rows.Next() {
		var p models.Player
		if err := rows.Scan(&p.PlayerID, &p.Score); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, rows.Err()
}

func (repo *leaderboardPostgresRepo) GetRangeXY(ctx context.Context, whichleaderboard string, x, y int) ([]models.Player, error) {
	// Calculate offset and limit for SQL
	offset := x - 1     // Because ranks start at 1, but OFFSET starts at 0
	limit := y - offset // Number of records to fetch

	query := `SELECT player_id, score FROM leaderboard_scores WHERE leaderboard = $1 ORDER BY score DESC OFFSET $2 LIMIT $3`
	rows, err := repo.Client.QueryContext(ctx, query, whichleaderboard, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []models.Player
	for rows.Next() {
		var p models.Player
		if err := rows.Scan(&p.PlayerID, &p.Score); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, rows.Err()
}

func (repo *leaderboardPostgresRepo) GenerateRandomSamples(ctx context.Context, whichleaderboard string, numSamples int) error {

	return nil
}
