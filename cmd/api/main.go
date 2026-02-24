package main

import (
	"log"
	"net/http"
	"time"

	"org-structure-api/internal/config"
	"org-structure-api/internal/db"
	"org-structure-api/internal/http/handlers"
	"org-structure-api/internal/http/middleware"
	"org-structure-api/internal/http/router"
	"org-structure-api/internal/repository"
	"org-structure-api/internal/service"
)

func main() {
	cfg := config.FromEnv()

	gdb, err := db.Open(cfg.PostgresDSN)
	if err != nil {
		log.Fatal(err)
	}

	deptRepo := repository.NewDepartmentRepo(gdb)
	empRepo := repository.NewEmployeeRepo(gdb)

	svc := service.NewDepartmentService(gdb, deptRepo, empRepo)
	deptHandler := handlers.NewDepartmentHandler(svc)

	rt := router.New(deptHandler)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           middleware.Logging(rt),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", cfg.HTTPAddr)
	log.Fatal(srv.ListenAndServe())
}
