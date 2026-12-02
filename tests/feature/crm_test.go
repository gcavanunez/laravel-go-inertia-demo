package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestTheDashboardDefersItsCounts(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(3, factories.Contact)

	page := client.Get("/dashboard").
		AssertInertia("Crm/Dashboard").
		AssertDeferred("totalContacts", "totalOrganizations", "recentNotesCount").
		AssertPropMissing("totalContacts")

	page.LoadDeferredProps().
		AssertProp("totalContacts", 3).
		AssertProp("totalOrganizations", 3)
}

func TestTheDashboardListsRecentNotesWithTheirContactAndAuthor(t *testing.T) {
	client := signedIn(t)
	note := client.Create(factories.Note)

	client.Get("/dashboard").
		AssertProp("recentActivity.0.id", note.ID).
		AssertProp("recentActivity.0.contact.id", note.ContactID).
		AssertProp("recentActivity.0.user.id", note.UserID).
		AssertPropMissing("recentActivity.0.user.password")
}

func TestContactsCanBeFiltered(t *testing.T) {
	client := signedIn(t)
	client.Create(factories.Contact, func(c *models.Contact) { c.FirstName = "Ada"; c.IsFavorite = false })
	client.Create(factories.Contact, func(c *models.Contact) { c.FirstName = "Grace"; c.IsFavorite = true })

	client.Get("/contacts?search=ada").
		AssertInertia("Contacts/Index").
		AssertProp("filters.search", "ada").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts.data", 1).Equals("contacts.data.0.first_name", "Ada")
		})

	client.Get("/contacts?favorite=1").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("contacts.data", 1).Equals("contacts.data.0.first_name", "Grace")
	})
}

func TestContactsArePagedByCursor(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(20, factories.Contact)

	page := client.Get("/contacts").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("contacts.data", 15).Has("contacts.next_cursor")
	})

	next := page.Prop[string]("contacts.next_page_url")
	inertia(client).WithHeader("X-Inertia-Partial-Component", "Contacts/Index").
		WithHeader("X-Inertia-Partial-Data", "contacts").
		Get(next).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts.data", 5)
		})
}

func TestContactsCanBeCreated(t *testing.T) {
	client := signedIn(t)
	organization := client.Create(factories.Organization)

	client.Post("/contacts", url.Values{
		"first_name":      {"Ada"},
		"last_name":       {"Lovelace"},
		"email":           {"ada@example.com"},
		"phone":           {""},
		"organization_id": {fmt.Sprint(organization.ID)},
	}).
		AssertInertia("Contacts/Show").
		AssertProp("contact.first_name", "Ada").
		AssertProp("contact.organization.name", organization.Name).
		AssertFlash("message", "Contact created.")

	client.AssertDatabaseHas("contacts", db.Values{"email": "ada@example.com", "phone": nil})
}

func TestContactsAreValidated(t *testing.T) {
	client := signedIn(t)

	client.From("/contacts/create").Post("/contacts", url.Values{
		"first_name":      {""},
		"email":           {"not-an-email"},
		"organization_id": {"999"},
	}).AssertRedirectBackWithErrors("first_name", "last_name", "email", "organization_id")
}

func TestContactsDeferTheirNotes(t *testing.T) {
	client := signedIn(t)
	note := client.Create(factories.Note)

	client.Get(fmt.Sprintf("/contacts/%d", note.ContactID)).
		AssertInertia("Contacts/Show").
		AssertDeferred("notes").
		LoadDeferredProps().
		AssertProp("notes.0.body", note.Body).
		AssertProp("notes.0.user.id", note.UserID)
}

func TestContactsCanBeUpdatedAndDeleted(t *testing.T) {
	client := signedIn(t)
	contact := client.Create(factories.Contact)
	path := fmt.Sprintf("/contacts/%d", contact.ID)

	client.Get(path+"/edit").AssertInertia("Contacts/Edit").AssertProp("contact.id", contact.ID)

	client.Put(path, url.Values{"first_name": {"Grace"}, "last_name": {"Hopper"}}).
		AssertRedirect(path).
		AssertFlash("message", "Contact updated.")
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "first_name": "Grace", "organization_id": nil})

	client.Delete(path).AssertRedirect("/contacts").AssertFlash("message", "Contact deleted.")
	client.AssertModelMissing(&contact)
}

func TestContactsCanBeFavorited(t *testing.T) {
	client := signedIn(t)
	contact := client.Create(factories.Contact, func(c *models.Contact) { c.IsFavorite = false })
	path := fmt.Sprintf("/contacts/%d", contact.ID)

	client.From(path).Post(path+"/favorite", nil).AssertFlash("message", "Added to favorites.")
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "is_favorite": true})

	client.From(path).Post(path+"/favorite", nil).AssertFlash("message", "Removed from favorites.")
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "is_favorite": false})
}

func TestNotesAreWrittenByTheSignedInUser(t *testing.T) {
	client := signedIn(t)
	contact := client.Create(factories.Contact)
	path := fmt.Sprintf("/contacts/%d", contact.ID)

	user := client.Get("/dashboard").Prop[models.User]("auth.user")

	client.From(path).Post(path+"/notes", url.Values{"body": {"Called about the renewal."}}).
		AssertFlash("message", "Note added.")
	client.AssertDatabaseHas("notes", db.Values{"contact_id": contact.ID, "user_id": user.ID, "body": "Called about the renewal."})

	client.From(path).Post(path+"/notes", url.Values{"body": {""}}).AssertRedirectBackWithErrors("body")
}

func TestOrganizationsArePaginatedWithTheirContactCounts(t *testing.T) {
	client := signedIn(t)
	acme := client.Create(factories.Organization, func(o *models.Organization) { o.Name = "Acme" })
	client.CreateMany(2, factories.Contact.For("organization", acme))
	client.CreateMany(21, factories.Organization)

	client.Get("/organizations?search=acme").
		AssertInertia("Organizations/Index").
		AssertProp("filters.search", "acme").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("organizations.data", 1).
				Equals("organizations.data.0.name", "Acme").
				Equals("organizations.data.0.contacts_count", 2)
		})

	client.Get("/organizations").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("organizations.data", 20).Equals("organizations.last_page", 2)
	})
}

func TestOrganizationsListTheirContacts(t *testing.T) {
	client := signedIn(t)
	organization := client.Create(factories.Organization)
	client.CreateMany(2, factories.Contact.For("organization", organization))
	client.Create(factories.Contact)

	client.Get(fmt.Sprintf("/organizations/%d", organization.ID)).
		AssertInertia("Organizations/Show").
		AssertProp("organization.contacts_count", 2).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts.data", 2)
		})
}

func TestOrganizationsCanBeRenamed(t *testing.T) {
	client := signedIn(t)
	organization := client.Create(factories.Organization)
	path := fmt.Sprintf("/organizations/%d", organization.ID)

	client.From(path).Put(path, url.Values{"name": {"Initech"}}).AssertFlash("message", "Organization updated.")
	client.AssertDatabaseHas("organizations", db.Values{"id": organization.ID, "name": "Initech"})

	client.From(path).Put(path, url.Values{"name": {""}}).AssertRedirectBackWithErrors("name")
}

func TestMissingRecordsAreNotFound(t *testing.T) {
	client := signedIn(t)

	client.Get("/contacts/999").AssertNotFound().AssertInertia("ErrorPage").AssertProp("error.status", 404)
}
