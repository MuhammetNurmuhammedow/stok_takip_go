package handlers

import (
	"stok_takip_go/internal/config"
	"stok_takip_go/internal/database"
	"stok_takip_go/internal/middleware"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"

	"github.com/gofiber/fiber/v2"
)

type RouterDependencies struct {
	Config          *config.Config
	DB              *database.MongoDB
	AuthService     *services.AuthService
	TenantService   *services.TenantService
	ProductService  *services.ProductService
	SaleService     *services.SaleService
	PurchaseService *services.PurchaseService
	CustomerService *services.CustomerService
	ReportService   *services.ReportService
	AuditService    *services.AuditService
}

func SetupRoutes(app *fiber.App, deps RouterDependencies) {
	// Static files for SPA / PWA
	app.Static("/", "./public")

	// Handlers
	authH := NewAuthHandler(deps.AuthService)
	tenantH := NewTenantHandler(deps.TenantService)
	productH := NewProductHandler(deps.ProductService)
	catH := NewCategoryHandler(deps.DB)
	saleH := NewSaleHandler(deps.SaleService, deps.AuditService)
	supplierH := NewSupplierHandler(deps.DB)
	purchaseH := NewPurchaseHandler(deps.PurchaseService, deps.AuditService)
	customerH := NewCustomerHandler(deps.CustomerService, deps.AuditService)
	expenseH := NewExpenseHandler(deps.DB)
	reportH := NewReportHandler(deps.ReportService)
	portalH := NewCustomerPortalHandler(deps.DB, deps.CustomerService)

	api := app.Group("/api/v1")

	// Public Auth routes
	auth := api.Group("/auth")
	auth.Post("/login", authH.Login)

	// Protected routes (requires valid JWT)
	protected := api.Group("", middleware.AuthMiddleware(deps.Config))
	protected.Get("/auth/me", authH.Me)

	// Super Admin routes (Tenant/SaaS management)
	superAdmin := protected.Group("/admin/tenants", middleware.RequireRole(models.RoleSuperAdmin))
	superAdmin.Get("/", tenantH.List)
	superAdmin.Post("/", tenantH.Create)
	superAdmin.Put("/:id", tenantH.Update)
	superAdmin.Delete("/:id", tenantH.Delete)

	// Store Admin & Seller shared routes (Tenant context required)
	store := protected.Group("", middleware.RequireTenant())

	// Products
	products := store.Group("/products", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin, models.RoleSeller))
	products.Get("/", productH.List)
	products.Get("/barcode/:barcode", productH.GetByBarcode)
	products.Get("/low-stock", productH.LowStock)
	products.Post("/", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), productH.Create)
	products.Put("/:id", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), productH.Update)
	products.Delete("/:id", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), productH.Delete)

	// Categories
	categories := store.Group("/categories", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin, models.RoleSeller))
	categories.Get("/", catH.List)
	categories.Post("/", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), catH.Create)
	categories.Put("/:id", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), catH.Update)
	categories.Delete("/:id", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), catH.Delete)

	// Sales (POS)
	sales := store.Group("/sales", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin, models.RoleSeller))
	sales.Get("/", saleH.List)
	sales.Post("/", saleH.Create)
	sales.Post("/:id/refund", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin), saleH.Refund)

	// Suppliers
	suppliers := store.Group("/suppliers", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin))
	suppliers.Get("/", supplierH.List)
	suppliers.Post("/", supplierH.Create)
	suppliers.Put("/:id", supplierH.Update)
	suppliers.Delete("/:id", supplierH.Delete)

	// Purchases (Goods receiving)
	purchases := store.Group("/purchases", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin))
	purchases.Get("/", purchaseH.List)
	purchases.Post("/", purchaseH.Create)
	purchases.Delete("/:id", purchaseH.Delete)

	// Customers
	customers := store.Group("/customers", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin, models.RoleSeller))
	customers.Get("/", customerH.List)
	customers.Post("/", customerH.Create)
	customers.Put("/:id", customerH.Update)
	customers.Post("/:id/pay", customerH.CollectPayment)
	customers.Get("/:id/sales", customerH.GetSales)
	customers.Get("/:id/payments", customerH.GetPayments)

	// Expenses
	expenses := store.Group("/expenses", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin))
	expenses.Get("/", expenseH.List)
	expenses.Post("/", expenseH.Create)
	expenses.Delete("/:id", expenseH.Delete)

	// Reports
	reports := store.Group("/reports", middleware.RequireRole(models.RoleSuperAdmin, models.RoleStoreAdmin))
	reports.Get("/dashboard", reportH.Dashboard)

	// Customer Portal (Customer role only)
	portal := protected.Group("/customer-portal", middleware.RequireTenant(), middleware.RequireRole(models.RoleCustomer))
	portal.Get("/summary", portalH.Summary)
	portal.Get("/purchases", portalH.Purchases)
	portal.Get("/payments", portalH.Payments)
}
