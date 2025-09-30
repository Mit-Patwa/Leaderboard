package utils

import (
	"fmt"
	"leaderboard/models"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func StructurePlayers(members []redis.Z) []models.Player {
	var players []models.Player
	prevScore := -1.0
	sameRankCount := 0

	for _, member := range members {
		memberStr := fmt.Sprintf("%v", member.Member)
		playerID, err := strconv.Atoi(memberStr)
		if err != nil {
			continue
		}

		score := int(member.Score)

		if member.Score == prevScore {
			sameRankCount++
		} else {

			sameRankCount = 1
			prevScore = member.Score
		}

		players = append(players, models.Player{
			PlayerID: playerID,
			Score:    score,
		})
	}
	return players
}
