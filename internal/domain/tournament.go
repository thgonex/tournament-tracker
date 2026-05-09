package domain

import "time"

type Tournament struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Game      string    `json:"game"`
	PrizePool int       `json:"prize_pool"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type TournamentUpdate struct {
	Name *string `json:"name"`
	Game *string `json:"game"`
	PrizePool *int `json:"prize_pool"`
}