package handlers

import (
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductHandler struct {
	productService *services.ProductService
}

func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	p := utils.GetPagination(c)

	search := c.Query("search")
	categoryID := c.Query("category_id")
	barcode := c.Query("barcode")

	products, total, err := h.productService.List(c.Context(), tenantID, search, categoryID, barcode, p.Page, p.Limit)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list products")
	}

	return utils.PaginatedSuccessResponse(c, products, p.Page, p.Limit, total)
}

func (h *ProductHandler) GetByBarcode(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	barcode := c.Params("barcode")

	product, err := h.productService.GetByBarcode(c.Context(), tenantID, barcode)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Product not found")
	}

	return utils.SuccessResponse(c, product)
}

func (h *ProductHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	var req models.ProductCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Product name is required")
	}

	product, err := h.productService.Create(c.Context(), tenantID, req)
	if err != nil {
		if err == services.ErrInvalidAmount {
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Prices and stock quantities cannot be negative")
		}
		if mongo.IsDuplicateKeyError(err) {
			return utils.ErrorResponse(c, fiber.StatusConflict, "A product with this barcode already exists")
		}
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create product: "+err.Error())
	}

	return utils.SuccessMessageResponse(c, "Product created", product)
}

func (h *ProductHandler) Update(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")

	var req models.ProductCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.productService.Update(c.Context(), tenantID, id, req); err != nil {
		switch {
		case err == services.ErrInvalidID:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid product ID")
		case err == services.ErrInvalidAmount:
			return utils.ErrorResponse(c, fiber.StatusBadRequest, "Prices and stock quantities cannot be negative")
		case err == services.ErrNotFound:
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Product not found")
		case mongo.IsDuplicateKeyError(err):
			return utils.ErrorResponse(c, fiber.StatusConflict, "A product with this barcode already exists")
		default:
			return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update product")
		}
	}

	return utils.SuccessMessageResponse(c, "Product updated", nil)
}

func (h *ProductHandler) Delete(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")

	if err := h.productService.Delete(c.Context(), tenantID, id); err != nil {
		if err == services.ErrNotFound {
			return utils.ErrorResponse(c, fiber.StatusNotFound, "Product not found")
		}
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete product")
	}

	return utils.SuccessMessageResponse(c, "Product deleted", nil)
}

func (h *ProductHandler) LowStock(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	products, err := h.productService.GetLowStockProducts(c.Context(), tenantID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to get low stock products")
	}

	return utils.SuccessResponse(c, products)
}

// getTenantOID extracts tenant ObjectID from Fiber context
func getTenantOID(c *fiber.Ctx) primitive.ObjectID {
	tidStr, _ := c.Locals("tenant_id").(string)
	oid, _ := primitive.ObjectIDFromHex(tidStr)
	return oid
}

// getUserOID extracts user ObjectID from Fiber context
func getUserOID(c *fiber.Ctx) primitive.ObjectID {
	uidStr, _ := c.Locals("user_id").(string)
	oid, _ := primitive.ObjectIDFromHex(uidStr)
	return oid
}
