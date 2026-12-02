package models

import "time"

// Reactions are the emoji reactions in the live props demo.
var Reactions = []string{"thumbsUp", "party", "heart", "rocket"}

type LiveReaction struct {
	ID        int64     `json:"id"`
	Visitor   string    `json:"visitor"`
	Reaction  string    `json:"reaction"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
