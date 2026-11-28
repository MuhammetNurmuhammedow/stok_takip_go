package handlers

import (
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type SaleHandler struct {
	saleService *services.SaleService
	auditService *services.AuditService
}

func NewSaleHandler(saleService *services.SaleService, auditService *services.AuditService) *SaleHandler {
	return &SaleHandler{saleService: saleService, auditService: auditService}
}

func (h *SaleHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	p := utils.GetPagination(c)
	status := c.Query("status")

	sales, total, err := h.saleService.List(c.Context(), tenantID, p.Page, p.Limit, status)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list sales")
	}

	return utils.PaginatedSuccessResponse(c, sales, p.Page, p.Limit, total)
}

func (h *SaleHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)
	username, _ := c.Locals("username").(string)

	var req models.SaleCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if len(req.Items) == 0 {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "At least one item is required")
	}

	sale, err := h.saleService.CreateSale(c.Context(), tenantID, userID, username, req)
	if err != nil {
		switch err {
		case services.ErrNoItems, services.ErrInvalidID, services.ErrInvalidAmount, services.ErrCustomerRequired, services.ErrInsufficientStock:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Product or customer not found")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create sale: "+err.Error())
		}
	}

	h.auditService.Log(c.Context(), tenantID, userID, "sale_created", sale.ID.Hex(), c.IP())

	return utils.SuccessMessageResponse(c, "Sale completed", sale)
}

func (h *SaleHandler) Refund(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)
	saleID := c.Params("id")

	if err := h.saleService.RefundSale(c.Context(), tenantID, saleID); err != nil {
		switch err {
		case services.ErrInvalidID:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid sale ID")
		case services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Sale not found")
		case services.ErrSaleAlreadyCancelled:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Sale already cancelled")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to refund sale")
		}
	}

	h.auditService.Log(c.Context(), tenantID, userID, "sale_refunded", saleID, c.IP())

	return utils.SuccessMessageResponse(c, "Sale refunded successfully", nil)
}
