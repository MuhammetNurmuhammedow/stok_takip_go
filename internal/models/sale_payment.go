package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SalePayment struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	TenantID    primitive.ObjectID   `bson:"tenant_id" json:"tenant_id"`
	SaleID      primitive.ObjectID   `bson:"sale_id" json:"sale_id"`
	CustomerID  primitive.ObjectID   `bson:"customer_id" json:"customer_id"`
	Amount      primitive.Decimal128 `bson:"amount" json:"amount"`
	CollectedBy primitive.ObjectID   `bson:"collected_by" json:"collected_by"`
	PaymentDate time.Time            `bson:"payment_date" json:"payment_date"`
}
