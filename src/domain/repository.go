package domain

import "context"

type EmployeeRepository interface {
	Create(ctx context.Context, e *Employee) error
	FindByID(ctx context.Context, id EmployeeID) (*Employee, error)
	Update(ctx context.Context, e *Employee) error
	Delete(ctx context.Context, id EmployeeID) error
	Search(ctx context.Context, q EmployeeQuery) ([]*Employee, int, error)
}

type EmployeeQuery struct {
	CompanyID *string
	NameLike  *string
	Limit     int
	Offset    int
}