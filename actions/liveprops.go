package actions

import (
	"context"
	"math/rand/v2"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

// Visitor names the browser session in the live props demo. Everyone shares the demo login, so
// each browser session is a visitor of its own.
func Visitor(r *web.Request) string {
	if visitor, ok := r.Session().Value[string]("live-props.visitor"); ok {
		return visitor
	}

	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var name strings.Builder
	for range 6 {
		name.WriteByte(letters[rand.IntN(len(letters))])
	}

	visitor := "Visitor " + name.String()
	r.Session().Put("live-props.visitor", visitor)

	return visitor
}

// CastVote records the visitor's vote, moving any earlier vote, and broadcasts it when it
// changed anything.
func CastVote(ctx context.Context, visitor, framework string) error {
	vote, created, err := model.FirstOrCreate[models.LiveVote](ctx,
		db.Values{"visitor": visitor},
		db.Values{"framework": framework},
	)
	if err != nil {
		return err
	}

	if !created {
		if vote.Framework == framework {
			return nil
		}

		if err := model.Update(ctx, &vote, db.Values{"framework": framework}); err != nil {
			return err
		}
	}

	return event.Dispatch(ctx, events.VoteCast{Visitor: visitor, Framework: framework})
}

// VoteTally counts the votes for each framework.
func VoteTally(ctx context.Context) (map[string]int, error) {
	votes, err := model.Query[models.LiveVote]().Pluck[string](ctx, "framework")
	if err != nil {
		return nil, err
	}

	tally := map[string]int{}
	for _, framework := range models.Frameworks {
		tally[framework] = 0
	}
	for _, framework := range votes {
		tally[framework]++
	}

	return tally, nil
}

// ReactionCounts counts the reactions of each kind.
func ReactionCounts(ctx context.Context) (map[string]int, error) {
	counts := map[string]int{}
	for _, reaction := range models.Reactions {
		count, err := model.Query[models.LiveReaction]().WhereEq("reaction", reaction).Count(ctx)
		if err != nil {
			return nil, err
		}

		counts[reaction] = count
	}

	return counts, nil
}
