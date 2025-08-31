package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeGetUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeGetUsecase(repo domain.EmployeeRepository) *EmployeeGetUsecase {
	return &EmployeeGetUsecase{repo: repo}
}

func (uc *EmployeeGetUsecase) Do(ctx context.Context, id string) (*domain.Employee, error) {
	e, err := uc.repo.FindByID(ctx, domain.EmployeeID(id))
	if err != nil { return nil, err }
	if e == nil { return nil, ErrNotFound }
	return e, nil
}