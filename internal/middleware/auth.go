package middleware

import (
	"recipes_api/internal/config"
	"recipes_api/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// APIKeyAuth middleware validates API key from query parameter, header, or form data
func APIKeyAuth(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Try to get API key from different sources
		apiKey := getAPIKeyFromRequest(c)

		if apiKey == "" {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "API key is required")
		}

		if apiKey != cfg.APIKey {
			return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Invalid API key")
		}

		return c.Next()
	}
}

// getAPIKeyFromRequest extracts API key from various sources
func getAPIKeyFromRequest(c *fiber.Ctx) string {
	// 1. Try query parameter 'apikey'
	if apiKey := c.Query("apikey"); apiKey != "" {
		return apiKey
	}

	// 2. Try query parameter 'api_key'
	if apiKey := c.Query("api_key"); apiKey != "" {
		return apiKey
	}

	// 3. Try header 'X-API-Key'
	if apiKey := c.Get("X-API-Key"); apiKey != "" {
		return apiKey
	}

	// 4. Try header 'Authorization' with 'Bearer ' prefix
	if auth := c.Get("Authorization"); auth != "" {
		if len(auth) > 7 && auth[:7] == "Bearer " {
			return auth[7:]
		}
	}

	// 5. Try form data 'apikey'
	if apiKey := c.FormValue("apikey"); apiKey != "" {
		return apiKey
	}

	// 6. Try form data 'api_key'
	if apiKey := c.FormValue("api_key"); apiKey != "" {
		return apiKey
	}

	return ""
}
