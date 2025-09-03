package routes

import (
	"go-clean-arch/internal/interfaces"

	"github.com/go-chi/chi/v5"
)

func ProductRoutes(r chi.Router, handler *interfaces.ProductHandler) {
	r.Route("/products", func(r chi.Router) {
		r.Post("/", handler.CreateProduct)
		r.Get("/", handler.ListProducts)
	})
}
