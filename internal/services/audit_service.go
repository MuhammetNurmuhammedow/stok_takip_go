package services

import (
	"context"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuditService struct {
	db *database.MongoDB
}

func NewAuditService(db *database.MongoDB) *AuditService {
	return &AuditService{db: db}
}

func (s *AuditService) Log(ctx context.Context, tenantID, userID primitive.ObjectID, action, details, ip string) {
	entry := models.AuditLog{
		TenantID:  tenantID,
		UserID:    userID,
		Action:    action,
		Details:   details,
		IPAddress: ip,
		CreatedAt: time.Now(),
	}
	// Fire and forget — audit logging should not block operations
	go func() {
		_, _ = s.db.AuditLogs().InsertOne(context.Background(), entry)
	}()
}
