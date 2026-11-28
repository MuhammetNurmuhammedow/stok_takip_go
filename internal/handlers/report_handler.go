package handlers

import (
	"stok_takip_go/internal/services"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type ReportHandler struct {
	reportService *services.ReportService
}

func NewReportHandler(reportService *services.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

func (h *ReportHandler) Dashboard(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	report, err := h.reportService.GetDashboard(c.Context(), tenantID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to generate report")
	}

	return utils.SuccessResponse(c, report)
}
