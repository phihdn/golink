package validator_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/phihdn/golink/pkg/validator"
)

type input struct {
	URL string `validate:"required,url"`
}

func TestValidate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "valid url", url: "https://example.com"},
		{name: "empty", url: "", wantErr: true},
		{name: "not a url", url: "not-a-url", wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validator.New().Validate(input{URL: tc.url})

			assert.Equal(t, tc.wantErr, err != nil)
		})
	}
}

type body struct {
	URL string `json:"url"           validate:"required,url"`
	Exp int64  `json:"exp,omitempty" validate:"gte=0"`
	Raw string `json:"-"             validate:"required"`
}

func TestFieldErrors(t *testing.T) {
	t.Parallel()

	t.Run("one message per failed field, named by json tag", func(t *testing.T) {
		t.Parallel()

		err := validator.New().Validate(body{URL: "nope", Exp: -1, Raw: "x"})

		assert.Equal(
			t,
			[]string{"url is invalid (url)", "exp is invalid (gte)"},
			validator.FieldErrors(err),
		)
	})

	t.Run("field without a json name keeps its Go name", func(t *testing.T) {
		t.Parallel()

		err := validator.New().Validate(body{URL: "https://example.com"})

		assert.Equal(t, []string{"Raw is invalid (required)"}, validator.FieldErrors(err))
	})

	t.Run("not a validation error", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, validator.FieldErrors(errors.New("bad json")))
		assert.Nil(t, validator.FieldErrors(nil))
	})
}
