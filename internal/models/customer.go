package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Customer struct {
	ID                 primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID           primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	UserID             *primitive.ObjectID  `bson:"user_id,omitempty" json:"user_id"`
	Name               string               `bson:"name" json:"name"`
	Phone              string               `bson:"phone" json:"phone"`
	Address            string               `bson:"address" json:"address"`
	TotalCreditBalance primitive.Decimal128 `bson:"total_credit_balance" json:"total_credit_balance"`
	CreatedAt          time.Time            `bson:"created_at" json:"created_at"`
}
