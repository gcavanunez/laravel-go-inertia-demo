package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/handlers/features/dataloading/bigintegers"
	"app/models"
)

func TestDeferredPropsLoadInGroupsAndRescueFailures(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(2, factories.Contact.State(factories.Favorite))

	page := client.Get("/features/data-loading/deferred-props").
		AssertInertia("Features/DataLoading/DeferredProps").
		AssertProp("quickStat", "Loaded instantly").
		AssertDeferred("slowStats", "flakyReport").
		AssertDeferredIn("heavy", "heavyData").
		AssertPropMissing("slowStats")

	page.LoadDeferredGroups("default").
		AssertProp("slowStats.totalContacts", 2).
		AssertProp("slowStats.totalFavorites", 2).
		AssertPropMissing("flakyReport")

	page.LoadDeferredGroups("heavy").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("heavyData", 2)
	})

	client.AssertNothingReported()
}

func TestTheFlakyReportSucceedsWhenAskedTo(t *testing.T) {
	client := signedIn(t)

	client.WithHeader("X-Force-Success", "true").
		Get("/features/data-loading/deferred-props").
		AssertDeferred("flakyReport").
		LoadDeferredGroups("default").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("flakyReport.value", func(value int) bool { return value >= 1000 && value <= 9999 })
		})
}

func TestPartialReloadsOnlyResolveWhatTheyAskFor(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(3, factories.Contact)

	page := client.Get("/features/data-loading/partial-reloads").
		AssertInertia("Features/DataLoading/PartialReloads").
		AssertProp("users.0.name", "Alice").
		AssertProp("stats.total", 3)

	page.ReloadOnly("timestamp").
		AssertPropMissing("users").
		AssertPropMissing("stats").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Has("timestamp") })
}

func TestOptionalPropsWaitForARequest(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(4, factories.Contact)

	page := client.Get("/features/data-loading/optional-props").
		AssertProp("regularData.message", "This prop is always included in the response.").
		AssertPropMissing("optionalData").
		AssertDeferred("deferredData")

	page.ReloadOnly("optionalData").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("optionalData.contacts", 3)
	})

	page.LoadDeferredProps().AssertProp("deferredData.totalContacts", 4)
}

func TestSectionsLoadWhenVisible(t *testing.T) {
	client := signedIn(t)
	favorite := client.Create(factories.Contact.State(factories.Favorite))

	page := client.Get("/features/data-loading/when-visible").
		AssertPropMissing("section1").
		AssertPropMissing("section2").
		AssertPropMissing("section3")

	page.ReloadOnly("section3").AssertProp("section3.0.id", favorite.ID)
	page.ReloadOnly("section2").AssertProp("section2.totalContacts", 1)
}

func TestPollingResolvesTheRandomNumberOnlyWhenAsked(t *testing.T) {
	client := signedIn(t)

	page := client.Get("/features/data-loading/polling").AssertProp("contactCount", 0)

	page.ReloadOnly("currentTime").AssertPropMissing("randomNumber")
	page.ReloadOnly("randomNumber").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("randomNumber", func(number int) bool { return number >= 1 && number <= 1000 })
	})
}

func TestPropMergingGrowsUntilReset(t *testing.T) {
	client := signedIn(t)

	page := client.Get("/features/data-loading/prop-merging").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts", 1).Count("notifications", 1).Count("activities", 1)
		})

	reload := page.ReloadOnly("contacts")
	reload.AssertInertiaMatches(func(props *webtest.JSON) { props.Count("contacts", 2) })
	reload = reload.ReloadOnly("contacts")
	reload.AssertInertiaMatches(func(props *webtest.JSON) { props.Count("contacts", 3) })

	inertia(client).
		WithHeader("X-Inertia-Partial-Component", "Features/DataLoading/PropMerging").
		WithHeader("X-Inertia-Partial-Data", "contacts").
		WithHeader("X-Inertia-Reset", "contacts").
		Get("/features/data-loading/prop-merging").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("contacts", 1) })
}

func TestOncePropsAreRememberedByTheClient(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/data-loading/once-props").
		AssertProp("page", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("staticData").Has("freshData").Has("expiringData").Has("aliasedData").Has("dynamicData")
		})

	inertia(client).WithHeader("X-Inertia-Except-Once-Props", "staticData,shared-once-key,freshData").
		Get("/features/data-loading/once-props/2").
		AssertProp("page", 2).
		AssertPropMissing("staticData").
		AssertPropMissing("aliasedData").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Has("freshData").Has("dynamicData") })

	client.Get("/features/data-loading/once-props/3").AssertNotFound()
}

func TestInfiniteScrollPagesByCursor(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(12, factories.Contact, func(c *models.Contact) { c.IsFavorite = false })
	client.CreateMany(2, factories.Contact.State(factories.Favorite))

	client.Get("/features/data-loading/infinite-scroll").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("contacts.data", 10).Has("contacts.next_cursor")
	})

	client.Get("/features/data-loading/infinite-scroll?favorites=1").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("contacts.data", 2).Equals("contacts.next_cursor", nil)
	})
}

func TestBigIntegersRoundTripExactly(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/data-loading/big-integers").
		AssertProp("preserve", true).
		AssertProp("expectedOrderId", "900719925474099988").
		AssertSee(`{"$bigint":"900719925474099988"}`)

	client.Get("/features/data-loading/big-integers?preserve=0").
		AssertProp("preserve", false).
		AssertDontSee(`$bigint`)

	client.From("/features/data-loading/big-integers").
		Post("/features/data-loading/big-integers", url.Values{"id": {"900719925474099988"}}).
		AssertFlash("receivedOrderId", "900719925474099988")

	if bigintegers.OrderID <= 1<<53 {
		t.Error("the order ID fits in a JavaScript number, so it can't show rounding")
	}
}

func TestLivePropsListenForTheirEvents(t *testing.T) {
	client := signedIn(t)

	page := client.Get("/features/data-loading/live-props").
		AssertInertia("Features/DataLoading/LiveProps").
		AssertProp("votes", map[string]int{"vue": 0, "react": 0, "svelte": 0}).
		AssertProp("yourVote", nil).
		AssertProp("reactions", map[string]int{"thumbsUp": 0, "party": 0, "heart": 0, "rocket": 0}).
		AssertProp("ticks", 0)

	if visitor := page.Prop[string]("visitor"); len(visitor) != len("Visitor ABC123") {
		t.Errorf("the visitor is named %q", visitor)
	}

	page.AssertSee(`"live-props"`).AssertSee(`VoteCast`).AssertSee(`CounterTicked`)
}

func TestLivePropsCountOneVotePerVisitor(t *testing.T) {
	client := signedIn(t)
	broadcasts := broadcasttest.New(client)
	visitor := client.Get("/features/data-loading/live-props").Prop[string]("visitor")

	client.PostJSON("/features/data-loading/live-props/votes", map[string]any{"framework": "vue"}).AssertNoContent()
	client.PostJSON("/features/data-loading/live-props/votes", map[string]any{"framework": "vue"}).AssertNoContent()
	client.PostJSON("/features/data-loading/live-props/votes", map[string]any{"framework": "svelte"}).AssertNoContent()

	client.AssertDatabaseCount("live_votes", 1)
	client.AssertDatabaseHas("live_votes", db.Values{"visitor": visitor, "framework": "svelte"})
	broadcasts.AssertBroadcastedTimes[events.VoteCast](2)
	broadcasts.AssertBroadcasted(func(e events.VoteCast, b broadcasttest.Broadcast) bool {
		return e.Visitor == visitor && e.Framework == "svelte" && b.Channels[0] == broadcast.Public("live-props")
	})

	client.Get("/features/data-loading/live-props").
		AssertProp("votes.svelte", 1).
		AssertProp("yourVote", "svelte")

	other := client.Create(factories.User)
	client.NewBrowser().ActingAs(&other).
		PostJSON("/features/data-loading/live-props/votes", map[string]any{"framework": "react"}).
		AssertNoContent()
	client.AssertDatabaseCount("live_votes", 2)
}

func TestReactionsCarryTheNewCounts(t *testing.T) {
	client := signedIn(t)
	broadcasts := broadcasttest.New(client)

	client.PostJSON("/features/data-loading/live-props/reactions", map[string]any{"reaction": "party"}).AssertNoContent()
	client.PostJSON("/features/data-loading/live-props/reactions", map[string]any{"reaction": "party"}).AssertNoContent()

	broadcasts.AssertBroadcasted(func(e events.ReactionAdded, b broadcasttest.Broadcast) bool {
		return e.Reaction == "party" && e.Reactions["party"] == 2 && b.Payload()["reaction"] == "party"
	})
}

func TestLivePropsRejectUnknownOptions(t *testing.T) {
	client := signedIn(t)

	client.PostJSON("/features/data-loading/live-props/votes", map[string]any{"framework": "angular"}).
		AssertUnprocessable()
	client.PostJSON("/features/data-loading/live-props/reactions", map[string]any{"reaction": "skull"}).
		AssertUnprocessable()
}

func TestBurstsTickAfterTheResponse(t *testing.T) {
	client := signedIn(t)
	broadcasts := broadcasttest.New(client)

	client.PostJSON("/features/data-loading/live-props/ticks", nil).AssertNoContent()

	client.AssertDatabaseCount("live_ticks", 20)
	broadcasts.AssertBroadcastedTimes[events.CounterTicked](20)
}
