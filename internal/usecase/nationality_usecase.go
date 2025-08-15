package usecase

import (
	"context"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"
)

type NationalityUsecase struct {
	repo repository.NationalityRepository
}

func NewNationalityUsecase(repo repository.NationalityRepository) *NationalityUsecase {
	return &NationalityUsecase{repo: repo}
}

func (uc *NationalityUsecase) List(ctx context.Context) ([]domain.Nationality, error) {
	return uc.repo.List(ctx)
}