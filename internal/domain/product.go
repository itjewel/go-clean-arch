package domain

type Product struct {
	ID    int
	Name  string
	Price float64
}

func (p Product) GetID() int {
	return p.ID
}
