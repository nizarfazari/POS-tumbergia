package routes

import (
	"be-pos/config"
	"be-pos/pkg/handlers"
	"be-pos/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// Setup configures all API routes.
func Setup(router *gin.Engine, cfg *config.Config) {
	// Global middleware
	router.Use(middleware.CORSMiddleware())

	// Serve uploaded images statically
	router.Static("/uploads", cfg.UploadPath)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg)
	menuHandler := handlers.NewMenuHandler(cfg)
	categoryHandler := handlers.NewCategoryHandler()
	transactionHandler := handlers.NewTransactionHandler()
	reportHandler := handlers.NewReportHandler()
	dailyReportHandler := handlers.NewDailyReportHandler()
	tableHandler := handlers.NewTableHandler()
	cashHandler := handlers.NewCashHandler()
	settingHandler := handlers.NewSettingHandler()
	printerHandler := handlers.NewPrinterHandler()

	// Public routes
	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Auth
		protected.GET("/auth/me", authHandler.Me)

		// Menu
		protected.GET("/menu", menuHandler.GetAll)
		protected.GET("/menu/:id", menuHandler.GetByID)
		protected.POST("/menu", menuHandler.Create)
		protected.PUT("/menu/:id", menuHandler.Update)
		protected.DELETE("/menu/:id", menuHandler.Delete)

		// Categories
		protected.GET("/categories", categoryHandler.GetAll)
		protected.POST("/categories", categoryHandler.Create)
		protected.PUT("/categories/:id", categoryHandler.Update)
		protected.DELETE("/categories/:id", categoryHandler.Delete)

		// Transactions / Orders
		protected.GET("/transactions", transactionHandler.GetAll)
		protected.GET("/transactions/today", transactionHandler.GetToday)
		protected.GET("/transactions/:id", transactionHandler.GetByID)
		protected.POST("/transactions", transactionHandler.Create)
		protected.PUT("/transactions/:id/status", transactionHandler.UpdateStatus)

		// Reports
		protected.GET("/reports/dashboard", reportHandler.DashboardStats)
		protected.GET("/reports/sales", reportHandler.TodaySales)
		protected.GET("/reports/best-sellers", reportHandler.BestSellers)
		protected.GET("/reports/payment-breakdown", reportHandler.PaymentBreakdown)
		protected.GET("/reports/daily", dailyReportHandler.GetDailyReport)

		// Tables
		protected.GET("/tables", tableHandler.GetAll)
		protected.GET("/tables/:id", tableHandler.GetByID)
		protected.POST("/tables", tableHandler.Create)
		protected.PUT("/tables/:id", tableHandler.Update)
		protected.DELETE("/tables/:id", tableHandler.Delete)

		// Cash
		protected.GET("/cash/today", cashHandler.GetToday)
		protected.POST("/cash/opening", cashHandler.SetOpeningCash)
		protected.POST("/cash/actual", cashHandler.SetActualCash)
		protected.POST("/cash/closing", cashHandler.CloseDay)
		protected.POST("/cash/expense", cashHandler.AddExpense)

		// Settings
		protected.GET("/settings", settingHandler.GetAll)
		protected.GET("/settings/:key", settingHandler.GetByKey)
		protected.POST("/settings", settingHandler.Upsert)
		protected.DELETE("/settings/:key", settingHandler.Delete)

		// Printer
		protected.POST("/print/receipt", printerHandler.PrintReceipt)
		protected.GET("/print/ports", printerHandler.ListPorts)
		protected.POST("/print/test", printerHandler.TestPrint)
	}
}
