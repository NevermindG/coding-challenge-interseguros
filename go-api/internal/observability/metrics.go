package observability

import (
    "github.com/gofiber/fiber/v2"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    adaptor "github.com/gofiber/adaptor/v2"
)

func MetricsHandler() fiber.Handler {
    h := promhttp.Handler()
    return adaptor.HTTPHandler(h)
}

func InitMetrics() {}
