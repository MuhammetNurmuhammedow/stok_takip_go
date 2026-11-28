package services

import (
	"context"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TenantService struct {
	db   *database.MongoDB
	auth *AuthService
}

func NewTenantService(db *database.MongoDB, auth *AuthService) *TenantService {
	return &TenantService{db: db, auth: auth}
}

func (s *TenantService) List(ctx context.Context) ([]models.Tenant, error) {
	cursor, err := s.db.Tenants().Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tenants []models.Tenant
	if err = cursor.All(ctx, &tenants); err != nil {
		return nil, err
	}
	if tenants == nil {
		tenants = []models.Tenant{}
	}
	return tenants, nil
}

func (s *TenantService) Create(ctx context.Context, name string, licenseEnd time.Time) (*models.Tenant, error) {
	tenant := models.Tenant{
		Name:           name,
		LicenseEndDate: licenseEnd,
		IsActive:       true,
		CreatedAt:      time.Now(),
	}

	result, err := s.db.Tenants().InsertOne(ctx, tenant)
	if err != nil {
		return nil, err
	}
	tenant.ID = result.InsertedID.(primitive.ObjectID)

	// Create default store_admin for this tenant
	hash, _ := s.auth.HashPassword("admin123")
	defaultAdminUsername := "admin_" + tenant.ID.Hex()[:8]
	adminUser := models.User{
		TenantID:     tenant.ID,
		Name:         name + " Admin",
		Username:     defaultAdminUsername,
		Phone:        "",
		PasswordHash: hash,
		Role:         models.RoleStoreAdmin,
		CreatedAt:    time.Now(),
	}
	_, _ = s.db.Users().InsertOne(ctx, adminUser)
	tenant.DefaultAdminUsername = defaultAdminUsername

	return &tenant, nil
}

func (s *TenantService) Update(ctx context.Context, id string, name string, licenseEnd time.Time, isActive bool) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	update := bson.M{
		"$set": bson.M{
			"name":             name,
			"license_end_date": licenseEnd,
			"is_active":        isActive,
		},
	}

	result, err := s.db.Tenants().UpdateByID(ctx, oid, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *TenantService) GetByID(ctx context.Context, id string) (*models.Tenant, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}

	var tenant models.Tenant
	err = s.db.Tenants().FindOne(ctx, bson.M{"_id": oid}).Decode(&tenant)
	if err != nil {
		return nil, ErrNotFound
	}
	return &tenant, nil
}

func (s *TenantService) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	result, err := s.db.Tenants().DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
