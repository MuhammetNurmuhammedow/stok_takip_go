package handlers

import (
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type PurchaseHandler struct {
	purchaseService *services.PurchaseService
	auditService    *services.AuditService
}

func NewPurchaseHandler(purchaseService *services.PurchaseService, auditService *services.AuditService) *PurchaseHandler {
	return &PurchaseHandler{purchaseService: purchaseService, auditService: auditService}
}

func (h *PurchaseHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	p := utils.GetPagination(c)

	purchases, total, err := h.purchaseService.List(c.Context(), tenantID, p.Page, p.Limit)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list purchases")
	}

	return utils.PaginatedSuccessResponse(c, purchases, p.Page, p.Limit, total)
}

func (h *PurchaseHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)

	var req models.PurchaseCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}

	purchase, err := h.purchaseService.CreatePurchase(c.Context(), tenantID, req)
	if err != nil {
		switch err {
		case services.ErrNoItems, services.ErrInvalidID, services.ErrInvalidAmount:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Supplier or product not found")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create purchase: "+err.Error())
		}
	}

	h.auditService.Log(c.Context(), tenantID, userID, "purchase_created", purchase.ID.Hex(), c.IP())

	return utils.SuccessMessageResponse(c, "Purchase recorded", purchase)
}

func (h *PurchaseHandler) Delete(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)
	id := c.Params("id")

	if err := h.purchaseService.DeletePurchase(c.Context(), tenantID, id); err != nil {
		switch err {
		case services.ErrInvalidID:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid purchase ID")
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Purchase not found")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete purchase")
		}
	}

	h.auditService.Log(c.Context(), tenantID, userID, "purchase_deleted", id, c.IP())

	return utils.SuccessMessageResponse(c, "Purchase deleted and stock reversed", nil)
}
