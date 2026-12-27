package main

import (
	"bufio"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"training-scheduler/internal/database"
	"training-scheduler/internal/handlers"
	"training-scheduler/internal/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Embed the contents of frontend/dist in the binary
// Note: frontend/dist must be copied to backend/dist before running
//go:embed dist/*
var frontendFS embed.FS

func loadEnv() {
	file, err := os.Open(".env")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}

func main() {
	// Load environment variables (.env)
	loadEnv()

	// 1. Connect to the database (SQLite)
	db, err := gorm.Open(sqlite.Open(database.GetDatabasePath()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// 2. Run the migration
	err = db.AutoMigrate(&models.User{}, &models.Menu{}, &models.Plan{}, &models.Report{}, &models.Progress{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// 3. Initial insert/sync of the master data, or demo mode initialization
	isDemoMode := os.Getenv("DEMO_MODE") != "false"
	if isDemoMode {
		log.Println("Demo mode is ENABLED. Seeding demo data...")
		if err := database.SeedDemoData(db); err != nil {
			log.Fatalf("failed to seed demo data: %v", err)
		}
		// Start the goroutine that watches for the automatic reset every 30 minutes
		go func() {
			ticker := time.NewTicker(30 * time.Minute)
			for range ticker.C {
				log.Println("Checking database drift for demo reset...")
				if database.HasDemoDrift(db) {
					log.Println("Drift detected. Resetting database to initial demo state...")
					if err := database.SeedDemoData(db); err != nil {
						log.Printf("error during demo reset: %v\n", err)
					}
				} else {
					log.Println("No drift detected in demo database.")
				}
			}
		}()
	} else {
		if err := database.SeedMenus(db); err != nil {
			log.Fatalf("failed to seed menus: %v", err)
		}
	}

	// 4. Initialize the Gin router
	r := gin.Default()

	// 5. Set up CORS (for the development environment)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "X-User-Id", "X-Admin-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Instantiate the handlers
	menusHandler := &handlers.MenusHandler{DB: db}
	usersHandler := &handlers.UsersHandler{DB: db}
	plansHandler := &handlers.PlansHandler{DB: db}
	reportsHandler := &handlers.ReportsHandler{DB: db}
	overviewHandler := &handlers.OverviewHandler{DB: db}
	adminHandler := &handlers.AdminHandler{DB: db}

	// 6. Register the routes
	// Group the API
	api := r.Group("/api")
	{
		api.GET("/menus", menusHandler.GetMenus)
		api.POST("/menus/select", menusHandler.SaveSelection)

		api.GET("/users", usersHandler.GetUsers)
		api.POST("/users", usersHandler.CreateUser)
		api.DELETE("/users/:id", usersHandler.DeleteUser)

		api.GET("/plans", plansHandler.GetPlans)
		api.POST("/plans/:id", plansHandler.UpdatePlan)

		api.GET("/reports", reportsHandler.GetReports)
		api.POST("/reports", reportsHandler.SaveReport)

		api.GET("/overview", overviewHandler.GetOverview)
		api.POST("/overview", overviewHandler.UpdateOverview)

		// Routes for administrators
		api.POST("/admin/login", adminHandler.Login)
		admin := api.Group("/admin")
		admin.Use(handlers.AdminAuthMiddleware())
		{
			admin.GET("/menus", adminHandler.GetMenus)
			admin.POST("/menus", adminHandler.CreateMenu)
			admin.PUT("/menus/:id", adminHandler.UpdateMenu)
			admin.DELETE("/menus/:id", adminHandler.DeleteMenu)
		}
	}

	// 7. Set up static files and SPA routing
	// Take the "dist" directory out of the embedded FS as the root
	publicFS, _ := fs.Sub(frontendFS, "dist")
	staticServer := http.FileServer(http.FS(publicFS))

	// Route requests other than the API to the frontend
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// If a request starting with /api gets here, return a plain 404
		if strings.HasPrefix(path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API route not found"})
			return
		}

		// Check whether the static file (js, css, png, etc.) exists
		_, err := publicFS.Open(strings.TrimPrefix(path, "/"))
		if err == nil {
			// Return the file if it exists
			staticServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		// If the file does not exist, or for access to the root, return index.html (for Vue Router)
		indexData, _ := frontendFS.ReadFile("dist/index.html")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexData)
	})

	// Start the server on port 5000
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	log.Printf("Server starting on :%s (Serving API and Frontend)...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
