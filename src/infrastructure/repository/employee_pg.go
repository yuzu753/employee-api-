package repository

import (
	"context"
	"strconv"
	"strings"

	"employee_api/src/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmployeePg struct { db *pgxpool.Pool }

func NewEmployeePg(db *pgxpool.Pool) *EmployeePg { return &EmployeePg{db: db} }

func (r *EmployeePg) Create(ctx context.Context, e *domain.Employee) error {
	const q = `INSERT INTO employees(id, company_id, name, email, phone, created_at, updated_at)
	VALUES($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.Exec(ctx, q, e.ID, e.CompanyID, e.Name, e.Email, e.Phone, e.CreatedAt, e.UpdatedAt)
	return err
}

func (r *EmployeePg) FindByID(ctx context.Context, id domain.EmployeeID) (*domain.Employee, error) {
	const q = `SELECT id, company_id, name, email, phone, created_at, updated_at FROM employees WHERE id=$1`
	row := r.db.QueryRow(ctx, q, id)
	var e domain.Employee
	if err := row.Scan(&e.ID, &e.CompanyID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows { return nil, nil }
		return nil, err
	}
	return &e, nil
}

func (r *EmployeePg) Update(ctx context.Context, e *domain.Employee) error {
	const q = `UPDATE employees SET company_id=$2,name=$3,email=$4,phone=$5,updated_at=$6 WHERE id=$1`
	_, err := r.db.Exec(ctx, q, e.ID, e.CompanyID, e.Name, e.Email, e.Phone, e.UpdatedAt)
	return err
}

func (r *EmployeePg) Delete(ctx context.Context, id domain.EmployeeID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM employees WHERE id=$1`, id)
	return err
}

func (r *EmployeePg) Search(ctx context.Context, q domain.EmployeeQuery) ([]*domain.Employee, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if q.CompanyID != nil {
		where = append(where, "company_id=$1")
		args = append(args, *q.CompanyID)
	}
	nameParam := 0
	if q.NameLike != nil {
		nameParam = len(args)+1
		where = append(where, "name ILIKE '%' || $"+strconv.Itoa(nameParam)+" || '%'")
		args = append(args, *q.NameLike)
	}

	countSQL := "SELECT COUNT(1) FROM employees WHERE " + strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil { return nil, 0, err }

	if q.Limit <= 0 { q.Limit = 20 }
	listSQL := "SELECT id, company_id, name, email, phone, created_at, updated_at FROM employees WHERE " + strings.Join(where, " AND ") + " ORDER BY created_at DESC LIMIT $"+strconv.Itoa(len(args)+1)+" OFFSET $"+strconv.Itoa(len(args)+2)
	args = append(args, q.Limit, q.Offset)

	rows, err := r.db.Query(ctx, listSQL, args...)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	var items []*domain.Employee
	for rows.Next() {
		var e domain.Employee
		if err := rows.Scan(&e.ID, &e.CompanyID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt); err != nil { return nil, 0, err }
		items = append(items, &e)
	}
	return items, total, nil
}