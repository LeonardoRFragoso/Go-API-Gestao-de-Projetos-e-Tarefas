package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/taskmanager/backend/internal/config"
	"github.com/taskmanager/backend/internal/database"
	"github.com/taskmanager/backend/internal/handler"
	"github.com/taskmanager/backend/internal/mailer"
	"github.com/taskmanager/backend/internal/repository"
	"github.com/taskmanager/backend/internal/router"
	"github.com/taskmanager/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.ValidateProduction(); err != nil {
		log.Fatalf("%v", err)
	}

	gin.SetMode(cfg.Server.GinMode)

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	passwordResetRepo := repository.NewPasswordResetRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	boardRepo := repository.NewBoardRepository(db)
	listRepo := repository.NewListRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	labelRepo := repository.NewLabelRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)

	var emailMailer mailer.Mailer
	if cfg.Mail.ResendAPIKey != "" {
		emailMailer = mailer.NewResendMailer(cfg.Mail.ResendAPIKey, cfg.Mail.From)
	} else {
		log.Println("WARNING: RESEND_API_KEY not set — password reset emails will be written to the log instead of sent")
		emailMailer = &mailer.LogMailer{}
	}

	authService := service.NewAuthService(userRepo, tokenRepo, &cfg.JWT)
	passwordResetService := service.NewPasswordResetService(userRepo, passwordResetRepo, tokenRepo, emailMailer, cfg.Mail.AppBaseURL)
	userService := service.NewUserService(userRepo)
	projectService := service.NewProjectService(projectRepo)
	boardService := service.NewBoardService(boardRepo, listRepo)
	listService := service.NewListService(listRepo)
	taskService := service.NewTaskService(taskRepo)
	commentService := service.NewCommentService(commentRepo)
	labelService := service.NewLabelService(labelRepo)
	notificationService := service.NewNotificationService(notificationRepo)
	teamService := service.NewTeamService(teamRepo, notificationService)

	authHandler := handler.NewAuthHandler(authService, userService, passwordResetService, cfg.Registration.Open)
	userHandler := handler.NewUserHandler(userService)
	projectHandler := handler.NewProjectHandler(projectService)
	boardHandler := handler.NewBoardHandler(boardService, projectService)
	listHandler := handler.NewListHandler(listService, boardService, projectService)
	taskHandler := handler.NewTaskHandler(taskService, listService, boardService, projectService)
	commentHandler := handler.NewCommentHandler(commentService)
	labelHandler := handler.NewLabelHandler(labelService)
	statsHandler := handler.NewStatsHandler(taskRepo, projectService)
	teamHandler := handler.NewTeamHandler(teamService)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	r := router.New(
		authHandler,
		userHandler,
		projectHandler,
		boardHandler,
		listHandler,
		taskHandler,
		commentHandler,
		labelHandler,
		statsHandler,
		teamHandler,
		notificationHandler,
		authService,
		cfg.CORS.Origins,
		cfg.Auth.RegistrationOpen,
	)

	engine := r.Setup()

	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := engine.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
