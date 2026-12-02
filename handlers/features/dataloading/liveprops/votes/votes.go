package votes

import (
	"context"

	"go.laravel.com/broadcast"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Vote struct {
	Framework string `json:"framework"`
	ToOthers  bool   `json:"toOthers"`
}

func (f *Vote) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Framework, rule.Required, rule.In(models.Frameworks...)))
}

// Store records the visitor's vote. With toOthers, the broadcast skips the tab that voted, which
// already shows the vote.
func Store(r *web.Request) *web.Response {
	vote, err := r.Validate[Vote]()
	if err != nil {
		return web.Fail(err)
	}

	var ctx context.Context = r
	if vote.ToOthers {
		ctx = broadcast.ToOthers(r)
	}

	if err := actions.CastVote(ctx, actions.Visitor(r), vote.Framework); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
