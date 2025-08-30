package main

import (
    "log"
    "github.com/gofiber/fiber/v2"
    fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
    httpTransport "example.com/go-api/internal/transport/http"
    "example.com/go-api/internal/observability"
)

func main() {
    observability.InitMetrics()

    app := fiber.New(fiber.Config{DisableStartupMessage: true})
    app.Use(fiberLogger.New())

    httpTransport.RegisterRoutes(app)

    log.Fatal(app.Listen(":8080"))
}
