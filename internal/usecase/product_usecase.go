package usecase

import (
	"fmt"
	"go-clean-arch/internal/domain"
	"go-clean-arch/internal/repository"
)

type ProductUseCase struct {
	repo repository.Repository[domain.Product]
}

func NewProductUseCase(repo repository.Repository[domain.Product]) *ProductUseCase {
	return &ProductUseCase{repo: repo}
}

func (uc *ProductUseCase) CreateProduct(product domain.Product) {
	uc.repo.Add(product)
	fmt.Println("Product created:", product.Name)
}

func (uc *ProductUseCase) ListProducts() {
	for _, p := range uc.repo.GetAll() {
		fmt.Println("Product:", p.Name, "Price:", p.Price)
	}
}
