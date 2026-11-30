// Package validator plugs go-playground/validator into Echo. Gin ships it built
// in (tag `binding`); Echo only defines the echo.Validator interface, so the app
// registers this adapter and handlers call c.Validate after c.Bind.
package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type customValidator struct {
	v *validator.Validate
}

// New returns an echo.Validator that checks `validate` struct tags.
func New() echo.Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report fields by their json name ("url"), the name the client sent.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return &customValidator{v: v}
}

// FieldErrors turns an error from Validate into one message per failed field,
// e.g. "url is invalid (required)". It returns nil when err is not a
// validation error, such as a malformed request body.
func FieldErrors(err error) []string {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return nil
	}
	msgs := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		msgs = append(msgs, fe.Field()+" is invalid ("+fe.Tag()+")")
	}
	return msgs
}

func (cv *customValidator) Validate(i any) error {
	return cv.v.Struct(i)
}
