package repository

import (
	"context"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
)

type NationalityRepository interface {
	List(ctx context.Context) ([]domain.Nationality, error)
}