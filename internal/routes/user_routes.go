package routes

import (
	"masa/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(r fiber.Router, h *handler.UserHandler) {
	r.Post("/users", h.CreateUser)
	r.Get("/users/:id", h.GetUser)
	r.Get("/users", h.ListUsers)
	r.Put("/users/:id", h.UpdateUser)
	r.Delete("/users/:id", h.DeleteUser)
}
