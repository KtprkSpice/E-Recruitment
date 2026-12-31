package routes

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"erec/m/internal/handler"
	"erec/m/internal/repository"
	"erec/m/internal/service"

	"github.com/go-chi/chi/v5"
)

// NewRouter mendaftarkan semua route HTTP aplikasi.
func NewRouter(db *sql.DB) http.Handler {
	r := chi.NewRouter()

	// Route umum untuk mengecek apakah API hidup.
	r.Get("/health", healthHandler)

	// Setup dependency chain: repository -> service -> handler
	roleRepo := repository.NewRoleRepository(db)
	roleSvc := service.NewRoleService(roleRepo)
	roleHandler := handler.NewRoleHandler(roleSvc)
	userRoleRepo := repository.NewUserRoleRepository(db)
	userRoleSvc := service.NewUserRoleService(userRoleRepo)
	userRoleHandler := handler.NewUserRoleHandler(userRoleSvc)
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)
	// Department routes
	departmentRepo := repository.NewDepartmentRepository(db)
	departmentSvc := service.NewDepartmentService(departmentRepo)
	departmentHandler := handler.NewDepartmentHandler(departmentSvc)
	// Position Routes
	positionRepo := repository.NewPositionRepository(db)
	positionSvc := service.NewPositionService(positionRepo)
	positionHander := handler.NewPositionHander(positionSvc)
	// Employee Routes
	employeeRepo := repository.NewEmployeeRepository(db)
	employeeSvc := service.NewEmployeeService(employeeRepo)
	employeeHandler := handler.NewEmployeeHandler(employeeSvc)
	// Candidates routes
	caniddateRepo := repository.NewCandidateRepository(db)
	candidateSvc := service.NewCandidateService(caniddateRepo)
	candidateHandler := handler.NewCandidateHandler(candidateSvc)


	// Route fitur dikelompokkan di bawah /api/v1.
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/roles", func(r chi.Router) {
			r.Post("/", roleHandler.Create)
		})

		r.Route("/users", func(r chi.Router) {
			r.Post("/", userHandler.Create)
		})

		r.Route("/departments", func(r chi.Router) {
			r.Post("/create", departmentHandler.Create)
			r.Get("/{id}", departmentHandler.GetByID)
			r.Put("/{id}/update", departmentHandler.UpdateDepartment)
			r.Delete("/{id}/delete", departmentHandler.Delete)
		})

		r.Route("/users/{userID}/roles", func(r chi.Router) {
			r.Post("/", userRoleHandler.Create)
			r.Get("/", userRoleHandler.ListByUserID)
		})

		r.Route("/user-roles/{userRoleID}", func(r chi.Router) {
			r.Put("/", userRoleHandler.UpdateRole)
			r.Delete("/", userRoleHandler.Delete)
		})

		r.Route("/positions", func(r chi.Router) {
			r.Post("/create", positionHander.Create)
			r.Get("/{id}", positionHander.GetByID)
			r.Put("/{id}/update", positionHander.UpdatePosition)
			r.Delete("/{id}/delete", positionHander.Delete)
		})

		r.Route("/employee",func(r chi.Router) {
			r.Post("/create", employeeHandler.Create)
			r.Get("/{id}", employeeHandler.GetByID)
			r.Put("/{id}", employeeHandler.UpdateEmployee)
			r.Delete("/{id}", employeeHandler.Delete)
		})

		r.Route("/candidate", func(r chi.Router) {
			r.Post("/create", candidateHandler.Create)
			r.Get("/{id}", candidateHandler.GetByID)
			r.Put("/{id}", candidateHandler.UpdateCandidate)
			r.Delete("/{id}", candidateHandler.Delete)
		})

	})

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		log.Printf("gagal menulis respons health: %v", err)
	}
}
