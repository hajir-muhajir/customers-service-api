package domain

import "time"

type FamilyMember struct {
	ID        int64     `db:"id" json:"id"`
	CustomerID int64    `db:"customer_id" json:"customer_id"`
	Relation  string    `db:"relation" json:"relation"`
	Name      string    `db:"name" json:"name"`
	DOB       time.Time `db:"dob" json:"dob"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}