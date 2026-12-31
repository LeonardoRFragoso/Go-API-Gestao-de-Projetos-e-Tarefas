package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/taskmanager/backend/internal/handler"
	"github.com/taskmanager/backend/internal/middleware"
	"github.com/taskmanager/backend/internal/service"
)

type Router struct {
	engine              *gin.Engine
	authHandler         *handler.AuthHandler
	userHandler         *handler.UserHandler
	projectHandler      *handler.ProjectHandler
	boardHandler        *handler.BoardHandler
	listHandler         *handler.ListHandler
	taskHandler         *handler.TaskHandler
	commentHandler      *handler.CommentHandler
	labelHandler        *handler.LabelHandler
	statsHandler        *handler.StatsHandler
	teamHandler         *handler.TeamHandler
	notificationHandler *handler.NotificationHandler
	authService         service.AuthService
	corsOrigins         string
	registrationOpen    bool
}

func New(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	projectHandler *handler.ProjectHandler,
	boardHandler *handler.BoardHandler,
	listHandler *handler.ListHandler,
	taskHandler *handler.TaskHandler,
	commentHandler *handler.CommentHandler,
	labelHandler *handler.LabelHandler,
	statsHandler *handler.StatsHandler,
	teamHandler *handler.TeamHandler,
	notificationHandler *handler.NotificationHandler,
	authService service.AuthService,
	corsOrigins string,
	registrationOpen bool,
) *Router {
	return &Router{
		engine:              gin.Default(),
		authHandler:         authHandler,
		userHandler:         userHandler,
		projectHandler:      projectHandler,
		boardHandler:        boardHandler,
		listHandler:         listHandler,
		taskHandler:         taskHandler,
		commentHandler:      commentHandler,
		labelHandler:        labelHandler,
		statsHandler:        statsHandler,
		teamHandler:         teamHandler,
		notificationHandler: notificationHandler,
		authService:         authService,
		corsOrigins:         corsOrigins,
		registrationOpen:    registrationOpen,
	}
}

func (r *Router) Setup() *gin.Engine {
	r.engine.Use(middleware.CORSMiddleware(r.corsOrigins))

	api := r.engine.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", middleware.RegistrationGate(r.registrationOpen), r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)
			auth.POST("/forgot-password", middleware.RateLimitMiddleware(5, 15*time.Minute), r.authHandler.ForgotPassword)
			auth.POST("/reset-password", middleware.RateLimitMiddleware(10, 15*time.Minute), r.authHandler.ResetPassword)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(r.authService))
		{
			protected.POST("/auth/logout", r.authHandler.Logout)
			protected.GET("/auth/me", r.authHandler.Me)

			users := protected.Group("/users")
			{
				users.GET("", r.userHandler.List)
				users.GET("/:id", r.userHandler.GetByID)
				users.PUT("/me", r.userHandler.Update)
				users.PUT("/me/password", r.userHandler.UpdatePassword)
			}

			projects := protected.Group("/projects")
			{
				projects.POST("", r.projectHandler.Create)
				projects.GET("", r.projectHandler.List)
				projects.GET("/:id", r.projectHandler.GetByID)
				projects.PUT("/:id", r.projectHandler.Update)
				projects.DELETE("/:id", r.projectHandler.Delete)
				projects.GET("/:id/members", r.projectHandler.GetMembers)
				projects.POST("/:id/members", r.projectHandler.AddMember)
				projects.DELETE("/:id/members/:memberId", r.projectHandler.RemoveMember)
				projects.GET("/:id/boards", r.boardHandler.ListByProject)
				projects.GET("/:id/tasks/search", r.taskHandler.Search)
			}

			boards := protected.Group("/boards")
			{
				boards.POST("", r.boardHandler.Create)
				boards.GET("/:id", r.boardHandler.GetByID)
				boards.PUT("/:id", r.boardHandler.Update)
				boards.DELETE("/:id", r.boardHandler.Delete)
				boards.PUT("/:id/lists/reorder", r.listHandler.Reorder)
				boards.GET("/:id/labels", r.labelHandler.ListByBoard)
			}

			lists := protected.Group("/lists")
			{
				lists.POST("", r.listHandler.Create)
				lists.GET("/:id", r.listHandler.GetByID)
				lists.PUT("/:id", r.listHandler.Update)
				lists.DELETE("/:id", r.listHandler.Delete)
				lists.PUT("/:id/tasks/reorder", r.taskHandler.Reorder)
			}

			tasks := protected.Group("/tasks")
			{
				tasks.POST("", r.taskHandler.Create)
				tasks.GET("/:id", r.taskHandler.GetByID)
				tasks.GET("/:id/subtasks", r.taskHandler.ListSubtasks)
				tasks.PUT("/:id", r.taskHandler.Update)
				tasks.DELETE("/:id", r.taskHandler.Delete)
				tasks.PUT("/:id/move", r.taskHandler.Move)
				tasks.POST("/:id/assignees", r.taskHandler.AddAssignee)
				tasks.DELETE("/:id/assignees/:userId", r.taskHandler.RemoveAssignee)
				tasks.POST("/:id/labels", r.taskHandler.AddLabel)
				tasks.DELETE("/:id/labels/:labelId", r.taskHandler.RemoveLabel)
				tasks.GET("/:id/comments", r.commentHandler.ListByTask)
			}

			comments := protected.Group("/comments")
			{
				comments.POST("", r.commentHandler.Create)
				comments.GET("/:id", r.commentHandler.GetByID)
				comments.PUT("/:id", r.commentHandler.Update)
				comments.DELETE("/:id", r.commentHandler.Delete)
			}

			labels := protected.Group("/labels")
			{
				labels.POST("", r.labelHandler.Create)
				labels.GET("/:id", r.labelHandler.GetByID)
				labels.PUT("/:id", r.labelHandler.Update)
				labels.DELETE("/:id", r.labelHandler.Delete)
			}

			stats := protected.Group("/stats")
			{
				stats.GET("/dashboard", r.statsHandler.GetDashboardStats)
				stats.GET("/tasks", r.statsHandler.GetTaskStats)
				stats.GET("/weekly", r.statsHandler.GetWeeklyProgress)
			}

			teams := protected.Group("/teams")
			{
				teams.POST("", r.teamHandler.Create)
				teams.GET("", r.teamHandler.List)
				teams.GET("/:id", r.teamHandler.GetByID)
				teams.PUT("/:id", r.teamHandler.Update)
				teams.DELETE("/:id", r.teamHandler.Delete)
				teams.GET("/:id/members", r.teamHandler.GetMembers)
				teams.POST("/:id/members", r.teamHandler.AddMember)
				teams.PUT("/:id/members/:memberId", r.teamHandler.UpdateMemberRole)
				teams.DELETE("/:id/members/:memberId", r.teamHandler.RemoveMember)
				teams.GET("/:id/projects", r.teamHandler.GetProjects)
				teams.POST("/:id/projects", r.teamHandler.AddProject)
				teams.DELETE("/:id/projects/:projectId", r.teamHandler.RemoveProject)
			}

			notifications := protected.Group("/notifications")
			{
				notifications.GET("", r.notificationHandler.List)
				notifications.GET("/count", r.notificationHandler.GetUnreadCount)
				notifications.PUT("/:id/read", r.notificationHandler.MarkAsRead)
				notifications.PUT("/read-all", r.notificationHandler.MarkAllAsRead)
				notifications.DELETE("/:id", r.notificationHandler.Delete)
				notifications.DELETE("", r.notificationHandler.DeleteAll)
			}
		}
	}

	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r.engine
}
