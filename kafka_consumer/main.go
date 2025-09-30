package kafka_consumer

import (
	"context"
	"encoding/json"
	"leaderboard/config"
	"leaderboard/models"
	"leaderboard/services"
	"log"

	"github.com/segmentio/kafka-go"
)

var ctx = context.Background()

type ScoreUpdate struct {
	Leaderboard string `json:"leaderboard"`
	PlayerID    int    `json:"player_id"`
	Score       int    `json:"score"`
}

// ConsumeKafkaAndUpdateRedis listens to Kafka messages and updates Redis
func ConsumeKafkaAndUpdateRedis(service services.LeaderboardService) {
	cfg, _ := config.LoadConfig("config/config.yaml")
	// Setup Kafka reader
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Kafka.Brokers,
		Topic:   cfg.Kafka.Topic,
		GroupID: cfg.Kafka.GroupID,
	})

	defer reader.Close()

	for {
		m, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Println("Error reading message:", err)
			continue
		}

		var score ScoreUpdate
		err = json.Unmarshal(m.Value, &score)
		if err != nil {
			log.Println("Error unmarshalling:", err)
			continue
		}
		var score_modeled models.Player
		score_modeled.PlayerID = score.PlayerID
		score_modeled.Score = score.Score

		// Update Redis leaderboard (ZAdd)
		err = service.AddPlayer(score.Leaderboard, score_modeled)
		if err != nil {
			log.Println("Failed to update Redis:", err)
			continue
		}
		log.Printf("Updated leaderboard %s: player %d score %d\n", score.Leaderboard, score.PlayerID, score.Score)
	}
}
