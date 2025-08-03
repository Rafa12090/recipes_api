package routes

import (
	"recipes_api/internal/config"
	"recipes_api/internal/handlers"
	"recipes_api/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App, cfg *config.Config) {
	api := app.Group("/api/v1")

	// Public routes (no API key required)
	api.Get("/health", handlers.HealthCheck)

	// Protected routes (API key required)
	recipesRoutes := api.Group("/recipes", middleware.APIKeyAuth(cfg))
	recipesRoutes.Get("/health", handlers.HealthCheck)
	recipesRoutes.Get("/", handlers.GetRecipes)
	recipesRoutes.Get("/:id", handlers.GetRecipeByID)
	recipesRoutes.Post("/", handlers.CreateRecipe)
	recipesRoutes.Put("/:id", handlers.UpdateRecipe)
	recipesRoutes.Delete("/:id", handlers.DeleteRecipe)

	app.Use("*", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Route not found",
		})
	})

}
