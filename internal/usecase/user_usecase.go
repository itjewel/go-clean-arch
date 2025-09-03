package usecase

import (
	"fmt"
	"go-clean-arch/internal/domain"
	"go-clean-arch/internal/repository"
)

type UserUseCase struct {
	repo repository.Repository[domain.User]
}

func NewUserUseCase(repo repository.Repository[domain.User]) *UserUseCase {
	return &UserUseCase{repo: repo}
}

func (uc *UserUseCase) CreateUser(user domain.User) {
	uc.repo.Add(user)
	fmt.Println("User created:", user.Name)
}

func (uc *UserUseCase) ListUsers() {
	for _, u := range uc.repo.GetAll() {
		fmt.Println("User:", u.Name, "Age:", u.Age)
	}
}

func (uc *UserUseCase) GetAllUsers() []domain.User {
	return uc.repo.GetAll()
}

func (uc *ProductUseCase) GetAllProducts() []domain.Product {
	return uc.repo.GetAll()
}
