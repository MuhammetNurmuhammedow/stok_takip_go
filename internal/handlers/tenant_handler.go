package handlers

import (
	"time"

	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type TenantHandler struct {
	tenantService *services.TenantService
}

func NewTenantHandler(tenantService *services.TenantService) *TenantHandler {
	return &TenantHandler{tenantService: tenantService}
}

func (h *TenantHandler) List(c *fiber.Ctx) error {
	tenants, err := h.tenantService.List(c.Context())
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list tenants")
	}
	return utils.SuccessResponse(c, tenants)
}

type createTenantReq struct {
	Name           string `json:"name"`
	LicenseEndDate string `json:"license_end_date"`
}

func (h *TenantHandler) Create(c *fiber.Ctx) error {
	var req createTenantReq
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request")
	}

	if req.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Name is required")
	}

	licenseEnd := time.Now().AddDate(1, 0, 0)
	if req.LicenseEndDate != "" {
		if t, err := time.Parse("2006-01-02", req.LicenseEndDate); err == nil {
			licenseEnd = t
		}
	}

	tenant, err := h.tenantService.Create(c.Context(), req.Name, licenseEnd)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create tenant")
	}

	return utils.SuccessMessageResponse(c, "Tenant created", tenant)
}

type updateTenantReq struct {
	Name           string `json:"name"`
	LicenseEndDate string `json:"license_end_date"`
	IsActive       *bool  `json:"is_active"`
}

func (h *TenantHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req updateTenantReq
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request")
	}

	existing, err := h.tenantService.GetByID(c.Context(), id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Tenant not found")
	}

	name := existing.Name
	if req.Name != "" {
		name = req.Name
	}
	licenseEnd := existing.LicenseEndDate
	if req.LicenseEndDate != "" {
		if t, err := time.Parse("2006-01-02", req.LicenseEndDate); err == nil {
			licenseEnd = t
		}
	}
	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.tenantService.Update(c.Context(), id, name, licenseEnd, isActive); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update tenant")
	}

	return utils.SuccessMessageResponse(c, "Tenant updated", nil)
}

func (h *TenantHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.tenantService.Delete(c.Context(), id); err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Tenant not found")
	}
	return utils.SuccessMessageResponse(c, "Tenant deleted", nil)
}
