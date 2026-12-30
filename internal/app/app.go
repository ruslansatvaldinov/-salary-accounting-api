package app

import (
	"database/sql"
	"finalProject/internal/config"
	"finalProject/internal/database"
	"finalProject/internal/handlers"
	"finalProject/internal/middleware"
	"finalProject/internal/repository"
	"finalProject/internal/routes"
	"finalProject/internal/services"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

// Setup connects application layers and returns configured Fiber app.
func Setup(db *sql.DB, log *slog.Logger, cfg *config.Config) *fiber.App {
	database.ConnectRedis(cfg.Redis)

	departmentRepo := repository.NewDepartmentRepository(db)
	employeeRepo := repository.NewEmployeeRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	employeeProjectRepo := repository.NewEmployeeProjectRepository(db)
	accrualRepo := repository.NewAccrualRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	userRepo := repository.NewUserRepository(db)

	departmentSvc := services.NewDepartmentService(departmentRepo)
	employeeSvc := services.NewEmployeeService(employeeRepo, departmentRepo)
	projectSvc := services.NewProjectService(projectRepo)
	employeeProjectSvc := services.NewEmployeeProjectService(employeeProjectRepo, employeeRepo, projectRepo)
	accrualSvc := services.NewAccrualService(accrualRepo, employeeRepo)
	paymentSvc := services.NewPaymentService(paymentRepo, employeeRepo)
	authSvc := services.NewAuthService(userRepo)

	departmentHdl := handlers.NewDepartmentHandler(departmentSvc)
	employeeHdl := handlers.NewEmployeeHandler(employeeSvc)
	projectHdl := handlers.NewProjectHandler(projectSvc)
	employeeProjectHdl := handlers.NewEmployeeProjectHandler(employeeProjectSvc)
	accrualHdl := handlers.NewAccrualHandler(accrualSvc)
	paymentHdl := handlers.NewPaymentHandler(paymentSvc)
	authHdl := handlers.NewAuthHandler(authSvc)

	app := fiber.New()
	app.Use(middleware.Logger(log))

	api := app.Group("/api/v1")
	routes.AuthRoutes(api, authHdl)
	routes.WebSocketRoutes(api)

	protected := api.Group("/", middleware.JWTProtected(authSvc))
	routes.DepartmentRoutes(protected, departmentHdl)
	routes.EmployeeRoutes(protected, employeeHdl)
	routes.ProjectRoutes(protected, projectHdl)
	routes.EmployeeProjectRoutes(protected, employeeProjectHdl)
	routes.AccrualRoutes(protected, accrualHdl)
	routes.PaymentRoutes(protected, paymentHdl)

	return app
}
