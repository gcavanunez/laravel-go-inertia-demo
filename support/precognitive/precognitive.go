// Package precognitive answers Precognition requests (https://laravel.com/docs/precognition),
// which Laravel Go has no counterpart for yet.
package precognitive

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Validate binds and validates the request into a T as r.Validate does, and returns the
// response to send instead when the handler shouldn't carry on: the failure's response, as
// web.Fail would build it, or the answer to a Precognition request. A request with the
// Precognition: true header only asks whether its input is valid, so it gets a 204 when the
// fields named in Precognition-Validate-Only pass, or a 422 with their errors.
func Validate[T any](r *web.Request) (T, *web.Response) {
	form, err := r.Validate[T]()
	if r.Header.Get("Precognition") != "true" {
		if err != nil {
			return form, web.Fail(err)
		}

		return form, nil
	}

	invalid, ok := errors.AsType[*web.InputError](err)
	if err != nil && !ok {
		return form, web.Fail(err)
	}

	if ok {
		if fields := requested(r, invalid.Fields); len(fields) > 0 {
			return form, failed(fields)
		}
	}

	return form, precognitive(web.NoContent()).WithHeader("Precognition-Success", "true")
}

func failed(fields validation.Errors) *web.Response {
	message := (&web.InputError{Fields: fields}).Error()

	return precognitive(web.JSON(map[string]any{"message": message, "errors": fields})).
		WithStatus(http.StatusUnprocessableEntity)
}

// requested keeps the errors of the fields in Precognition-Validate-Only, and of the fields
// nested in them, or every error when the header names none.
func requested(r *web.Request, fields validation.Errors) validation.Errors {
	only := r.Header.Get("Precognition-Validate-Only")
	if only == "" {
		return fields
	}

	var kept validation.Errors
	for _, field := range fields {
		for name := range strings.SplitSeq(only, ",") {
			name = strings.TrimSpace(name)
			if field.Field == name || strings.HasPrefix(field.Field, name+".") {
				kept = append(kept, field)

				break
			}
		}
	}

	return kept
}

func precognitive(res *web.Response) *web.Response {
	return res.WithHeader("Precognition", "true").WithHeader("Vary", "Precognition")
}
