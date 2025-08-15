package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"

	"github.com/jmoiron/sqlx"
)

var _ repository.CustomerRepository = (*CustomerRepository)(nil)

type CustomerRepository struct {
	db *sqlx.DB
}

func NewCustomerRepository(db *sqlx.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Create(ctx context.Context, c *domain.Customer) (int64, error) {
	query := `
		INSERT INTO customers (nationality_id, name, dob, phone_number, email)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id;
	`
	var id int64
	if err := r.db.QueryRowContext(ctx, query,
		c.NationalityID, c.Name, c.DOB, c.PhoneNumber, c.Email,
	).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *CustomerRepository) GetByID(ctx context.Context, id int64) (*domain.Customer, error) {
	var res domain.Customer
	err := r.db.GetContext(ctx, &res, `
		SELECT id, nationality_id, name, dob, phone_number, email, created_at, updated_at
		FROM customers WHERE id=$1`, id)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *CustomerRepository) List(ctx context.Context, q string, limit, offset int) ([]domain.Customer, int, error) {
	q = strings.TrimSpace(q)
	where := ``
	args := []any{}
	if q != "" {
		where = `WHERE name ILIKE $1 OR email ILIKE $1`
		args = append(args, "%"+q+"%")
	}

	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM customers %s`, where)
	var total int
	if err := r.db.GetContext(ctx, &total, countSQL, args...); err != nil {
		return nil, 0, err
	}

	listSQL := fmt.Sprintf(`
		SELECT id, nationality_id, name, dob, phone_number, email, created_at, updated_at
		FROM customers %s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)+1, len(args)+2)

	args = append(args, limit, offset)
	rows := []domain.Customer{}
	if err := r.db.SelectContext(ctx, &rows, listSQL, args...); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *CustomerRepository) Update(ctx context.Context, c *domain.Customer) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE customers
		SET nationality_id=$1, name=$2, dob=$3, phone_number=$4, email=$5, updated_at=NOW()
		WHERE id=$6
	`, c.NationalityID, c.Name, c.DOB, c.PhoneNumber, c.Email, c.ID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CustomerRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM customers WHERE id=$1`, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}