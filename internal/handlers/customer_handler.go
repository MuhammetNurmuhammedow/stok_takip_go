package handlers

import (
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerHandler struct {
	customerService *services.CustomerService
	auditService    *services.AuditService
}

func NewCustomerHandler(customerService *services.CustomerService, auditService *services.AuditService) *CustomerHandler {
	return &CustomerHandler{customerService: customerService, auditService: auditService}
}

func (h *CustomerHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	p := utils.GetPagination(c)
	search := c.Query("search")

	customers, total, err := h.customerService.List(c.Context(), tenantID, search, p.Page, p.Limit)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list customers")
	}

	return utils.PaginatedSuccessResponse(c, customers, p.Page, p.Limit, total)
}

func (h *CustomerHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	var body struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Customer name is required")
	}

	customer, err := h.customerService.Create(c.Context(), tenantID, body.Name, body.Phone, body.Address)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create customer")
	}

	return utils.SuccessMessageResponse(c, "Customer created", customer)
}

func (h *CustomerHandler) Update(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")

	var body struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Customer name is required")
	}

	if err := h.customerService.Update(c.Context(), tenantID, id, body.Name, body.Phone, body.Address); err != nil {
		switch err {
		case services.ErrInvalidID:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid customer ID")
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Customer not found")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update customer")
		}
	}

	return utils.SuccessMessageResponse(c, "Customer updated", nil)
}

func (h *CustomerHandler) CollectPayment(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)
	customerIDStr := c.Params("id")

	customerID, err := primitive.ObjectIDFromHex(customerIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid customer ID")
	}

	var body struct {
		Amount float64 `json:"amount"`
	}
	if err := c.BodyParser(&body); err != nil || body.Amount <= 0 {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Valid amount is required")
	}

	if err := h.customerService.CollectPayment(c.Context(), tenantID, customerID, userID, body.Amount); err != nil {
		switch err {
		case services.ErrInvalidAmount, services.ErrNoUnpaidCredit:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Customer not found")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to collect payment: "+err.Error())
		}
	}

	h.auditService.Log(c.Context(), tenantID, userID, "payment_collected", customerIDStr, c.IP())

	return utils.SuccessMessageResponse(c, "Payment collected", nil)
}

func (h *CustomerHandler) GetSales(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	customerIDStr := c.Params("id")

	customerID, err := primitive.ObjectIDFromHex(customerIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid customer ID")
	}

	sales, err := h.customerService.GetCustomerSales(c.Context(), tenantID, customerID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to get sales")
	}

	return utils.SuccessResponse(c, sales)
}

func (h *CustomerHandler) GetPayments(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	customerIDStr := c.Params("id")

	customerID, err := primitive.ObjectIDFromHex(customerIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid customer ID")
	}

	payments, err := h.customerService.GetCustomerPayments(c.Context(), tenantID, customerID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to get payments")
	}

	return utils.SuccessResponse(c, payments)
}
