package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"
)

type FamilyUsecase struct {
	repo     repository.FamilyRepository
	custRepo repository.CustomerRepository
}

func NewFamilyUsecase(repo repository.FamilyRepository, custRepo repository.CustomerRepository) *FamilyUsecase {
	return &FamilyUsecase{repo: repo, custRepo: custRepo}
}

func (uc *FamilyUsecase) Create(ctx context.Context, f *domain.FamilyMember) (int64, error) {
	if err := uc.validateFamily(f); err != nil {
		return 0, err
	}
	return uc.repo.Create(ctx, f)
}

func (uc *FamilyUsecase) GetByID(ctx context.Context, id int64) (*domain.FamilyMember, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *FamilyUsecase) ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]domain.FamilyMember, int, error) {
	limit, offset = normalizePagination(limit, offset)
	return uc.repo.ListByCustomer(ctx, customerID, limit, offset)
}

func (uc *FamilyUsecase) Update(ctx context.Context, f *domain.FamilyMember) error {
	if f.ID == 0 {
		return errors.New("id is required")
	}
	if err := uc.validateFamily(f); err != nil {
		return err
	}
	return uc.repo.Update(ctx, f)
}

func (uc *FamilyUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *FamilyUsecase) validateFamily(f *domain.FamilyMember) error {
	
	if strings.TrimSpace(f.Relation) == "" || len(f.Relation) > 50 {
		return errors.New("relation is required and must be <= 50 chars")
	}
	if strings.TrimSpace(f.Name) == "" || len(f.Name) > 50 {
		return errors.New("name is required and must be <= 50 chars")
	}
	if f.DOB.IsZero() || f.DOB.After(time.Now()) {
		return errors.New("invalid dob")
	}
	return nil
}