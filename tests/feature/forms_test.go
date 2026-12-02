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

var profile = url.Values{
	"name":  {"Taylor"},
	"email": {"taylor@example.com"},
	"role":  {"developer"},
}

func TestUseFormFlashesTheSubmittedName(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/forms/use-form").AssertInertia("Features/Forms/UseForm")

	client.From("/features/forms/use-form").Post("/features/forms/use-form", profile).
		AssertInertia("Features/Forms/UseForm").
		AssertFlash("message", "Form submitted successfully! Name: Taylor")

	client.From("/features/forms/use-form").Post("/features/forms/use-form", url.Values{"role": {"wizard"}}).
		AssertRedirectBackWithErrors("name", "email", "role")
}

func TestPrecognitiveFormsStillSubmitNormally(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/form-component").Post("/features/forms/form-component", profile).
		AssertFlash("message", "Form submitted successfully! Name: Taylor")
}

func TestPrecognitionValidatesOnlyTheRequestedFields(t *testing.T) {
	client := signedIn(t)
	precognition := client.WithHeader("Precognition", "true")

	precognition.WithHeader("Precognition-Validate-Only", "username").
		PostJSON("/features/forms/precognition", map[string]any{"username": "ab", "email": "nope"}).
		AssertUnprocessable().
		AssertHeader("Precognition", "true").
		AssertJSONPath("errors.username.0", "The username field must be at least 3 characters.").
		AssertJSONMissingPath("errors.email")

	precognition.WithHeader("Precognition-Validate-Only", "username").
		PostJSON("/features/forms/precognition", map[string]any{"username": "taylor", "email": "nope"}).
		AssertNoContent().
		AssertHeader("Precognition-Success", "true")

	precognition.PostJSON("/features/forms/precognition", map[string]any{"username": "taylor"}).
		AssertUnprocessable().
		AssertJSONPath("errors.password_confirmation.0", "The password confirmation field is required.")

	client.AssertNothingReported()
}

func TestPrecognitionNeverRunsTheHandler(t *testing.T) {
	client := signedIn(t)

	client.WithHeader("Precognition", "true").
		PostJSON("/features/forms/precognition", map[string]any{
			"username":              "taylor",
			"email":                 "taylor@example.com",
			"password":              "secret-password",
			"password_confirmation": "secret-password",
		}).
		AssertNoContent()

	client.Get("/features/forms/precognition").AssertFlashMissing("message")
}

func TestAccountsAreCreatedOnceValid(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/precognition").Post("/features/forms/precognition", url.Values{
		"username":              {"taylor_otwell"},
		"email":                 {"taylor@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).AssertFlash("message", "Account created for taylor_otwell!")

	client.From("/features/forms/precognition").Post("/features/forms/precognition", url.Values{
		"username":              {"taylor otwell"},
		"email":                 {"taylor@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"another-password"},
	}).AssertRedirectBackWithErrors("username", "password_confirmation")
}

func TestValidationUsesCustomMessages(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/validation").Post("/features/forms/validation", url.Values{"age": {"12"}, "website": {"nope"}}).
		AssertInvalidMessage("name", "Please enter your full name.").
		AssertInvalidMessage("email", "We need your email address.").
		AssertInvalidMessage("age", "You must be at least 18 years old.").
		AssertInvalidMessage("website", "Please enter a valid URL")

	client.From("/features/forms/validation").Post("/features/forms/validation", url.Values{
		"name":  {"Taylor"},
		"email": {"taylor@example.com"},
		"age":   {"38"},
	}).AssertFlash("message", "Primary form submitted successfully!")
}

func TestTheSecondaryFormUsesItsOwnErrorBag(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/validation").Post("/features/forms/validation/secondary", url.Values{"body": {"short"}}).
		AssertInvalidIn("secondaryForm", "title", "body").
		AssertInertia("Features/Forms/Validation").
		AssertProp("errors.secondaryForm.title", "The title field is required.")
}

func TestDottedKeysArriveAsNestedObjects(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/dotted-keys").PostJSON("/features/forms/dotted-keys", map[string]any{
		"user":    map[string]any{"name": "Taylor", "email": "taylor@example.com"},
		"address": map[string]any{"street": "1 Main St", "city": "Little Rock"},
		"tags":    []string{"go", "inertia"},
	}).AssertOK()

	client.Get("/features/forms/dotted-keys").AssertOK()

	client.From("/features/forms/dotted-keys").Post("/features/forms/dotted-keys", url.Values{
		"user[name]":      {"Taylor"},
		"user[email]":     {"taylor@example.com"},
		"address[city]":   {"Little Rock"},
		"address[street]": {"1 Main St"},
		"tags[]":          {"go", "inertia"},
	}).
		AssertFlash("message", "Form submitted successfully!").
		AssertFlash("parsedData.user.name", "Taylor").
		AssertFlash("parsedData.address.city", "Little Rock").
		AssertFlash("parsedData.tags.1", "inertia")

	client.From("/features/forms/dotted-keys").Post("/features/forms/dotted-keys", url.Values{"user[email]": {"nope"}}).
		AssertInvalidMessage("user.name", "The name field is required.").
		AssertInvalidMessage("address.street", "The street field is required.")
}

func TestFileUploadsAreCounted(t *testing.T) {
	client := signedIn(t)

	client.From("/features/forms/file-uploads").Upload("/features/forms/file-uploads", nil,
		webtest.FakeImage("photo", "photo.png", 64, 64),
		webtest.FakeFile("files[]", "notes.txt", 10),
		webtest.FakeFile("files[]", "report.pdf", 20),
	).AssertFlash("message", "Uploaded 3 file(s) successfully!")

	client.From("/features/forms/file-uploads").Upload("/features/forms/file-uploads", nil,
		webtest.FakeFile("photo", "photo.png", 10),
	).AssertRedirectBackWithErrors("photo")
}

func TestOptimisticTogglesCanFailOnPurpose(t *testing.T) {
	client := signedIn(t)
	contact := client.Create(factories.Contact, func(c *models.Contact) { c.IsFavorite = false })
	path := fmt.Sprintf("/features/forms/optimistic-toggle/%d", contact.ID)

	client.Get("/features/forms/optimistic-updates").
		AssertInertia("Features/Forms/OptimisticUpdates").
		AssertProp("contacts.0.id", contact.ID)

	client.From("/features/forms/optimistic-updates").Post(path, url.Values{"simulate_error": {"1"}}).
		AssertRedirectBackWithErrors("contact")
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "is_favorite": false})

	client.From("/features/forms/optimistic-updates").Post(path, nil).AssertFlash("message", "Added to favorites.")
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "is_favorite": true})
}

func TestTheWayfinderPageReceivesASampleContact(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/forms/wayfinder").AssertNotFound()

	contact := client.Create(factories.Contact)

	client.Get("/features/forms/wayfinder").
		AssertInertia("Features/Forms/Wayfinder").
		AssertProp("sampleContact.id", contact.ID)
}
