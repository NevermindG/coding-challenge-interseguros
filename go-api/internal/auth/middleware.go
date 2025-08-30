package auth

import (
    "os"
    "strings"
    "github.com/gofiber/fiber/v2"
)

func JWTMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        secret := os.Getenv("JWT_SECRET")
        if secret == "" { return c.Next() }
        h := c.Get("Authorization")
        if !strings.HasPrefix(h, "Bearer ") { return fiber.ErrUnauthorized }
        token := strings.TrimPrefix(h, "Bearer ")
        if len(token) < 10 { return fiber.ErrUnauthorized }
        return c.Next()
    }
}
