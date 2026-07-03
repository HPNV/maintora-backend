package main

import (
	"log"
	"os"
	"time"

	"github.com/HPNV/maintora_backend/config"
	"github.com/HPNV/maintora_backend/internal/handler"
	"github.com/HPNV/maintora_backend/internal/middleware"
	"github.com/HPNV/maintora_backend/internal/repository"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/HPNV/maintora_backend/internal/storage"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found or error loading: %v", err)
	}

	log.Println("Starting application...")

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// --- Initialize containers ---

	// Repository container: holds all repository instances
	repos := repository.NewContainer(db)

	// Configuration for JWT
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default_secret_key_change_in_production" // Change in production
	}
	tokenExpiry := time.Hour * 24 * 7 // 7 days
	if v := os.Getenv("TOKEN_EXPIRY_HOURS"); v != "" {
		if h, err := time.ParseDuration(v + "h"); err == nil {
			tokenExpiry = h
		}
	}

	// Service container: holds all service instances
	// Each service has access to the full repository container
	services := service.NewContainer(repos, jwtSecret, tokenExpiry)

	// Set the JWT secret for the auth middleware
	middleware.JWTSecret = []byte(jwtSecret)

	// Supabase Storage for image uploads
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	var uploadHandler *handler.UploadHandler
	if supabaseURL != "" && supabaseKey != "" {
		supaStorage := storage.NewSupabaseStorage(supabaseURL, supabaseKey, "maintora-image")
		uploadHandler = handler.NewUploadHandler(supaStorage)
		log.Println("✅ Supabase Storage configured (bucket: maintora-image)")
	} else {
		log.Println("⚠️  SUPABASE_URL / SUPABASE_SERVICE_ROLE_KEY not set — image upload disabled")
	}

	// Handler container: each handler receives the service container
	// so handlers can access any service they need
	userHandler := handler.NewUserHandler(services)
	assetHandler := handler.NewAssetHandler(services)
	assetCategoryHandler := handler.NewAssetCategoryHandler(services)
	assetLocationHandler := handler.NewAssetLocationHandler(services)
	maintenanceScheduleHandler := handler.NewMaintenanceScheduleHandler(services)
	employeeHandler := handler.NewEmployeeHandler(services)
	workOrderHandler := handler.NewWorkOrderHandler(services)
	checklistResultHandler := handler.NewChecklistResultHandler(services)
	checklistTemplateHandler := handler.NewChecklistTemplateHandler(services)

	// Set up router
	r := gin.Default()

	// CORS configuration — allow frontend dev server
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// User routes
	userGroup := r.Group("/users")
	{
		userGroup.GET("", userHandler.GetUsers)
		userGroup.GET("/:guid", userHandler.GetUser)
		userGroup.POST("", userHandler.CreateUser) // Registration endpoint
		userGroup.PUT("/:guid", userHandler.UpdateUser)
		userGroup.DELETE("/:guid", userHandler.DeleteUser)
		// Login route — no auth required
		userGroup.POST("/login", userHandler.Login)
	}

	// Asset routes — protected by JWT auth
	assetGroup := r.Group("/assets")
	assetGroup.Use(middleware.AuthRequired())
	{
		assetGroup.GET("", assetHandler.GetAssets)
		assetGroup.GET("/:id", assetHandler.GetAsset)
		assetGroup.POST("", assetHandler.CreateAsset)
		assetGroup.PUT("/:id", assetHandler.UpdateAsset)
		assetGroup.DELETE("/:id", assetHandler.DeleteAsset)
	}

	// Asset categories — protected by JWT auth
	categoryGroup := r.Group("/asset-categories")
	categoryGroup.Use(middleware.AuthRequired())
	{
		categoryGroup.GET("", assetCategoryHandler.GetAssetCategories)
		categoryGroup.POST("", assetCategoryHandler.CreateAssetCategory)
	}

	// Asset locations — protected by JWT auth
	locationGroup := r.Group("/asset-locations")
	locationGroup.Use(middleware.AuthRequired())
	{
		locationGroup.GET("", assetLocationHandler.GetAssetLocations)
		locationGroup.POST("", assetLocationHandler.CreateAssetLocation)
	}

	// Employees — protected by JWT auth
	employeeGroup := r.Group("/employees")
	employeeGroup.Use(middleware.AuthRequired())
	{
		employeeGroup.GET("", employeeHandler.GetEmployees)
		employeeGroup.POST("", employeeHandler.CreateEmployee)
	}

	// Work orders — protected by JWT auth
	// Note: PUT routes and /mine must be registered before /:id
	workOrderGroup := r.Group("/work-orders")
	workOrderGroup.Use(middleware.AuthRequired())
	{
		workOrderGroup.PUT("/:id/status", workOrderHandler.UpdateWorkOrderStatus)
		workOrderGroup.PUT("/:id/submit", workOrderHandler.SubmitWorkOrder)
		workOrderGroup.PUT("/:id/verify", workOrderHandler.VerifyWorkOrder)
		workOrderGroup.PUT("/:id/revision", workOrderHandler.RequestRevision)
		workOrderGroup.GET("/mine", workOrderHandler.GetMyWorkOrders)
		workOrderGroup.GET("", workOrderHandler.GetWorkOrders)
		workOrderGroup.GET("/:id", workOrderHandler.GetWorkOrder)
		workOrderGroup.POST("", workOrderHandler.CreateWorkOrder)
		workOrderGroup.GET("/:id/checklist-results", checklistResultHandler.GetChecklistResults)
	}

	// Checklist results — protected by JWT auth
	checklistResultGroup := r.Group("/checklist-results")
	checklistResultGroup.Use(middleware.AuthRequired())
	{
		checklistResultGroup.POST("", checklistResultHandler.CreateChecklistResult)
		checklistResultGroup.PUT("/:id/status", checklistResultHandler.UpdateResultStatus)
	}

	// Checklist templates — protected by JWT auth
	checklistTemplateGroup := r.Group("/checklist-templates")
	checklistTemplateGroup.Use(middleware.AuthRequired())
	{
		checklistTemplateGroup.GET("", checklistTemplateHandler.GetByMaintenanceTemplateID)
		checklistTemplateGroup.POST("", checklistTemplateHandler.Create)
	}

	// Maintenance schedules — protected by JWT auth
	scheduleGroup := r.Group("/assets/:id/schedules")
	scheduleGroup.Use(middleware.AuthRequired())
	{
		scheduleGroup.GET("", maintenanceScheduleHandler.GetMaintenanceSchedules)
		scheduleGroup.POST("", maintenanceScheduleHandler.CreateMaintenanceSchedule)
	}

	// Upload routes — protected by JWT auth
	if uploadHandler != nil {
		uploadGroup := r.Group("/upload")
		uploadGroup.Use(middleware.AuthRequired())
		{
			uploadGroup.POST("/asset-image", uploadHandler.UploadAssetImage)
		}
	}

	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Log server info and routes
	log.Printf("Server is running on :8080")
	printRoutes(r)

	// Start server
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// printRoutes prints all registered routes
func printRoutes(r *gin.Engine) {
	log.Println("Registered routes:")
	for _, route := range r.Routes() {
		if len(route.Method) == 0 {
			continue
		}
		log.Printf("  %-6s %s", route.Method, route.Path)
	}
}
