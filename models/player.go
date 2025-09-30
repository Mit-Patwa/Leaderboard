package models

type Player struct {
	PlayerID int `json:"player_id"`
	Score    int `json:"score"`
	Rank     int `json:"rank"`
}
