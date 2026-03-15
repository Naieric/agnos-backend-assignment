package models

import (
	"database/sql"
	"time"
)

type Hospital struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Staff struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	HospitalID   int64  `json:"hospital_id"`
}

type Patient struct {
	ID          int64         `json:"id"`
	FirstName   string        `json:"first_name"`
	LastName    string        `json:"last_name"`
	NationalID  sql.NullString `json:"national_id"`
	PassportID  sql.NullString `json:"passport_id"`
	DateOfBirth time.Time     `json:"date_of_birth"`
	PhoneNumber sql.NullString `json:"phone_number"`
	Email       sql.NullString `json:"email"`
	HospitalID  int64         `json:"hospital_id"`
}
