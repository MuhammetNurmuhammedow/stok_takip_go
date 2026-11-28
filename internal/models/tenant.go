package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Tenant struct {
	ID                   primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name                 string             `bson:"name" json:"name"`
	LicenseEndDate       time.Time          `bson:"license_end_date" json:"license_end_date"`
	IsActive             bool               `bson:"is_active" json:"is_active"`
	DefaultAdminUsername string             `bson:"-" json:"default_admin_username,omitempty"`
	CreatedAt            time.Time          `bson:"created_at" json:"created_at"`
}
