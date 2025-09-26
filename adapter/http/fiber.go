package http

import (
	"github.com/egichandrap/errx/cores"

	"net/http"

	"github.com/gofiber/fiber/v2"
)

func FiberHandler(fn func(*fiber.Ctx) error, mapper func(cores.Code) int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if err := fn(c); err != nil {
			ce := cores.FromError(err)
			status := http.StatusInternalServerError
			if mapper != nil {
				status = mapper(ce.Code)
			} else {
				status = DefaultMap(ce.Code)
			}
			return c.Status(status).JSON(fiber.Map{"code": string(ce.Code), "message": ce.Message, "details": ce.Metadata})
		}
		return nil
	}
}
