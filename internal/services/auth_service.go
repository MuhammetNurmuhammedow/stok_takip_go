package services

import (
	"context"
	"time"

	"stok_takip_go/internal/config"
	"stok_takip_go/internal/database"
	"stok_takip_go/internal/middleware"
	"stok_takip_go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db  *database.MongoDB
	cfg *config.Config
}

func NewAuthService(db *database.MongoDB, cfg *config.Config) *AuthService {
	return &AuthService{db: db, cfg: cfg}
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error) {
	var user models.User
	err := s.db.Users().FindOne(ctx, bson.M{"username": req.Username}).Decode(&user)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check if tenant is active (skip for super_admin)
	if user.Role != models.RoleSuperAdmin {
		var tenant models.Tenant
		err = s.db.Tenants().FindOne(ctx, bson.M{"_id": user.TenantID}).Decode(&tenant)
		if err != nil {
			return nil, ErrTenantNotFound
		}
		if !tenant.IsActive {
			return nil, ErrTenantSuspended
		}
		if tenant.LicenseEndDate.Before(time.Now()) {
			return nil, ErrLicenseExpired
		}
	}

	token, err := middleware.GenerateToken(
		s.cfg,
		user.ID.Hex(),
		user.TenantID.Hex(),
		user.Role,
		user.Username,
	)
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{Token: token, User: user}, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}

	var user models.User
	err = s.db.Users().FindOne(ctx, bson.M{"_id": oid}).Decode(&user)
	if err != nil {
		return nil, ErrNotFound
	}
	return &user, nil
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func (s *AuthService) SeedSuperAdmin(ctx context.Context) error {
	count, err := s.db.Users().CountDocuments(ctx, bson.M{"role": models.RoleSuperAdmin})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := s.HashPassword(s.cfg.SeedAdminPass)
	if err != nil {
		return err
	}

	admin := models.User{
		Name:         "System Admin",
		Username:     s.cfg.SeedAdminUser,
		Phone:        "",
		PasswordHash: hash,
		Role:         models.RoleSuperAdmin,
		CreatedAt:    time.Now(),
	}

	_, err = s.db.Users().InsertOne(ctx, admin)
	return err
}
