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

type CategoryHandler struct {
	db *database.MongoDB
}

func NewCategoryHandler(db *database.MongoDB) *CategoryHandler {
	return &CategoryHandler{db: db}
}

func (h *CategoryHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	cursor, err := h.db.Categories().Find(c.Context(), bson.M{"tenant_id": tenantID},
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list categories")
	}
	defer cursor.Close(c.Context())

	var categories []models.Category
	if err := cursor.All(c.Context(), &categories); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to decode categories")
	}
	if categories == nil {
		categories = []models.Category{}
	}

	return utils.SuccessResponse(c, categories)
}

func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)

	var body struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Category name is required")
	}

	cat := models.Category{
		TenantID:  tenantID,
		Name:      body.Name,
		CreatedAt: time.Now(),
	}

	result, err := h.db.Categories().InsertOne(c.Context(), cat)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create category")
	}
	cat.ID = result.InsertedID.(primitive.ObjectID)

	return utils.SuccessMessageResponse(c, "Category created", cat)
}

func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid ID")
	}

	var body struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Category name is required")
	}

	result, err := h.db.Categories().UpdateOne(c.Context(),
		bson.M{"_id": oid, "tenant_id": tenantID},
		bson.M{"$set": bson.M{"name": body.Name}})
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update")
	}
	if result.MatchedCount == 0 {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Category not found")
	}

	return utils.SuccessMessageResponse(c, "Category updated", nil)
}

func (h *CategoryHandler) Delete(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid ID")
	}

	res, err := h.db.Categories().DeleteOne(c.Context(), bson.M{"_id": oid, "tenant_id": tenantID})
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete category")
	}
	if res.DeletedCount == 0 {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Category not found")
	}
	return utils.SuccessMessageResponse(c, "Category deleted", nil)
}
