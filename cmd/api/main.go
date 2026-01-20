package main

import (
  "context"
  "log"
  "net/http"
  "os"
  "os/signal"
  "syscall"
  "time"

  "github.com/Awerito/gofast/internal/config"
  "github.com/Awerito/gofast/internal/database"
  "github.com/Awerito/gofast/internal/handlers"
  "github.com/Awerito/gofast/internal/middleware"
  "github.com/Awerito/gofast/internal/repository"
  "github.com/gin-gonic/gin"

  _ "github.com/Awerito/gofast/docs"
  swaggerFiles "github.com/swaggo/files"
  ginSwagger "github.com/swaggo/gin-swagger"
)

// @title GoFast API
// @version v1.0.0
// @description A Go API template with authentication and scopes, inspired by FastAPI
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:8080
// @BasePath /
// @securitydefinitions.oauth2.password OAuth2Password
// @tokenUrl /token
// @scope.admin Complete access to the API
// @scope.user.me The current user
// @scope.user.all All users
// @scope.user.create Create a new user
// @scope.user.update Update a user
// @scope.user.delete Delete a user
func main() {
  // Load configuration
  if err := config.Load(); err != nil {
    log.Fatalf("Failed to load config: %v", err)
  }

  // Set Gin mode based on environment
  if config.IsDev() {
    gin.SetMode(gin.DebugMode)
    log.Println("Running in development mode")
  } else {
    gin.SetMode(gin.ReleaseMode)
  }

  // Connect to MongoDB
  if err := database.Connect(); err != nil {
    log.Fatalf("Failed to connect to MongoDB: %v", err)
  }

  // Create admin user if no users exist
  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  if err := repository.CreateAdminUser(ctx); err != nil {
    log.Printf("Warning: Failed to create admin user: %v", err)
  } else {
    count, _ := repository.UserCount(ctx)
    if count == 1 {
      log.Println("Created default admin user (username: admin, password: admin)")
    }
  }
  cancel()

  // Setup router
  router := setupRouter()

  // Create server
  srv := &http.Server{
    Addr:    ":" + config.C.ServerPort,
    Handler: router,
  }

  // Start server in goroutine
  go func() {
    log.Printf("Server starting on http://localhost:%s", config.C.ServerPort)
    log.Printf("Swagger UI available at http://localhost:%s/docs/index.html", config.C.ServerPort)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
      log.Fatalf("Server error: %v", err)
    }
  }()

  // Wait for interrupt signal
  quit := make(chan os.Signal, 1)
  signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
  <-quit
  log.Println("Shutting down server...")

  // Graceful shutdown with timeout
  ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()

  if err := srv.Shutdown(ctx); err != nil {
    log.Printf("Server forced to shutdown: %v", err)
  }

  if err := database.Disconnect(); err != nil {
    log.Printf("Error disconnecting from MongoDB: %v", err)
  }

  log.Println("Server exited")
}

func setupRouter() *gin.Engine {
  router := gin.Default()

  // Global middleware
  router.Use(middleware.CORS())

  // Public routes
  router.GET("/", handlers.Healthcheck)
  router.POST("/token", handlers.Login)

  // Swagger
  router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

  // Protected routes
  auth := router.Group("/")
  auth.Use(middleware.AuthRequired())
  {
    // User management
    auth.POST("/user/", middleware.RequireScopes("user.create"), handlers.CreateUser)
    auth.GET("/user/:name", middleware.RequireScopes("user.me"), handlers.GetUser)
    auth.PUT("/user/:name", middleware.RequireScopes("user.update"), handlers.UpdateUser)
    auth.DELETE("/user/:name", middleware.RequireScopes("user.delete"), handlers.DeleteUser)
    auth.GET("/users/", middleware.RequireScopes("user.all"), handlers.ListUsers)
  }

  return router
}
