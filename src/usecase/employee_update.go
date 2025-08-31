package usecase

import (
	"context"
	"time"
	"employee_api/src/domain"
)

type EmployeeUpdateIn struct {
	ID        string  `json:"id"`
	Name      *string `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
}

type EmployeeUpdateUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeUpdateUsecase(repo domain.EmployeeRepository) *EmployeeUpdateUsecase {
	return &EmployeeUpdateUsecase{repo: repo}
}

func (uc *EmployeeUpdateUsecase) Do(ctx context.Context, in EmployeeUpdateIn) error {
	e, err := uc.repo.FindByID(ctx, domain.EmployeeID(in.ID))
	if err != nil { return err }
	if e == nil { return ErrNotFound }
	if in.Name != nil { e.Name = *in.Name }
	if in.Email != nil { e.Email = *in.Email }
	if in.Phone != nil { e.Phone = *in.Phone }
	e.UpdatedAt = time.Now()
	return uc.repo.Update(ctx, e)
}