package reactions

import (
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type Reaction struct {
	Reaction string `json:"reaction"`
}

func (f *Reaction) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reaction, rule.Required, rule.In(models.Reactions...)))
}

// Store records the reaction and broadcasts the new counts with it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Reaction]()
	if err != nil {
		return web.Fail(err)
	}

	reaction := models.LiveReaction{Visitor: actions.Visitor(r), Reaction: form.Reaction}
	if err := model.Create(r, &reaction); err != nil {
		return web.Fail(err)
	}

	counts, err := actions.ReactionCounts(r)
	if err != nil {
		return web.Fail(err)
	}

	err = event.Dispatch(r, events.ReactionAdded{Visitor: reaction.Visitor, Reaction: reaction.Reaction, Reactions: counts})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
