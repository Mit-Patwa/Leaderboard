package utils

import (
	"leaderboard/models"
)

func SkipRank(players []models.Player, start int) []models.Player {
	if len(players) == 0 {
		return players
	}

	var ranked []models.Player
	prevScore := players[0].Score
	rank := start
	skip := 0
	for i, p := range players {
		if i > 0 && p.Score == prevScore {
			// Same score as previous player → same rank
			skip++
		} else {
			// Different score → new rank with skip
			rank = start + i
			prevScore = p.Score
		}

		p.Rank = rank
		ranked = append(ranked, p)
	}
	return ranked
}
