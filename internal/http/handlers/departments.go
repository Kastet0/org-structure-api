package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"org-structure-api/internal/http/dto"
	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
)

type DepartmentService interface {
	CreateDepartment(ctx context.Context, name string, parentID *int) (*models.Department, error)
	CreateEmployee(ctx context.Context, departmentID int, fullName, position string, hiredAt *time.Time) (*models.Employee, error)
	GetDepartmentTree(ctx context.Context, id int, depth int, includeEmployees bool) (*service.DepartmentTree, error)
	UpdateDepartment(ctx context.Context, id int, in service.UpdateDepartmentInput) (*models.Department, error)
	DeleteDepartment(ctx context.Context, id int, mode string, reassignTo *int) error
}

type DepartmentHandler struct {
	svc DepartmentService
}

func NewDepartmentHandler(svc DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	dept, err := h.svc.CreateDepartment(r.Context(), req.Name, req.ParentID)
	if err != nil {
		mapServiceErr(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, dept)
}

func (h *DepartmentHandler) CreateEmployee(w http.ResponseWriter, r *http.Request, deptID int) {
	var req dto.CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	var hiredAt *time.Time
	if req.HiredAt != nil {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(*req.HiredAt))
		if err != nil {
			WriteErr(w, http.StatusBadRequest, "hired_at must be YYYY-MM-DD")
			return
		}
		hiredAt = &t
	}

	emp, err := h.svc.CreateEmployee(r.Context(), deptID, req.FullName, req.Position, hiredAt)
	if err != nil {
		mapServiceErr(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, emp)
}

func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request, deptID int) {
	depth := 1
	if v := r.URL.Query().Get("depth"); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil {
			WriteErr(w, http.StatusBadRequest, "depth must be int")
			return
		}
		depth = i
	}
	if depth <= 0 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	includeEmployees := true
	if v := r.URL.Query().Get("include_employees"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			WriteErr(w, http.StatusBadRequest, "include_employees must be bool")
			return
		}
		includeEmployees = b
	}

	tree, err := h.svc.GetDepartmentTree(r.Context(), deptID, depth, includeEmployees)
	if err != nil {
		mapServiceErr(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, tree)
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request, deptID int) {

	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		WriteErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	var in service.UpdateDepartmentInput

	if v, ok := raw["name"]; ok {
		s, ok := v.(string)
		if !ok {
			WriteErr(w, http.StatusBadRequest, "name must be string")
			return
		}
		in.Name = &s
	}

	if _, ok := raw["parent_id"]; ok {
		if raw["parent_id"] == nil {
			var nilInt *int = nil
			in.ParentID = &nilInt
		} else {
			f, ok := raw["parent_id"].(float64)
			if !ok {
				WriteErr(w, http.StatusBadRequest, "parent_id must be int|null")
				return
			}
			x := int(f)
			p := &x
			in.ParentID = &p
		}
	}

	updated, err := h.svc.UpdateDepartment(r.Context(), deptID, in)
	if err != nil {
		mapServiceErr(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request, deptID int) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "cascade"
	}

	var reassignTo *int
	if mode == "reassign" {
		v := r.URL.Query().Get("reassign_to_department_id")
		if v == "" {
			WriteErr(w, http.StatusBadRequest, "reassign_to_department_id is required")
			return
		}
		id, err := strconv.Atoi(v)
		if err != nil {
			WriteErr(w, http.StatusBadRequest, "reassign_to_department_id must be int")
			return
		}
		reassignTo = &id
	}

	if err := h.svc.DeleteDepartment(r.Context(), deptID, mode, reassignTo); err != nil {
		mapServiceErr(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func mapServiceErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		WriteErr(w, http.StatusNotFound, "not found")
	case errors.Is(err, service.ErrBadRequest):
		WriteErr(w, http.StatusBadRequest, "bad request")
	case errors.Is(err, service.ErrConflict):
		WriteErr(w, http.StatusConflict, "conflict")
	default:
		WriteErr(w, http.StatusInternalServerError, "internal error")
	}
}
