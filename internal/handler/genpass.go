package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/rs/zerolog"

	"github.com/phihdn/golink/pkg/random"
)

const passwordLength = 10

type GenPass struct {
	gen random.Generator
}

func NewGenPass(gen random.Generator) *GenPass {
	return &GenPass{gen: gen}
}

// GeneratePassword godoc
//
//	@Summary		Generate a password
//	@Description	Returns a random 10-character alphanumeric password as plain text.
//	@Tags			password
//	@Produce		plain
//	@Success		200	{string}	string	"aB3dE6gH9j"
//	@Failure		500	{object}	model.ErrorResponse
//	@Router			/v1/gen-pass [get]
func (g *GenPass) GeneratePassword(c *echo.Context) error {
	password, err := g.gen.String(passwordLength)
	if err != nil {
		zerolog.Ctx(c.Request().Context()).Error().Err(err).Msg("generate password failed")
		return err
	}

	return c.String(http.StatusOK, password)
}
