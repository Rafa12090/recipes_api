package main

import (
	"log"

	"recipes_api/internal/config"
	"recipes_api/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	_ "recipes_api/docs" // This is required for Swagger

	fiberSwagger "github.com/arsmn/fiber-swagger/v2"
)

// @title           Recipes API
// @version         1.0
// @description     This is a sample recipes API server with API key authentication.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:3000
// @BasePath  /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in query
// @name apikey
// @description API key authentication via query parameter

// @securityDefinitions.apikey ApiKeyHeader
// @in header
// @name X-API-Key
// @description API key authentication via header

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description API key authentication via Authorization header (use 'Bearer {key}')

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	cfg := config.Load()

	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ErrorHandler: customErrorHandler,
	})

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	// Swagger route (public)
	app.Get("/swagger/*", fiberSwagger.New(fiberSwagger.Config{
		URL: "/swagger/doc.json",
	}))

	routes.Setup(app, cfg)

	port := cfg.Port
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s\n", port)
	log.Printf("Swagger docs available at: http://localhost:%s/swagger/\n", port)
	log.Fatal(app.Listen(":" + port))
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   true,
		"code":    code,
		"message": message,
	})
}
