package infrastructure

import "go-clean-arch/internal/domain"

// Generic in-memory repo implementation
type MemoryRepository[T domain.Entity] struct {
	data []T
}

func NewMemoryRepository[T domain.Entity]() *MemoryRepository[T] {
	return &MemoryRepository[T]{}
}

func (r *MemoryRepository[T]) Add(item T) {
	r.data = append(r.data, item)
}

func (r *MemoryRepository[T]) GetAll() []T {
	return r.data
}

func (r *MemoryRepository[T]) GetByID(id int) (T, bool) {
	for _, v := range r.data {
		if v.GetID() == id {
			return v, true
		}
	}
	var zero T
	return zero, false
}
