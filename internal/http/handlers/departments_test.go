package handlers_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"org-structure-api/internal/http/handlers"
	"org-structure-api/internal/models"
	"org-structure-api/internal/service"

	"github.com/stretchr/testify/require"
)

type fakeSvc struct{}

func (f *fakeSvc) CreateDepartment(ctx context.Context, name string, parentID *int) (*models.Department, error) {
	if strings.TrimSpace(name) == "" {
		return nil, service.ErrBadRequest
	}
	return &models.Department{ID: 1, Name: strings.TrimSpace(name), ParentID: parentID}, nil
}

func (f *fakeSvc) CreateEmployee(ctx context.Context, departmentID int, fullName, position string, hiredAt *time.Time) (*models.Employee, error) {
	return &models.Employee{ID: 1, DepartmentID: departmentID, FullName: fullName, Position: position, HiredAt: hiredAt}, nil
}

func (f *fakeSvc) GetDepartmentTree(ctx context.Context, id int, depth int, includeEmployees bool) (*service.DepartmentTree, error) {
	return &service.DepartmentTree{Department: models.Department{ID: id, Name: "X"}}, nil
}

func (f *fakeSvc) UpdateDepartment(ctx context.Context, id int, in service.UpdateDepartmentInput) (*models.Department, error) {
	return &models.Department{ID: id, Name: "Y"}, nil
}

func (f *fakeSvc) DeleteDepartment(ctx context.Context, id int, mode string, reassignTo *int) error {
	return nil
}

func TestCreateDepartment_EmptyName_Returns400(t *testing.T) {
	h := handlers.NewDepartmentHandler(&fakeSvc{})

	req := httptest.NewRequest(http.MethodPost, "/departments", bytes.NewBufferString(`{"name":"   "}`))
	w := httptest.NewRecorder()

	h.CreateDepartment(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}
