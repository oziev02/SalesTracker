package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/oziev02/SalesTracker/internal/application/usecase"
	handler "github.com/oziev02/SalesTracker/internal/interfaces/http/handler"
	"github.com/oziev02/SalesTracker/internal/infrastructure/database"
	"github.com/oziev02/SalesTracker/internal/infrastructure/logger"
	"github.com/oziev02/SalesTracker/internal/infrastructure/repository"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default values")
	}

	// Initialize database
	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize logger
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}
	appLogger := logger.NewLogger(logLevel, nil)
	appLogger.Info("Logger initialized with level: %s", logLevel)

	// Run migrations
	if err := database.Migrate(db.DB); err != nil {
		appLogger.Error("Failed to run migrations: %v", err)
		log.Fatalf("Failed to run migrations: %v", err)
	}
	appLogger.Info("Database migrations completed successfully")

	// Initialize repositories (Infrastructure Layer)
	itemRepo := repository.NewItemRepository(db.DB)
	analyticsRepo := repository.NewAnalyticsRepository(db.DB)
	appLogger.Debug("Repositories initialized")

	// Initialize use cases (Application Layer)
	itemUseCase := usecase.NewItemUseCase(itemRepo, appLogger)
	analyticsUseCase := usecase.NewAnalyticsUseCase(analyticsRepo)
	appLogger.Debug("Use cases initialized")

	// Initialize handlers (Interface/Adapter Layer)
	itemHandler := handler.NewItemHandler(itemUseCase, appLogger)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsUseCase, appLogger)
	csvHandler := handler.NewCSVHandler(itemUseCase, appLogger)
	appLogger.Debug("Handlers initialized")

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Item routes
	api.HandleFunc("/items", itemHandler.CreateItem).Methods("POST")
	api.HandleFunc("/items", itemHandler.GetAllItems).Methods("GET")
	api.HandleFunc("/items/{id}", itemHandler.GetItem).Methods("GET")
	api.HandleFunc("/items/{id}", itemHandler.UpdateItem).Methods("PUT")
	api.HandleFunc("/items/{id}", itemHandler.DeleteItem).Methods("DELETE")

	// Analytics routes
	api.HandleFunc("/analytics", analyticsHandler.GetAnalytics).Methods("GET")

	// CSV export
	api.HandleFunc("/items/export/csv", csvHandler.ExportItems).Methods("GET")

	// Serve static files
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/")))

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	appLogger.Info("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		appLogger.Error("Server failed to start: %v", err)
		log.Fatal(err)
	}
}
