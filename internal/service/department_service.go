package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"org-structure-api/internal/models"
	"org-structure-api/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type UpdateDepartmentInput struct {
	Name     *string
	ParentID **int
}

type DepartmentService struct {
	db    *gorm.DB
	depts *repository.DepartmentRepo
	emps  *repository.EmployeeRepo
}

func NewDepartmentService(db *gorm.DB, depts *repository.DepartmentRepo, emps *repository.EmployeeRepo) *DepartmentService {
	return &DepartmentService{db: db, depts: depts, emps: emps}
}

func (s *DepartmentService) CreateDepartment(ctx context.Context, name string, parentID *int) (*models.Department, error) {
	name = strings.TrimSpace(name)
	if err := ValidateLen1to200(name); err != nil {
		return nil, err
	}

	if parentID != nil {
		if _, err := s.depts.GetByID(ctx, *parentID); err != nil {
			return nil, mapGormErr(err)
		}
	}

	d := &models.Department{Name: name, ParentID: parentID}
	if err := s.depts.Create(ctx, d); err != nil {
		return nil, mapPgConflict(err)
	}
	return d, nil
}

func (s *DepartmentService) CreateEmployee(ctx context.Context, departmentID int, fullName, position string, hiredAt *time.Time) (*models.Employee, error) {
	fullName = strings.TrimSpace(fullName)
	position = strings.TrimSpace(position)

	if err := ValidateLen1to200(fullName); err != nil {
		return nil, err
	}
	if err := ValidateLen1to200(position); err != nil {
		return nil, err
	}

	if _, err := s.depts.GetByID(ctx, departmentID); err != nil {
		return nil, mapGormErr(err)
	}

	e := &models.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}

	if err := s.emps.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *DepartmentService) GetDepartmentTree(ctx context.Context, id int, depth int, includeEmployees bool) (*DepartmentTree, error) {
	if depth <= 0 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	d, err := s.depts.GetByID(ctx, id)
	if err != nil {
		return nil, mapGormErr(err)
	}

	node := &DepartmentTree{
		Department: *d,
		Children:   []DepartmentTree{},
	}

	if includeEmployees {
		emps, err := s.emps.ListByDepartment(ctx, id)
		if err != nil {
			return nil, err
		}
		node.Employees = emps
	}

	if depth == 1 {
		children, err := s.depts.ListChildren(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, c := range children {
			childNode := DepartmentTree{
				Department: c,
				Children:   []DepartmentTree{},
			}
			if includeEmployees {
				ce, err := s.emps.ListByDepartment(ctx, c.ID)
				if err != nil {
					return nil, err
				}
				childNode.Employees = ce
			}
			node.Children = append(node.Children, childNode)
		}
		return node, nil
	}

	children, err := s.depts.ListChildren(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, c := range children {
		sub, err := s.GetDepartmentTree(ctx, c.ID, depth-1, includeEmployees)
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, *sub)
	}

	return node, nil
}

func (s *DepartmentService) UpdateDepartment(ctx context.Context, id int, in UpdateDepartmentInput) (*models.Department, error) {
	d, err := s.depts.GetByID(ctx, id)
	if err != nil {
		return nil, mapGormErr(err)
	}

	if in.Name != nil {
		n := strings.TrimSpace(*in.Name)
		if err := ValidateLen1to200(n); err != nil {
			return nil, err
		}
		d.Name = n
	}

	if in.ParentID != nil {
		newParentID := *in.ParentID

		if newParentID != nil && *newParentID == id {
			return nil, ErrBadRequest
		}

		if newParentID != nil {
			if _, err := s.depts.GetByID(ctx, *newParentID); err != nil {
				return nil, mapGormErr(err)
			}
			if err := s.ensureNoCycle(ctx, id, *newParentID); err != nil {
				return nil, err
			}
		}

		d.ParentID = newParentID
	}

	if err := s.depts.Update(ctx, d); err != nil {
		return nil, mapPgConflict(err)
	}
	return d, nil
}

func (s *DepartmentService) DeleteDepartment(ctx context.Context, id int, mode string, reassignTo *int) error {
	dept, err := s.depts.GetByID(ctx, id)
	if err != nil {
		return mapGormErr(err)
	}

	switch mode {
	case "", "cascade":
		return s.depts.DeleteByID(ctx, id)

	case "reassign":
		if reassignTo == nil {
			return ErrBadRequest
		}
		if *reassignTo == id {
			return ErrBadRequest
		}
		if _, err := s.depts.GetByID(ctx, *reassignTo); err != nil {
			return mapGormErr(err)
		}

		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			deptsRepo := repository.NewDepartmentRepo(tx)
			empsRepo := repository.NewEmployeeRepo(tx)

			if err := empsRepo.ReassignDepartment(ctx, id, *reassignTo); err != nil {
				return err
			}
			if err := deptsRepo.ReparentChildren(ctx, id, dept.ParentID); err != nil {
				return err
			}
			if err := deptsRepo.DeleteByID(ctx, id); err != nil {
				return err
			}
			return nil
		})

	default:
		return ErrBadRequest
	}
}

func (s *DepartmentService) ensureNoCycle(ctx context.Context, movingID int, newParentID int) error {
	cur := newParentID
	for {
		if cur == movingID {
			return ErrConflict
		}
		d, err := s.depts.GetByID(ctx, cur)
		if err != nil {
			return mapGormErr(err)
		}
		if d.ParentID == nil {
			return nil
		}
		cur = *d.ParentID
	}
}

func mapGormErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

func mapPgConflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return ErrConflict
		}
	}
	return err
}
