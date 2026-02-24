package repository

import (
	"context"

	"org-structure-api/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepo struct {
	db *gorm.DB
}

func NewDepartmentRepo(db *gorm.DB) *DepartmentRepo {
	return &DepartmentRepo{db: db}
}

func (r *DepartmentRepo) Create(ctx context.Context, d *models.Department) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *DepartmentRepo) GetByID(ctx context.Context, id int) (*models.Department, error) {
	var d models.Department
	if err := r.db.WithContext(ctx).First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DepartmentRepo) Update(ctx context.Context, d *models.Department) error {
	return r.db.WithContext(ctx).Save(d).Error
}

func (r *DepartmentRepo) DeleteByID(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, id).Error
}

func (r *DepartmentRepo) ListChildren(ctx context.Context, parentID int) ([]models.Department, error) {
	var out []models.Department
	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("created_at asc").
		Find(&out).Error
	return out, err
}

func (r *DepartmentRepo) ReparentChildren(ctx context.Context, fromID int, toParentID *int) error {
	return r.db.WithContext(ctx).
		Model(&models.Department{}).
		Where("parent_id = ?", fromID).
		Update("parent_id", toParentID).Error
}
