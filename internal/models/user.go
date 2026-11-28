package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleStoreAdmin = "store_admin"
	RoleSeller     = "seller"
	RoleCustomer   = "customer"
)

type User struct {
	ID           primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	TenantID     primitive.ObjectID  `bson:"tenant_id" json:"tenant_id"`
	Name         string              `bson:"name" json:"name"`
	Username     string              `bson:"username" json:"username"`
	Phone        string              `bson:"phone" json:"phone"`
	PasswordHash string              `bson:"password_hash" json:"-"`
	Role         string              `bson:"role" json:"role"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
