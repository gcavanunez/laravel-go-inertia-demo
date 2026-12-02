package events

import (
	"time"

	"go.laravel.com/broadcast"
)

// The live props demo broadcasts to every visitor on one public channel, so a vote in one
// browser refreshes the poll in every other.
var liveProps = broadcast.Public("live-props")

type VoteCast struct {
	Visitor   string `json:"visitor"`
	Framework string `json:"framework"`
}

func (VoteCast) BroadcastOn() []broadcast.Channel { return []broadcast.Channel{liveProps} }
func (VoteCast) BroadcastNow() bool               { return true }

type ReactionAdded struct {
	Visitor   string         `json:"visitor"`
	Reaction  string         `json:"reaction"`
	Reactions map[string]int `json:"-"`
}

func (ReactionAdded) BroadcastOn() []broadcast.Channel { return []broadcast.Channel{liveProps} }
func (ReactionAdded) BroadcastNow() bool               { return true }

// BroadcastProps carries the new counts, which are the same for every visitor, so pages write
// them straight into the prop without a request.
func (e ReactionAdded) BroadcastProps() any {
	return map[string]any{"reactions": e.Reactions}
}

type CounterTicked struct{}

func (CounterTicked) BroadcastOn() []broadcast.Channel { return []broadcast.Channel{liveProps} }
func (CounterTicked) BroadcastNow() bool               { return true }

// DemoDataReset tells every open page that demo:reset replaced the demo data.
type DemoDataReset struct {
	ResetAt *time.Time `json:"-"`
}

func (DemoDataReset) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("demo")}
}

func (DemoDataReset) BroadcastNow() bool { return true }

func (e DemoDataReset) BroadcastProps() any {
	return map[string]any{"demoResetAt": e.ResetAt}
}
