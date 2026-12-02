package liveprops

import (
	"context"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

// Show renders props that refresh when their events are broadcast. Every visitor listens on one
// public channel, so a vote in one browser refreshes the poll in all of them.
func Show(r *web.Request) *web.Response {
	visitor := actions.Visitor(r)

	return inertia.Render("Features/DataLoading/LiveProps", inertia.Props{
		"visitor": visitor,
		"votes":   inertia.Lazy(actions.VoteTally).Live(events.VoteCast{}),
		// Resolved for each visitor, which is why it refreshes rather than travelling with the event...
		"yourVote": inertia.Lazy(func(ctx context.Context) (*string, error) {
			return voteOf(ctx, visitor)
		}).Live(events.VoteCast{}),
		"reactions": inertia.Lazy(actions.ReactionCounts).Live(events.ReactionAdded{}),
		"ticks":     inertia.Lazy(model.Query[models.LiveTick]().Count).Live(events.CounterTicked{}),
		"slowTicks": inertia.Lazy(model.Query[models.LiveTick]().Count).
			Live(events.CounterTicked{}).
			Throttle(3 * time.Second),
	})
}

func voteOf(ctx context.Context, visitor string) (*string, error) {
	votes, err := model.Query[models.LiveVote]().WhereEq("visitor", visitor).Pluck[string](ctx, "framework")
	if err != nil || len(votes) == 0 {
		return nil, err
	}

	return &votes[0], nil
}
