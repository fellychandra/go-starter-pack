package http

import (
	"github.com/fellychandra/laundry-pos-saas/internal/app/http/handler"
	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, healthHandler *handler.HealthHandler) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/health", healthHandler.Check)
}
