package http

import (
	"errx/cores"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GinHandler(fn func(*gin.Context) error, mapper func(cores.Code) int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			ce := cores.FromError(err)
			status := http.StatusInternalServerError
			if mapper != nil {
				status = mapper(ce.Code)
			} else {
				status = DefaultMap(ce.Code)
			}
			c.JSON(status, map[string]any{"code": string(ce.Code), "message": ce.Message, "details": ce.Metadata})
		}
	}
}
