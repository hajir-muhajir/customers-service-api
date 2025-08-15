package postgres

import (
	"context"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"

	"github.com/jmoiron/sqlx"
)

var _ repository.NationalityRepository = (*NationalityRepository)(nil)

type NationalityRepository struct{ db *sqlx.DB }

func NewNationalityRepository(db *sqlx.DB) *NationalityRepository {
	return &NationalityRepository{db: db}
}

func (r *NationalityRepository) List(ctx context.Context) ([]domain.Nationality, error) {
	var items []domain.Nationality
	err := r.db.SelectContext(ctx, &items, `
		SELECT id, name, code, created_at, updated_at
		FROM nationalities
		ORDER BY name ASC
	`)
	return items, err
}