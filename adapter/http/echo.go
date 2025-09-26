package http

import (
	"net/http"

	"github.com/egichandrap/errx/cores"

	"github.com/labstack/echo/v4"
)

func EchoHandler(fn func(echo.Context) error, mapper func(cores.Code) int) echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := fn(c); err != nil {
			ce := cores.FromError(err)
			status := http.StatusInternalServerError
			if mapper != nil {
				status = mapper(ce.Code)
			} else {
				status = DefaultMap(ce.Code)
			}
			return c.JSON(status, map[string]any{"code": string(ce.Code), "message": ce.Message, "details": ce.Metadata})
		}
		return nil
	}
}
