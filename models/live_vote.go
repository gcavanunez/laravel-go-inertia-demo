package models

import "time"

// Frameworks are the choices in the live props demo's poll.
var Frameworks = []string{"vue", "react", "svelte"}

type LiveVote struct {
	ID        int64     `json:"id"`
	Visitor   string    `json:"visitor"`
	Framework string    `json:"framework"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
