package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Expense struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID    primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	Category    string               `bson:"category" json:"category"`
	Amount      primitive.Decimal128 `bson:"amount" json:"amount"`
	Description string               `bson:"description" json:"description"`
	CreatedBy   primitive.ObjectID   `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time            `bson:"created_at" json:"created_at"`
}
