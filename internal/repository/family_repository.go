package repository

import (
	"context"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
)

type FamilyRepository interface {
	Create(ctx context.Context, f *domain.FamilyMember) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.FamilyMember, error)
	ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]domain.FamilyMember, int, error)
	Update(ctx context.Context, f *domain.FamilyMember) error
	Delete(ctx context.Context, id int64) error
}