package main

import (
	"go-clean-arch/internal/domain"
	"go-clean-arch/internal/infrastructure"
	"go-clean-arch/internal/interfaces"
	"go-clean-arch/internal/routes"
	"go-clean-arch/internal/usecase"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	// Memory repos
	userRepo := infrastructure.NewMemoryRepository[domain.User]()
	productRepo := infrastructure.NewMemoryRepository[domain.Product]()

	// Usecases
	userUC := usecase.NewUserUseCase(userRepo)
	productUC := usecase.NewProductUseCase(productRepo)

	// Handlers
	userHandler := interfaces.NewUserHandler(userUC)
	productHandler := interfaces.NewProductHandler(productUC)

	// Router setup
	r := chi.NewRouter()

	// Mount routes
	routes.UserRoutes(r, userHandler)
	routes.ProductRoutes(r, productHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
