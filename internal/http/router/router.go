package router

import (
	"net/http"
	"strconv"
	"strings"

	"org-structure-api/internal/http/handlers"
)

type Router struct {
	dept *handlers.DepartmentHandler
}

func New(dept *handlers.DepartmentHandler) *Router {
	return &Router{dept: dept}
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	if r.Method == http.MethodPost && path == "departments" {
		rt.dept.CreateDepartment(w, r)
		return
	}

	if len(parts) == 2 && parts[0] == "departments" {
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			handlers.WriteBadPath(w)
			return
		}

		switch r.Method {
		case http.MethodGet:
			rt.dept.GetDepartment(w, r, id)
			return
		case http.MethodPatch:
			rt.dept.UpdateDepartment(w, r, id)
			return
		case http.MethodDelete:
			rt.dept.DeleteDepartment(w, r, id)
			return
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	}

	if len(parts) == 3 && parts[0] == "departments" && parts[2] == "employees" {
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			handlers.WriteBadPath(w)
			return
		}
		if r.Method == http.MethodPost {
			rt.dept.CreateEmployee(w, r, id)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.WriteHeader(http.StatusNotFound)
}
