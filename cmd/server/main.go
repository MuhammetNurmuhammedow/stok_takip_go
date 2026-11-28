package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stok_takip_go/internal/config"
	"stok_takip_go/internal/database"
	"stok_takip_go/internal/handlers"
	"stok_takip_go/internal/middleware"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	// 1. Connect to MongoDB
	db, err := database.Connect(cfg.MongoURI, cfg.DBName)
	if err != nil {
		log.Fatalf("❌ Failed to connect to MongoDB: %v", err)
	}
	defer db.Disconnect()

	// 2. Ensure collection indexes
	if err := db.EnsureIndexes(); err != nil {
		log.Printf("⚠️ Warning: Failed to ensure some indexes: %v", err)
	}

	// 3. Initialize Services
	authService := services.NewAuthService(db, cfg)
	tenantService := services.NewTenantService(db, authService)
	productService := services.NewProductService(db)
	saleService := services.NewSaleService(db)
	purchaseService := services.NewPurchaseService(db)
	customerService := services.NewCustomerService(db)
	reportService := services.NewReportService(db)
	auditService := services.NewAuditService(db)

	// 4. Seed Super Admin
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := authService.SeedSuperAdmin(ctx); err != nil {
		log.Printf("⚠️ Warning: Failed to seed super admin: %v", err)
	} else {
		log.Println("🔑 Super Admin verified/seeded")
	}

	// 5. Create Fiber App
	app := fiber.New(fiber.Config{
		AppName:               "Stok & POS Yönetim Sistemi",
		DisableStartupMessage: false,
		BodyLimit:             10 * 1024 * 1024, // 10MB
	})

	// Middlewares
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))
	app.Use(middleware.RequestLogger())

	if cfg.EnableHTTPS {
		app.Use(middleware.HTTPSRedirect(cfg.HTTPSPort))
	}

	// 6. Setup Routes
	handlers.SetupRoutes(app, handlers.RouterDependencies{
		Config:          cfg,
		DB:              db,
		AuthService:     authService,
		TenantService:   tenantService,
		ProductService:  productService,
		SaleService:     saleService,
		PurchaseService: purchaseService,
		CustomerService: customerService,
		ReportService:   reportService,
		AuditService:    auditService,
	})

	// 7. Start Server
	var redirectApp *fiber.App
	if cfg.EnableHTTPS {
		certFile := cfg.TLSCertFile
		keyFile := cfg.TLSKeyFile

		if certFile == "" || keyFile == "" {
			if !cfg.AutoTLS {
				log.Fatalf("❌ TLS_CERT_FILE and TLS_KEY_FILE must be configured when ENABLE_HTTPS=true and AUTO_TLS=false")
			}
			certFile = "cert.pem"
			keyFile = "key.pem"
			log.Println("🔒 Generating self-signed TLS certificates for local HTTPS...")
			if err := utils.GenerateSelfSignedCert(certFile, keyFile); err != nil {
				log.Fatalf("❌ Failed to generate SSL certificates: %v", err)
			}
		}

		cer, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Fatalf("❌ Failed to load TLS cert/key: %v", err)
		}

		tlsConfig := &tls.Config{Certificates: []tls.Certificate{cer}}

		ln, err := tls.Listen("tcp", fmt.Sprintf(":%s", cfg.HTTPSPort), tlsConfig)
		if err != nil {
			log.Fatalf("❌ TLS listen failed on port %s: %v", cfg.HTTPSPort, err)
		}

		log.Printf("🚀 HTTPS Server listening on https://localhost:%s", cfg.HTTPSPort)
		go func() {
			if err := app.Listener(ln); err != nil {
				log.Printf("Server error: %v", err)
			}
		}()

		// Dedicated HTTP app for HTTPS redirects
		redirectApp = fiber.New(fiber.Config{DisableStartupMessage: true})
		redirectApp.Use(middleware.HTTPSRedirect(cfg.HTTPSPort))
		go func() {
			log.Printf("🌐 HTTP Listener for HTTPS Redirect on http://localhost:%s", cfg.HTTPPort)
			if err := redirectApp.Listen(fmt.Sprintf(":%s", cfg.HTTPPort)); err != nil {
				log.Printf("HTTP redirect listener error: %v", err)
			}
		}()

	} else {
		log.Printf("🚀 HTTP Server listening on http://localhost:%s", cfg.HTTPPort)
		go func() {
			if err := app.Listen(fmt.Sprintf(":%s", cfg.HTTPPort)); err != nil {
				log.Printf("Server error: %v", err)
			}
		}()
	}

	// Graceful shutdown listener
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	log.Println("Shutting down server...")
	if redirectApp != nil {
		_ = redirectApp.Shutdown()
	}
	_ = app.Shutdown()
}
