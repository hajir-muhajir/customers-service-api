package postgres

import (
	"context"
	"database/sql"

	"github.com/hajir-muhajir/customers-service-api/internal/domain"
	"github.com/hajir-muhajir/customers-service-api/internal/repository"

	"github.com/jmoiron/sqlx"
)

var _ repository.FamilyRepository = (*FamilyRepository)(nil)

type FamilyRepository struct{ db *sqlx.DB }

func NewFamilyRepository(db *sqlx.DB) *FamilyRepository { return &FamilyRepository{db: db} }

func (r *FamilyRepository) Create(ctx context.Context, f *domain.FamilyMember) (int64, error) {
	var id int64
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO family_list (customer_id, relation, name, dob)
		VALUES ($1,$2,$3,$4) RETURNING id`,
		f.CustomerID, f.Relation, f.Name, f.DOB,
	).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *FamilyRepository) GetByID(ctx context.Context, id int64) (*domain.FamilyMember, error) {
	var res domain.FamilyMember
	if err := r.db.GetContext(ctx, &res, `
		SELECT id,customer_id,relation,name,dob,created_at,updated_at
		FROM family_list WHERE id=$1`, id); err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *FamilyRepository) ListByCustomer(ctx context.Context, customerID int64, limit, offset int) ([]domain.FamilyMember, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM family_list WHERE customer_id=$1`, customerID); err != nil {
		return nil, 0, err
	}
	rows := []domain.FamilyMember{}
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id,customer_id,relation,name,dob,created_at,updated_at
		FROM family_list
		WHERE customer_id=$1
		ORDER BY id DESC
		LIMIT $2 OFFSET $3
	`, customerID, limit, offset); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *FamilyRepository) Update(ctx context.Context, f *domain.FamilyMember) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE family_list
		SET relation=$1,name=$2,dob=$3,updated_at=NOW()
		WHERE id=$4`,
		f.Relation, f.Name, f.DOB, f.ID)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *FamilyRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM family_list WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}