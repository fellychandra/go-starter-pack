package bootstrap

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/fellychandra/laundry-pos-saas/internal/app/http"
	"github.com/fellychandra/laundry-pos-saas/internal/app/http/handler"
	healthUC "github.com/fellychandra/laundry-pos-saas/internal/usecase/health"
)

func Init() *fiber.App {
	app := fiber.New()

	app.Use(recover.New())
	app.Use(logger.New())

	healthUsecase := healthUC.NewUsecase()
	healthHandler := handler.NewHealthHandler(healthUsecase)

	http.Register(app, healthHandler)

	return app
}
