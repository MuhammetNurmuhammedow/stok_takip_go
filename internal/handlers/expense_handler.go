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

type ExpenseHandler struct {
	db *database.MongoDB
}

func NewExpenseHandler(db *database.MongoDB) *ExpenseHandler {
	return &ExpenseHandler{db: db}
}

func (h *ExpenseHandler) List(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	p := utils.GetPagination(c)

	filter := bson.M{"tenant_id": tenantID}
	total, _ := h.db.Expenses().CountDocuments(c.Context(), filter)

	cursor, err := h.db.Expenses().Find(c.Context(), filter,
		options.Find().
			SetSort(bson.D{{Key: "created_at", Value: -1}}).
			SetSkip(p.Skip).
			SetLimit(int64(p.Limit)))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to list expenses")
	}
	defer cursor.Close(c.Context())

	var expenses []models.Expense
	if err := cursor.All(c.Context(), &expenses); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to decode")
	}
	if expenses == nil {
		expenses = []models.Expense{}
	}

	return utils.PaginatedSuccessResponse(c, expenses, p.Page, p.Limit, total)
}

func (h *ExpenseHandler) Create(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	userID := getUserOID(c)

	var body struct {
		Category    string  `json:"category"`
		Amount      float64 `json:"amount"`
		Description string  `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil || body.Category == "" || body.Amount <= 0 {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Valid category and amount required")
	}

	expense := models.Expense{
		TenantID:    tenantID,
		Category:    body.Category,
		Amount:      utils.ToDecimal128(body.Amount),
		Description: body.Description,
		CreatedBy:   userID,
		CreatedAt:   time.Now(),
	}

	result, err := h.db.Expenses().InsertOne(c.Context(), expense)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create expense")
	}
	expense.ID = result.InsertedID.(primitive.ObjectID)

	return utils.SuccessMessageResponse(c, "Expense recorded", expense)
}

func (h *ExpenseHandler) Delete(c *fiber.Ctx) error {
	tenantID := getTenantOID(c)
	id := c.Params("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid ID")
	}

	res, err := h.db.Expenses().DeleteOne(c.Context(), bson.M{"_id": oid, "tenant_id": tenantID})
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete expense")
	}
	if res.DeletedCount == 0 {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Expense not found")
	}
	return utils.SuccessMessageResponse(c, "Expense deleted", nil)
}
