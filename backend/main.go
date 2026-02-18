package main

import (
	"log"
	"net/http"
	"os"

	"backend/config"
	"backend/handlers"
	"backend/middleware"
	"backend/repositories"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/time/rate"

	_ "backend/docs" // Import generated docs
)

// @title Warehouse Management API
// @version 1.0
// @description API untuk sistem manajemen gudang (inventory management system)
// @description
// @description Features:
// @description - Authentication & User Management
// @description - Master Barang (Items)
// @description - Stock Management
// @description - Purchase Transactions (Pembelian)
// @description - Sales Transactions (Penjualan)
// @description - Reports & History

// @contact.name API Support
// @contact.email admin@warehouse.com

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	godotenv.Load()

	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	userRepo := repositories.NewUserRepository(db)
	barangRepo := repositories.NewBarangRepository(db)
	stokRepo := repositories.NewStokRepository(db)
	pembelianRepo := repositories.NewPembelianRepository(db)
	penjualanRepo := repositories.NewPenjualanRepository(db)

	authHandler := handlers.NewAuthHandler(userRepo)
	barangHandler := handlers.NewBarangHandler(barangRepo, stokRepo)
	stokHandler := handlers.NewStokHandler(stokRepo)
	pembelianHandler := handlers.NewPembelianHandler(pembelianRepo, barangRepo, stokRepo)
	penjualanHandler := handlers.NewPenjualanHandler(penjualanRepo, barangRepo, stokRepo)
	laporanHandler := handlers.NewLaporanHandler(stokRepo, penjualanRepo, pembelianRepo)
	historyHandler := handlers.NewHistoryHandler(stokRepo)
	userHandler := handlers.NewUserHandler(userRepo)

	r := chi.NewRouter()

	// Rate limiter: 100 requests per second with burst of 200
	rateLimiter := middleware.NewRateLimiter(rate.Limit(100), 200)
	r.Use(rateLimiter.Middleware)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Swagger documentation
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// Public routes
	r.Post("/api/login", authHandler.Login)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		r.Route("/api/barang", func(r chi.Router) {
			r.Get("/", barangHandler.GetAll)
			r.Get("/{id}", barangHandler.GetByID)
			r.Get("/stok", barangHandler.GetStok)

			// Admin only routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAdmin)
				r.Post("/", barangHandler.Create)
				r.Put("/{id}", barangHandler.Update)
				r.Delete("/{id}", barangHandler.Delete)
			})
		})

		r.Route("/api/stok", func(r chi.Router) {
			r.Get("/", stokHandler.GetAll)
			r.Get("/{barang_id}", stokHandler.GetByBarangID)
		})

		r.Route("/api/history-stok", func(r chi.Router) {
			r.Get("/", historyHandler.GetAll)
			r.Get("/{barang_id}", historyHandler.GetByBarang)
		})

		r.Route("/api/users", func(r chi.Router) {
			// Admin only - user management
			r.Use(middleware.RequireAdmin)
			r.Get("/", userHandler.GetAll)
			r.Get("/{id}", userHandler.GetByID)
			r.Post("/", userHandler.Create)
			r.Put("/{id}", userHandler.Update)
			r.Delete("/{id}", userHandler.Delete)
		})

		r.Route("/api/pembelian", func(r chi.Router) {
			r.Post("/", pembelianHandler.Create)
			r.Get("/", pembelianHandler.GetAll)
			r.Get("/{id}", pembelianHandler.GetByID)

			// Admin only routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAdmin)
				r.Put("/{id}", pembelianHandler.Update)
				r.Delete("/{id}", pembelianHandler.Delete)
			})
		})

		r.Route("/api/penjualan", func(r chi.Router) {
			r.Post("/", penjualanHandler.Create)
			r.Get("/", penjualanHandler.GetAll)
			r.Get("/{id}", penjualanHandler.GetByID)

			// Admin only routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAdmin)
				r.Put("/{id}", penjualanHandler.Update)
				r.Delete("/{id}", penjualanHandler.Delete)
			})
		})

		r.Route("/api/laporan", func(r chi.Router) {
			r.Get("/stok", laporanHandler.GetLaporanStok)
			r.Get("/penjualan", laporanHandler.GetLaporanPenjualan)
			r.Get("/pembelian", laporanHandler.GetLaporanPembelian)
		})
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
