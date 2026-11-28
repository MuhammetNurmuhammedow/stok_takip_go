package services

import (
	"context"
	"regexp"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductService struct {
	db *database.MongoDB
}

func NewProductService(db *database.MongoDB) *ProductService {
	return &ProductService{db: db}
}

func (s *ProductService) List(ctx context.Context, tenantID primitive.ObjectID, search, categoryID, barcode string, page, limit int) ([]models.Product, int64, error) {
	filter := bson.M{"tenant_id": tenantID}

	if search != "" {
		escaped := regexp.QuoteMeta(search)
		filter["$or"] = bson.A{
			bson.M{"name": bson.M{"$regex": escaped, "$options": "i"}},
			bson.M{"barcode": bson.M{"$regex": escaped, "$options": "i"}},
		}
	}
	if categoryID != "" {
		if catOID, err := primitive.ObjectIDFromHex(categoryID); err == nil {
			filter["category_id"] = catOID
		}
	}
	if barcode != "" {
		filter["barcode"] = barcode
	}

	total, err := s.db.Products().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := s.db.Products().Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err = cursor.All(ctx, &products); err != nil {
		return nil, 0, err
	}
	if products == nil {
		products = []models.Product{}
	}
	return products, total, nil
}

func (s *ProductService) GetByBarcode(ctx context.Context, tenantID primitive.ObjectID, barcode string) (*models.Product, error) {
	var product models.Product
	err := s.db.Products().FindOne(ctx, bson.M{
		"tenant_id": tenantID,
		"barcode":   barcode,
	}).Decode(&product)
	if err != nil {
		return nil, ErrNotFound
	}
	return &product, nil
}

func (s *ProductService) GetByID(ctx context.Context, tenantID, productID primitive.ObjectID) (*models.Product, error) {
	var product models.Product
	err := s.db.Products().FindOne(ctx, bson.M{
		"_id":       productID,
		"tenant_id": tenantID,
	}).Decode(&product)
	if err != nil {
		return nil, ErrNotFound
	}
	return &product, nil
}

func (s *ProductService) Create(ctx context.Context, tenantID primitive.ObjectID, req models.ProductCreateRequest) (*models.Product, error) {
	if req.PurchasePrice < 0 || req.SalePrice < 0 || req.StockQuantity < 0 || req.MinStockLevel < 0 {
		return nil, ErrInvalidAmount
	}

	product := models.Product{
		TenantID:      tenantID,
		Name:          req.Name,
		Barcode:       req.Barcode,
		PurchasePrice: utils.ToDecimal128(req.PurchasePrice),
		SalePrice:     utils.ToDecimal128(req.SalePrice),
		StockQuantity: req.StockQuantity,
		MinStockLevel: req.MinStockLevel,
		Unit:          req.Unit,
		Images:        req.Images,
		CreatedAt:     time.Now(),
	}

	if req.CategoryID != "" {
		if catOID, err := primitive.ObjectIDFromHex(req.CategoryID); err == nil {
			product.CategoryID = catOID
		}
	}

	if req.ExpiryDate != "" {
		if t, err := time.Parse("2006-01-02", req.ExpiryDate); err == nil {
			product.ExpiryDate = &t
		}
	}

	if product.Images == nil {
		product.Images = []string{}
	}

	result, err := s.db.Products().InsertOne(ctx, product)
	if err != nil {
		return nil, err
	}
	product.ID = result.InsertedID.(primitive.ObjectID)
	return &product, nil
}

func (s *ProductService) Update(ctx context.Context, tenantID primitive.ObjectID, id string, req models.ProductCreateRequest) error {
	if req.PurchasePrice < 0 || req.SalePrice < 0 || req.StockQuantity < 0 || req.MinStockLevel < 0 {
		return ErrInvalidAmount
	}

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	setFields := bson.M{
		"name":            req.Name,
		"purchase_price":  utils.ToDecimal128(req.PurchasePrice),
		"sale_price":      utils.ToDecimal128(req.SalePrice),
		"stock_quantity":  req.StockQuantity,
		"min_stock_level": req.MinStockLevel,
		"unit":            req.Unit,
	}

	update := bson.M{
		"$set": setFields,
	}

	if req.Barcode != "" {
		setFields["barcode"] = req.Barcode
	} else {
		update["$unset"] = bson.M{"barcode": ""}
	}

	if req.CategoryID != "" {
		if catOID, err := primitive.ObjectIDFromHex(req.CategoryID); err == nil {
			setFields["category_id"] = catOID
		}
	}

	if req.ExpiryDate != "" {
		if t, err := time.Parse("2006-01-02", req.ExpiryDate); err == nil {
			setFields["expiry_date"] = t
		}
	}

	result, err := s.db.Products().UpdateOne(ctx, bson.M{"_id": oid, "tenant_id": tenantID}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *ProductService) Delete(ctx context.Context, tenantID primitive.ObjectID, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	result, err := s.db.Products().DeleteOne(ctx, bson.M{"_id": oid, "tenant_id": tenantID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// GetLowStockProducts returns products where stock_quantity <= min_stock_level
func (s *ProductService) GetLowStockProducts(ctx context.Context, tenantID primitive.ObjectID) ([]models.Product, error) {
	filter := bson.M{
		"tenant_id": tenantID,
		"$expr":     bson.M{"$lte": []string{"$stock_quantity", "$min_stock_level"}},
	}

	cursor, err := s.db.Products().Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "stock_quantity", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err = cursor.All(ctx, &products); err != nil {
		return nil, err
	}
	if products == nil {
		products = []models.Product{}
	}
	return products, nil
}
