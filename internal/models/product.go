package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Product struct {
	ID            primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	TenantID      primitive.ObjectID  `bson:"tenant_id" json:"tenant_id"`
	Name          string              `bson:"name" json:"name"`
	Barcode       string              `bson:"barcode,omitempty" json:"barcode"`
	CategoryID    primitive.ObjectID  `bson:"category_id,omitempty" json:"category_id"`
	PurchasePrice primitive.Decimal128 `bson:"purchase_price" json:"purchase_price"`
	SalePrice     primitive.Decimal128 `bson:"sale_price" json:"sale_price"`
	StockQuantity float64             `bson:"stock_quantity" json:"stock_quantity"`
	MinStockLevel float64             `bson:"min_stock_level" json:"min_stock_level"`
	Unit          string              `bson:"unit" json:"unit"`
	Images        []string            `bson:"images,omitempty" json:"images"`
	ExpiryDate    *time.Time          `bson:"expiry_date,omitempty" json:"expiry_date"`
	CreatedAt     time.Time           `bson:"created_at" json:"created_at"`
}

type ProductCreateRequest struct {
	Name          string   `json:"name"`
	Barcode       string   `json:"barcode"`
	CategoryID    string   `json:"category_id"`
	PurchasePrice float64  `json:"purchase_price"`
	SalePrice     float64  `json:"sale_price"`
	StockQuantity float64  `json:"stock_quantity"`
	MinStockLevel float64  `json:"min_stock_level"`
	Unit          string   `json:"unit"`
	Images        []string `json:"images"`
	ExpiryDate    string   `json:"expiry_date"`
}
