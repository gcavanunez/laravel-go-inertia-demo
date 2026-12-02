package feature_test

import (
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/events"
	"app/models"
	"app/tests"
)

func TestTheDemoUserIsTheOnlySeededUser(t *testing.T) {
	client := tests.New(t)

	client.Seed()

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"email": seeders.Email})
	client.AssertDatabaseCount("organizations", 15)
	client.AssertDatabaseCount("contacts", 100)
}

func TestResettingReplacesTheDemoDataButKeepsTheDemoUser(t *testing.T) {
	client := tests.New(t)
	client.Seed()
	broadcasts := broadcasttest.New(client)
	stale := client.Create(factories.Contact, func(c *models.Contact) { c.FirstName = "Stale" })
	client.Create(factories.User)
	if err := model.Create(client.Context(), &models.LiveVote{Visitor: "Visitor ABC123", Framework: "vue"}); err != nil {
		t.Fatal(err)
	}

	client.Command("demo:reset").AssertSuccessful()

	client.AssertModelMissing(&stale)
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"email": seeders.Email})
	client.AssertDatabaseCount("contacts", 100)
	client.AssertDatabaseEmpty("live_votes")
	broadcasts.AssertBroadcasted(func(e events.DemoDataReset, b broadcasttest.Broadcast) bool {
		return e.ResetAt != nil && b.Payload() != nil
	})
}

func TestPagesShareTheResetTimeAsALiveProp(t *testing.T) {
	client := signedIn(t)
	organization := client.Create(factories.Organization)

	client.Get("/dashboard").
		AssertProp("demoResetAt", organization.CreatedAt).
		AssertSee(`"demo"`).
		AssertSee(`DemoDataReset`)

	client.NewBrowser().Get("/login").AssertProp("demoResetAt", nil)
}
