package domain

import "time"

type Customer struct {
	ID            int64      `db:"id" json:"id"`
	NationalityID int64      `db:"nationality_id" json:"nationality_id"`
	Name          string     `db:"name" json:"name"`
	DOB           time.Time  `db:"dob" json:"dob"`
	PhoneNumber   string     `db:"phone_number" json:"phone_number"`
	Email         string     `db:"email" json:"email"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
}