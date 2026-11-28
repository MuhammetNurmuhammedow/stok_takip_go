package services

import (
	"context"
	"log"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PurchaseService struct {
	db                  *database.MongoDB
	supportsTransactions bool
}

func NewPurchaseService(db *database.MongoDB) *PurchaseService {
	return &PurchaseService{
		db:                  db,
		supportsTransactions: db.SupportsTransactions(),
	}
}

func (s *PurchaseService) List(ctx context.Context, tenantID primitive.ObjectID, page, limit int) ([]models.Purchase, int64, error) {
	filter := bson.M{"tenant_id": tenantID}

	total, err := s.db.Purchases().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSort(bson.D{{Key: "purchase_date", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := s.db.Purchases().Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var purchases []models.Purchase
	if err = cursor.All(ctx, &purchases); err != nil {
		return nil, 0, err
	}
	if purchases == nil {
		purchases = []models.Purchase{}
	}
	return purchases, total, nil
}

func (s *PurchaseService) CreatePurchase(ctx context.Context, tenantID primitive.ObjectID, req models.PurchaseCreateRequest) (*models.Purchase, error) {
	if len(req.Items) == 0 {
		return nil, ErrNoItems
	}

	if s.supportsTransactions {
		return s.createWithTransaction(ctx, tenantID, req)
	}
	return s.createWithoutTransaction(ctx, tenantID, req)
}

func (s *PurchaseService) createWithTransaction(ctx context.Context, tenantID primitive.ObjectID, req models.PurchaseCreateRequest) (*models.Purchase, error) {
	session, err := s.db.Client.StartSession()
	if err != nil {
		return nil, err
	}
	defer session.EndSession(ctx)

	var purchase *models.Purchase
	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		var txErr error
		purchase, txErr = s.executePurchaseLogic(sessCtx, tenantID, req)
		return nil, txErr
	})
	return purchase, err
}

func (s *PurchaseService) createWithoutTransaction(ctx context.Context, tenantID primitive.ObjectID, req models.PurchaseCreateRequest) (*models.Purchase, error) {
	log.Println("⚠️  Running purchase without transaction")
	return s.executePurchaseLogic(ctx, tenantID, req)
}

func (s *PurchaseService) executePurchaseLogic(ctx context.Context, tenantID primitive.ObjectID, req models.PurchaseCreateRequest) (*models.Purchase, error) {
	if req.CashPaid < 0 {
		return nil, ErrInvalidAmount
	}

	supplierOID, err := primitive.ObjectIDFromHex(req.SupplierID)
	if err != nil {
		return nil, ErrInvalidID
	}

	// Get supplier name
	var supplier models.Supplier
	err = s.db.Suppliers().FindOne(ctx, bson.M{"_id": supplierOID, "tenant_id": tenantID}).Decode(&supplier)
	if err != nil {
		return nil, ErrNotFound
	}

	var purchaseItems []models.PurchaseItem
	var totalAmount float64

	for _, item := range req.Items {
		if item.Quantity <= 0 || item.UnitCost < 0 {
			return nil, ErrInvalidAmount
		}

		prodOID, err := primitive.ObjectIDFromHex(item.ProductID)
		if err != nil {
			return nil, ErrInvalidID
		}

		// Get product name
		var product models.Product
		err = s.db.Products().FindOne(ctx, bson.M{"_id": prodOID, "tenant_id": tenantID}).Decode(&product)
		if err != nil {
			return nil, ErrNotFound
		}

		itemSubtotal := item.UnitCost * item.Quantity

		purchaseItems = append(purchaseItems, models.PurchaseItem{
			ProductID: prodOID,
			Name:      product.Name,
			Quantity:  item.Quantity,
			UnitCost:  utils.ToDecimal128(item.UnitCost),
			Subtotal:  utils.ToDecimal128(itemSubtotal),
		})

		totalAmount += itemSubtotal

		// Increase product stock
		_, err = s.db.Products().UpdateOne(ctx,
			bson.M{"_id": prodOID, "tenant_id": tenantID},
			bson.M{
				"$inc": bson.M{"stock_quantity": item.Quantity},
				"$set": bson.M{"purchase_price": utils.ToDecimal128(item.UnitCost)},
			},
		)
		if err != nil {
			return nil, err
		}
	}

	remainingDebt := totalAmount - req.CashPaid
	if remainingDebt < 0 {
		remainingDebt = 0
	}

	purchase := models.Purchase{
		TenantID:      tenantID,
		SupplierID:    supplierOID,
		SupplierName:  supplier.Name,
		Items:         purchaseItems,
		TotalAmount:   utils.ToDecimal128(totalAmount),
		CashPaid:      utils.ToDecimal128(req.CashPaid),
		RemainingDebt: utils.ToDecimal128(remainingDebt),
		PurchaseDate:  time.Now(),
	}

	// Update supplier balance
	if remainingDebt > 0 {
		_, err = s.db.Suppliers().UpdateOne(ctx,
			bson.M{"_id": supplierOID, "tenant_id": tenantID},
			bson.M{"$inc": bson.M{"balance": utils.ToDecimal128(remainingDebt)}},
		)
		if err != nil {
			return nil, err
		}
	}

	result, err := s.db.Purchases().InsertOne(ctx, purchase)
	if err != nil {
		return nil, err
	}
	purchase.ID = result.InsertedID.(primitive.ObjectID)
	return &purchase, nil
}

// DeletePurchase reverses stock additions and supplier balance changes
func (s *PurchaseService) DeletePurchase(ctx context.Context, tenantID primitive.ObjectID, purchaseID string) error {
	oid, err := primitive.ObjectIDFromHex(purchaseID)
	if err != nil {
		return ErrInvalidID
	}

	if s.supportsTransactions {
		return s.deleteWithTransaction(ctx, tenantID, oid)
	}
	return s.deleteWithoutTransaction(ctx, tenantID, oid)
}

func (s *PurchaseService) deleteWithTransaction(ctx context.Context, tenantID, purchaseID primitive.ObjectID) error {
	session, err := s.db.Client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return nil, s.executeDeleteLogic(sessCtx, tenantID, purchaseID)
	})
	return err
}

func (s *PurchaseService) deleteWithoutTransaction(ctx context.Context, tenantID, purchaseID primitive.ObjectID) error {
	log.Println("⚠️  Running purchase delete without transaction")
	return s.executeDeleteLogic(ctx, tenantID, purchaseID)
}

func (s *PurchaseService) executeDeleteLogic(ctx context.Context, tenantID, purchaseID primitive.ObjectID) error {
	var purchase models.Purchase
	err := s.db.Purchases().FindOne(ctx, bson.M{"_id": purchaseID, "tenant_id": tenantID}).Decode(&purchase)
	if err != nil {
		return ErrNotFound
	}

	// Reverse stock for each item
	for _, item := range purchase.Items {
		_, err = s.db.Products().UpdateOne(ctx,
			bson.M{"_id": item.ProductID, "tenant_id": tenantID},
			bson.M{"$inc": bson.M{"stock_quantity": -item.Quantity}},
		)
		if err != nil {
			return err
		}
	}

	// Reverse supplier balance
	remaining := utils.FromDecimal128(purchase.RemainingDebt)
	if remaining > 0 {
		_, err = s.db.Suppliers().UpdateOne(ctx,
			bson.M{"_id": purchase.SupplierID, "tenant_id": tenantID},
			bson.M{"$inc": bson.M{"balance": utils.ToDecimal128(-remaining)}},
		)
		if err != nil {
			return err
		}
	}

	// Delete the purchase record
	_, err = s.db.Purchases().DeleteOne(ctx, bson.M{"_id": purchaseID, "tenant_id": tenantID})
	return err
}
