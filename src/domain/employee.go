package domain

import "time"

type EmployeeID string

type Employee struct {
	ID        EmployeeID
	CompanyID string
	Name      string
	Email     string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
}