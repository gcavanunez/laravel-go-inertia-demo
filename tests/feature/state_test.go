package feature_test

import "testing"

func TestFlashDataCarriesAMessageAndItsType(t *testing.T) {
	client := signedIn(t)
	from := client.From("/features/state/flash-data")

	from.Post("/features/state/flash-data", nil).
		AssertInertia("Features/State/FlashData").
		AssertFlash("message", "This is a flash message from the server!").
		AssertFlash("type", "success")

	from.Post("/features/state/flash-data/error", nil).AssertFlash("type", "error")
	from.Post("/features/state/flash-data/warning", nil).AssertFlash("type", "warning")

	client.Get("/features/state/flash-data").AssertFlashMissing("message")
}

func TestUseHTTPAnswersWithJSON(t *testing.T) {
	client := signedIn(t)

	client.PostJSON("/features/http/use-http/api", map[string]any{"name": "Taylor"}).
		AssertOK().
		AssertJSONPath("message", "Hello, Taylor!")

	client.PostJSON("/features/http/use-http/api", map[string]any{}).AssertJSONPath("message", "Hello, World!")
}

func TestPagesWithoutHandlersRenderTheirComponents(t *testing.T) {
	client := signedIn(t)

	for path, component := range map[string]string{
		"/features/forms/use-form-context":            "Features/Forms/UseFormContext",
		"/features/navigation/view-transitions":       "Features/Navigation/ViewTransitions",
		"/features/prefetching/link-prefetch":         "Features/Prefetching/LinkPrefetch",
		"/features/prefetching/cache-management":      "Features/Prefetching/CacheManagement",
		"/features/state/remember":                    "Features/State/Remember",
		"/features/state/shared-props":                "Features/State/SharedProps",
		"/features/layouts/persistent-layouts/page-2": "Features/Layouts/PersistentLayoutsPageTwo",
		"/features/layouts/head":                      "Features/Layouts/Head",
		"/features/errors/network-errors":             "Features/Errors/NetworkErrors",
	} {
		client.Get(path).AssertOK().AssertInertia(component)
	}
}
