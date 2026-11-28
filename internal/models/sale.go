package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	SaleStatusCompleted = "completed"
	SaleStatusCancelled = "cancelled"
	SaleStatusRefunded  = "refunded"
)

type SaleItem struct {
	ProductID primitive.ObjectID   `bson:"product_id" json:"product_id"`
	Name      string               `bson:"name" json:"name"`
	Quantity  float64              `bson:"quantity" json:"quantity"`
	UnitPrice primitive.Decimal128 `bson:"unit_price" json:"unit_price"`
	CostPrice primitive.Decimal128 `bson:"cost_price" json:"cost_price"`
	Subtotal  primitive.Decimal128 `bson:"subtotal" json:"subtotal"`
	Profit    primitive.Decimal128 `bson:"profit" json:"profit"`
}

type Sale struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID        primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	CustomerID      *primitive.ObjectID  `bson:"customer_id,omitempty" json:"customer_id"`
	CustomerName    string               `bson:"customer_name,omitempty" json:"customer_name"`
	Items           []SaleItem           `bson:"items" json:"items"`
	Subtotal        primitive.Decimal128 `bson:"subtotal" json:"subtotal"`
	CreditExtraFee  primitive.Decimal128 `bson:"credit_extra_fee" json:"credit_extra_fee"`
	TotalAmount     primitive.Decimal128 `bson:"total_amount" json:"total_amount"`
	TotalProfit     primitive.Decimal128 `bson:"total_profit" json:"total_profit"`
	CashPaid        primitive.Decimal128 `bson:"cash_paid" json:"cash_paid"`
	CreditAmount    primitive.Decimal128 `bson:"credit_amount" json:"credit_amount"`
	RemainingCredit primitive.Decimal128 `bson:"remaining_credit" json:"remaining_credit"`
	SoldBy          primitive.ObjectID   `bson:"sold_by" json:"sold_by"`
	SoldByName      string               `bson:"sold_by_name" json:"sold_by_name"`
	Status          string               `bson:"status" json:"status"`
	SaleDate        time.Time            `bson:"sale_date" json:"sale_date"`
}

type SaleCreateRequest struct {
	CustomerID     string              `json:"customer_id"`
	Items          []SaleItemRequest   `json:"items"`
	CashPaid       float64             `json:"cash_paid"`
	CreditExtraFee float64             `json:"credit_extra_fee"`
}

type SaleItemRequest struct {
	ProductID string  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
}
