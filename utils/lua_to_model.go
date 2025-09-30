package utils

import (
	"fmt"
	"leaderboard/models"
	"strconv"
)

func ConvertLuaResultToPlayers(raw []interface{}) ([]models.Player, error) {
	var players []models.Player

	for i := 0; i < len(raw); i += 2 {
		idStr := fmt.Sprintf("%s", raw[i])
		scoreStr := fmt.Sprintf("%s", raw[i+1])

		id, err1 := strconv.Atoi(idStr)
		score, err2 := strconv.Atoi(scoreStr)
		if err1 != nil || err2 != nil {
			continue // skip invalid entries
		}

		players = append(players, models.Player{
			PlayerID: id,
			Score:    score,
		})
	}
	return players, nil
}
