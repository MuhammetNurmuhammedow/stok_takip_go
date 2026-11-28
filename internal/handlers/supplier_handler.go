package handlers

import (
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SupplierHandler struct {
	db *database.MongoDB
}

func NewSupplierHandler(db *database.MongoDB) *SupplierHandler {
	return &SupplierHandler{db: db}
}

func (h *SupplierHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	cursor, err := h.db.Suppliers().Find(c.Context(), bson.M{"tenant_id": tenantID},
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list suppliers")
	}
	defer cursor.Close(c.Context())

	var suppliers []models.Supplier
	if err := cursor.All(c.Context(), &suppliers); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to decode")
	}
	if suppliers == nil {
		suppliers = []models.Supplier{}
	}

	return utils.SuccessResponse(c, suppliers)
}

func (h *SupplierHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	var body struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Supplier name is required")
	}

	supplier := models.Supplier{
		TenantID:  tenantID,
		Name:      body.Name,
		Phone:     body.Phone,
		Address:   body.Address,
		Balance:   utils.DecimalZero(),
		CreatedAt: time.Now(),
	}

	result, err := h.db.Suppliers().InsertOne(c.Context(), supplier)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create supplier")
	}
	supplier.ID = result.InsertedID.(primitive.ObjectID)

	return utils.SuccessMessageResponse(c, "Supplier created", supplier)
}

func (h *SupplierHandler) Update(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid ID")
	}

	var body struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	}
	if err := c.BodyParser(&body); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request")
	}

	result, err := h.db.Suppliers().UpdateOne(c.Context(),
		bson.M{"_id": oid, "tenant_id": tenantID},
		bson.M{"$set": bson.M{"name": body.Name, "phone": body.Phone, "address": body.Address}})
	if err != nil || result.MatchedCount == 0 {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Supplier not found")
	}

	return utils.SuccessMessageResponse(c, "Supplier updated", nil)
}

func (h *SupplierHandler) Delete(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid ID")
	}

	res, err := h.db.Suppliers().DeleteOne(c.Context(), bson.M{"_id": oid, "tenant_id": tenantID})
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete supplier")
	}
	if res.DeletedCount == 0 {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Supplier not found")
	}
	return utils.SuccessMessageResponse(c, "Supplier deleted", nil)
}
