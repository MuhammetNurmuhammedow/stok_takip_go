package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// HTTPSRedirect redirects all HTTP requests to HTTPS
func HTTPSRedirect(httpsPort string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Protocol() == "http" {
			host := c.Hostname()
			url := fmt.Sprintf("https://%s:%s%s", host, httpsPort, c.OriginalURL())
			return c.Redirect(url, fiber.StatusMovedPermanently)
		}
		return c.Next()
	}
}
