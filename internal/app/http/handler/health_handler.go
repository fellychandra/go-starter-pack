package handler

import (
	healthUC "github.com/fellychandra/laundry-pos-saas/internal/usecase/health"
	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	uc *healthUC.Usecase
}

func NewHealthHandler(uc *healthUC.Usecase) *HealthHandler {
	return &HealthHandler{uc}
}

func (h *HealthHandler) Check(c *fiber.Ctx) error {
	return c.JSON(h.uc.Check())
}
