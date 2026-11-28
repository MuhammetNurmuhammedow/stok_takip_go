package handlers

import (
	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CustomerPortalHandler struct {
	db              *database.MongoDB
	customerService *services.CustomerService
}

func NewCustomerPortalHandler(db *database.MongoDB, customerService *services.CustomerService) *CustomerPortalHandler {
	return &CustomerPortalHandler{db: db, customerService: customerService}
}

func (h *CustomerPortalHandler) Summary(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}
	userOID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Invalid user ID")
	}

	// Find customer linked to this user
	var customer models.Customer
	err = h.db.Customers().FindOne(c.Context(), bson.M{
		"tenant_id": tenantID,
		"user_id":   userOID,
	}).Decode(&customer)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Customer profile not found")
	}

	return utils.SuccessResponse(c, fiber.Map{
		"customer":             customer,
		"total_credit_balance": customer.TotalCreditBalance,
	})
}

func (h *CustomerPortalHandler) Purchases(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}
	userOID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Invalid user ID")
	}

	// Find customer linked to this user
	var customer models.Customer
	err = h.db.Customers().FindOne(c.Context(), bson.M{
		"tenant_id": tenantID,
		"user_id":   userOID,
	}).Decode(&customer)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Customer profile not found")
	}

	sales, err := h.customerService.GetCustomerSales(c.Context(), tenantID, customer.ID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to get purchases")
	}

	return utils.SuccessResponse(c, sales)
}

func (h *CustomerPortalHandler) Payments(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}
	userOID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusUnauthorized, "Invalid user ID")
	}

	// Find customer linked to this user
	var customer models.Customer
	err = h.db.Customers().FindOne(c.Context(), bson.M{
		"tenant_id": tenantID,
		"user_id":   userOID,
	}).Decode(&customer)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Customer profile not found")
	}

	cursor, err := h.db.SalePayments().Find(c.Context(),
		bson.M{"tenant_id": tenantID, "customer_id": customer.ID},
		options.Find().SetSort(bson.D{{Key: "payment_date", Value: -1}}))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to get payments")
	}
	defer cursor.Close(c.Context())

	var payments []models.SalePayment
	_ = cursor.All(c.Context(), &payments)
	if payments == nil {
		payments = []models.SalePayment{}
	}

	return utils.SuccessResponse(c, payments)
}
