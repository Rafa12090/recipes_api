package handlers

import (
	"recipes_api/pkg/utils"
	"time"

	"github.com/gofiber/fiber/v2"
)

// HealthCheck godoc
// @Summary Health check endpoint
// @Description Get the health status of the API
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "Health check successful"
// @Router /health [get]
func HealthCheck(c *fiber.Ctx) error {
	date := fiber.Map{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"uptime":    "running",
	}

	return utils.SuccessResponse(c, "Health check successful", date)
}
