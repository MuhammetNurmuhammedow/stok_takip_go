package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Supplier struct {
	ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID  primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	Name      string               `bson:"name" json:"name"`
	Phone     string               `bson:"phone" json:"phone"`
	Address   string               `bson:"address" json:"address"`
	Balance   primitive.Decimal128 `bson:"balance" json:"balance"`
	CreatedAt time.Time            `bson:"created_at" json:"created_at"`
}
