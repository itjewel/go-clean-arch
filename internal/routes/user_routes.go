package routes

import (
	"go-clean-arch/internal/interfaces"

	"github.com/go-chi/chi/v5"
)

func UserRoutes(r chi.Router, handler *interfaces.UserHandler) {
	r.Route("/users", func(r chi.Router) {
		r.Post("/", handler.CreateUser)
		r.Get("/", handler.ListUsers)
	})
}
