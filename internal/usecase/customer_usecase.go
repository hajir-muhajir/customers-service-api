package usecase

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"
)

var (
	emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	phoneRe = regexp.MustCompile(`^\+?[0-9]{8,20}$`)
)

type CustomerUsecase struct{ repo repository.CustomerRepository }

func NewCustomerUsecase(repo repository.CustomerRepository) *CustomerUsecase { return &CustomerUsecase{repo: repo} }

func (uc *CustomerUsecase) Create(ctx context.Context, c *domain.Customer) (int64, error) {
	if err := validateCustomer(c); err != nil {
		return 0, err
	}
	return uc.repo.Create(ctx, c)
}

func (uc *CustomerUsecase) GetByID(ctx context.Context, id int64) (*domain.Customer, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *CustomerUsecase) List(ctx context.Context, q string, limit, offset int) ([]domain.Customer, int, error) {
	limit, offset = normalizePagination(limit, offset)
	return uc.repo.List(ctx, strings.TrimSpace(q), limit, offset)
}

func (uc *CustomerUsecase) Update(ctx context.Context, c *domain.Customer) error {
	if c.ID == 0 {
		return errors.New("id is required")
	}
	if err := validateCustomer(c); err != nil {
		return err
	}
	return uc.repo.Update(ctx, c)
}

func (uc *CustomerUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

func validateCustomer(c *domain.Customer) error {
	if c.NationalityID <= 0 {
		return errors.New("nationality_id is required")
	}
	if c.Name == "" || len(c.Name) > 50 {
		return errors.New("name is required and must be <= 50 chars")
	}
	if c.Email == "" || len(c.Email) > 500 || !emailRe.MatchString(c.Email) {
		return errors.New("invalid email")
	}
	if c.PhoneNumber == "" || len(c.PhoneNumber) > 20 || !phoneRe.MatchString(c.PhoneNumber) {
		return errors.New("invalid phone number")
	}
	if c.DOB.IsZero() || c.DOB.After(time.Now()) {
		return errors.New("invalid dob")
	}
	return nil
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 || limit > 1000 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}