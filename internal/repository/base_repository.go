package repository

import "go-clean-arch/internal/domain"

// Generic repository contract
type Repository[T domain.Entity] interface {
	Add(item T)
	GetAll() []T
	GetByID(id int) (T, bool)
}
