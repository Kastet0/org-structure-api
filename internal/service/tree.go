package service

import "org-structure-api/internal/models"

type DepartmentTree struct {
	Department models.Department `json:"department"`
	Employees  []models.Employee `json:"employees,omitempty"`
	Children   []DepartmentTree  `json:"children"`
}