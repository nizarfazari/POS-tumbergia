package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"be-pos/config"
	"be-pos/internal/database"
	"be-pos/internal/models"
	"be-pos/internal/routes"
	"be-pos/internal/seeder"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// Setup context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to database
	if err := database.Connect(ctx, cfg); err != nil {
		fmt.Printf("Database connection failed: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// Auto-migrate models
	migrateCtx, migrateCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer migrateCancel()

	if err := database.Migrate(
		migrateCtx,
		&models.User{},
		&models.Category{},
		&models.MenuItem{},
		&models.Table{},
		&models.Transaction{},
		&models.TransactionItem{},
		&models.CashRecord{},
		&models.Setting{},
	); err != nil {
		fmt.Printf("Migration failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Database migrated successfully")

	// Seed default data
	seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer seedCancel()
	if err := seeder.SeedAll(seedCtx); err != nil {
		fmt.Printf("Seeding failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Database seeded successfully")

	// Backfill: set empty status on existing transactions to "completed" (pre-migration data)
	backfillCtx, backfillCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer backfillCancel()
	if err := database.DB.WithContext(backfillCtx).Model(&models.Transaction{}).Where("status = ?", "").Update("status", "completed").Error; err != nil {
		fmt.Printf("Warning: failed to backfill transaction statuses: %v\n", err)
	}

	// Setup Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// Routes
	routes.Setup(router, cfg)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Start server
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		fmt.Printf("Server starting on port %s\n", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}
	fmt.Println("Server exited gracefully")
}
