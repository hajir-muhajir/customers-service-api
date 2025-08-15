package repository

import (
	"context"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
)

type CustomerRepository interface {
	Create(ctx context.Context, c *domain.Customer) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Customer, error)
	List(ctx context.Context, q string, limit, offset int) ([]domain.Customer, int, error)
	Update(ctx context.Context, c *domain.Customer) error
	Delete(ctx context.Context, id int64) error
}