package usecase

import (
	"context"
	"employee_api/src/domain"
)

type EmployeeDeleteUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeDeleteUsecase(repo domain.EmployeeRepository) *EmployeeDeleteUsecase {
	return &EmployeeDeleteUsecase{repo: repo}
}

func (uc *EmployeeDeleteUsecase) Do(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, domain.EmployeeID(id))
}