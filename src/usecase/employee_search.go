package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeSearchIn struct {
	CompanyID *string
	NameLike  *string
	Limit     int
	Offset    int
}

type EmployeeSearchUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeSearchUsecase(repo domain.EmployeeRepository) *EmployeeSearchUsecase {
	return &EmployeeSearchUsecase{repo: repo}
}

func (uc *EmployeeSearchUsecase) Do(ctx context.Context, in EmployeeSearchIn) ([]*domain.Employee, int, error) {
	q := domain.EmployeeQuery{CompanyID: in.CompanyID, NameLike: in.NameLike, Limit: in.Limit, Offset: in.Offset}
	return uc.repo.Search(ctx, q)
}