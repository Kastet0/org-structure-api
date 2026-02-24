package repository

import (
	"context"

	"org-structure-api/internal/models"

	"gorm.io/gorm"
)

type EmployeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepo(db *gorm.DB) *EmployeeRepo {
	return &EmployeeRepo{db: db}
}

func (r *EmployeeRepo) Create(ctx context.Context, e *models.Employee) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *EmployeeRepo) ListByDepartment(ctx context.Context, departmentID int) ([]models.Employee, error) {
	var out []models.Employee
	err := r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Order("created_at asc"). // соответствует ТЗ
		Find(&out).Error
	return out, err
}

func (r *EmployeeRepo) ReassignDepartment(ctx context.Context, fromDepartmentID, toDepartmentID int) error {
	return r.db.WithContext(ctx).
		Model(&models.Employee{}).
		Where("department_id = ?", fromDepartmentID).
		Update("department_id", toDepartmentID).Error
}
