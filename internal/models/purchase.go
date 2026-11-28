package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PurchaseItem struct {
	ProductID primitive.ObjectID   `bson:"product_id" json:"product_id"`
	Name      string               `bson:"name" json:"name"`
	Quantity  float64              `bson:"quantity" json:"quantity"`
	UnitCost  primitive.Decimal128 `bson:"unit_cost" json:"unit_cost"`
	Subtotal  primitive.Decimal128 `bson:"subtotal" json:"subtotal"`
}

type Purchase struct {
	ID            primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID      primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	SupplierID    primitive.ObjectID   `bson:"supplier_id" json:"supplier_id"`
	SupplierName  string               `bson:"supplier_name" json:"supplier_name"`
	Items         []PurchaseItem       `bson:"items" json:"items"`
	TotalAmount   primitive.Decimal128 `bson:"total_amount" json:"total_amount"`
	CashPaid      primitive.Decimal128 `bson:"cash_paid" json:"cash_paid"`
	RemainingDebt primitive.Decimal128 `bson:"remaining_debt" json:"remaining_debt"`
	PurchaseDate  time.Time            `bson:"purchase_date" json:"purchase_date"`
}

type PurchaseCreateRequest struct {
	SupplierID string                `json:"supplier_id"`
	Items      []PurchaseItemRequest `json:"items"`
	CashPaid   float64               `json:"cash_paid"`
}

type PurchaseItemRequest struct {
	ProductID string  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
	UnitCost  float64 `json:"unit_cost"`
}
