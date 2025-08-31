package usecase

import (
	"context"
	"time"

	"employee_api/src/domain"
	"github.com/google/uuid"
)

type EmployeeCreateIn struct {
	CompanyID string `json:"company_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type EmployeeCreateOut struct { ID string `json:"id"` }

type EmployeeCreateUsecase struct { repo domain.EmployeeRepository }

func NewEmployeeCreateUsecase(repo domain.EmployeeRepository) *EmployeeCreateUsecase {
	return &EmployeeCreateUsecase{repo: repo}
}

func (uc *EmployeeCreateUsecase) Do(ctx context.Context, in EmployeeCreateIn) (EmployeeCreateOut, error) {
	if in.CompanyID == "" || in.Name == "" || in.Email == "" {
		return EmployeeCreateOut{}, ErrInvalidInput
	}
	e := &domain.Employee{
		ID:        domain.EmployeeID(uuid.NewString()),
		CompanyID: in.CompanyID,
		Name:      in.Name,
		Email:     in.Email,
		Phone:     in.Phone,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := uc.repo.Create(ctx, e); err != nil { return EmployeeCreateOut{}, err }
	return EmployeeCreateOut{ID: string(e.ID)}, nil
}