package handlers

import (
    "os"
    "github.com/gofiber/fiber/v2"
    "example.com/go-api/internal/domain"
    "example.com/go-api/internal/infra/nodeclient"
)

type matrixInput struct{ Matrix domain.Matrix `json:"matrix"` }

func Health(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status":"ok"}) }

func Factorizacion(c *fiber.Ctx) error {
    var in matrixInput
    if err := c.BodyParser(&in); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    Q, R, err := domain.QRDecompose(in.Matrix)
    if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }

    url := os.Getenv("NODE_API_URL")
    stats, serr := nodeclient.New().PostStats(url, Q, R)

    resp := fiber.Map{"Q": Q, "R": R}
    if serr == nil { resp["stats"] = stats } else { resp["statsStatus"] = "degraded" }
    return c.JSON(resp)
}
