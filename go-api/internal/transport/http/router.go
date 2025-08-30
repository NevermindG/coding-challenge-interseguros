package http

import (
    "github.com/gofiber/fiber/v2"
    "example.com/go-api/internal/transport/http/handlers"
    "example.com/go-api/internal/auth"
    "example.com/go-api/internal/observability"
)

func RegisterRoutes(app *fiber.App){
    app.Get("/metrics", observability.MetricsHandler())

    v1 := app.Group("/v1", auth.JWTMiddleware())
    v1.Get("/health", handlers.Health)
    v1.Post("/factorizacion", handlers.Factorizacion)
}
