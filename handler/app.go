package handler

import (
	"final_project_3/infrastructure/config"
	"final_project_3/infrastructure/database"
	"final_project_3/pkg/middlewares"
	"final_project_3/repository/category_repository/category_repo"
	"final_project_3/repository/task_repository/task_repo"
	"final_project_3/repository/user_repository/user_repo"
	"final_project_3/service"

	"github.com/gin-gonic/gin"
	// Swagger imports
	docs "final_project_3/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func StartApp() {
	config.LoadAppConfig()
	db := database.GetDatabaseInstance()
	database.SeedAdmin(db)

	//Dependency Injection
	userRepo := user_repo.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	userHandler := NewUserHandler(userService)

	categoryRepo := category_repo.NewCategoryRepo(db)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := NewCategoryHandler(categoryService)

	taskRepo := task_repo.NewTaskRepo(db)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := NewTaskHandler(taskService)

	authorizationService := middlewares.NewAuthorizationService(taskRepo)

	// Swagger info
	docs.SwaggerInfo.Title = "Kanban Board API"
	docs.SwaggerInfo.Description = "REST API untuk manajemen tugas (Kanban) dengan autentikasi JWT dan otorisasi role."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	route := gin.Default()

	// Swagger UI endpoint
	route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	userRoute := route.Group("/users")
	{
		userRoute.POST("/register", userHandler.CreateUser)
		userRoute.POST("/login", userHandler.Login)

		userRoute.Use(middlewares.Authentication())
		{
			userRoute.PUT("/update-account", userHandler.UpdateUser)
			userRoute.DELETE("/delete-account", userHandler.DeleteUser)
		}
	}

	categoriesRoute := route.Group("/categories")
	{
		categoriesRoute.Use(middlewares.Authentication())
		{
			categoriesRoute.GET("/", categoryHandler.GetCategories)

			categoriesRoute.Use(middlewares.AdminAuthorization())
			categoriesRoute.POST("/", categoryHandler.CreateCategory)
			categoriesRoute.PATCH("/:categoryId", categoryHandler.UpdateCategory)
			categoriesRoute.DELETE("/:categoryId", categoryHandler.DeleteCategory)
		}
	}

	taskRoute := route.Group("/tasks")
	{
		taskRoute.Use(middlewares.Authentication())
		{
			taskRoute.GET("/", taskHandler.GetTasks)
			taskRoute.POST("/", taskHandler.CreateTask)
			taskRoute.Use(authorizationService.TaskUpdateAuthorization())
			taskRoute.PATCH("/update-status/:taskId", taskHandler.UpdateTaskStatus)
			taskRoute.PATCH("/update-category/:taskId", taskHandler.UpdateTaskCategory)
			taskRoute.PUT("/:taskId", taskHandler.UpdateTask)
			taskRoute.DELETE("/:taskId", taskHandler.DeleteTask)
		}
	}

	route.Run(":" + config.GetAppConfig().Port)
}
