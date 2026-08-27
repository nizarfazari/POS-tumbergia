package main

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"os"
	"time"

	"be-pos/config"
	"be-pos/pkg/database"
	"be-pos/pkg/models"
	"be-pos/pkg/routes"
	"be-pos/pkg/seeder"

	"github.com/gin-gonic/gin"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := database.Connect(ctx, cfg); err != nil {
		fmt.Printf("Database connection failed: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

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

	seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer seedCancel()
	if err := seeder.SeedAll(seedCtx); err != nil {
		fmt.Printf("Seeding failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Database seeded successfully")

	backfillCtx, backfillCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer backfillCancel()
	if err := database.DB.WithContext(backfillCtx).Model(&models.Transaction{}).Where("status = ?", "").Update("status", "completed").Error; err != nil {
		fmt.Printf("Warning: failed to backfill transaction statuses: %v\n", err)
	}

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	routes.Setup(router, cfg)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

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

	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "POS Tumbergia",
		Width:  1280,
		Height: 800,
		MinWidth:  1024,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnDomReady: app.domReady,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}
	fmt.Println("Server exited gracefully")
}
