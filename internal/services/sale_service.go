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

type SaleService struct {
	db                  *database.MongoDB
	supportsTransactions bool
}

func NewSaleService(db *database.MongoDB) *SaleService {
	return &SaleService{
		db:                  db,
		supportsTransactions: db.SupportsTransactions(),
	}
}

func (s *SaleService) List(ctx context.Context, tenantID primitive.ObjectID, page, limit int, status string) ([]models.Sale, int64, error) {
	filter := bson.M{"tenant_id": tenantID}
	if status != "" {
		filter["status"] = status
	}

	total, err := s.db.Sales().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSort(bson.D{{Key: "sale_date", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := s.db.Sales().Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var sales []models.Sale
	if err = cursor.All(ctx, &sales); err != nil {
		return nil, 0, err
	}
	if sales == nil {
		sales = []models.Sale{}
	}
	return sales, total, nil
}

func (s *SaleService) CreateSale(ctx context.Context, tenantID, userID primitive.ObjectID, userName string, req models.SaleCreateRequest) (*models.Sale, error) {
	if len(req.Items) == 0 {
		return nil, ErrNoItems
	}

	if s.supportsTransactions {
		return s.createSaleWithTransaction(ctx, tenantID, userID, userName, req)
	}
	return s.createSaleWithoutTransaction(ctx, tenantID, userID, userName, req)
}

func (s *SaleService) createSaleWithTransaction(ctx context.Context, tenantID, userID primitive.ObjectID, userName string, req models.SaleCreateRequest) (*models.Sale, error) {
	session, err := s.db.Client.StartSession()
	if err != nil {
		return nil, err
	}
	defer session.EndSession(ctx)

	var sale *models.Sale
	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		var txErr error
		sale, txErr = s.executeSaleLogic(sessCtx, tenantID, userID, userName, req)
		return nil, txErr
	})

	return sale, err
}

func (s *SaleService) createSaleWithoutTransaction(ctx context.Context, tenantID, userID primitive.ObjectID, userName string, req models.SaleCreateRequest) (*models.Sale, error) {
	log.Println("⚠️  Running sale without transaction (standalone MongoDB)")
	return s.executeSaleLogic(ctx, tenantID, userID, userName, req)
}

func (s *SaleService) executeSaleLogic(ctx context.Context, tenantID, userID primitive.ObjectID, userName string, req models.SaleCreateRequest) (*models.Sale, error) {
	if req.CashPaid < 0 || req.CreditExtraFee < 0 {
		return nil, ErrInvalidAmount
	}

	var saleItems []models.SaleItem
	var totalSubtotal float64
	var totalProfit float64

	// Build sale items, validate stock, calculate totals
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidAmount
		}

		prodOID, err := primitive.ObjectIDFromHex(item.ProductID)
		if err != nil {
			return nil, ErrInvalidID
		}

		var product models.Product
		err = s.db.Products().FindOne(ctx, bson.M{"_id": prodOID, "tenant_id": tenantID}).Decode(&product)
		if err != nil {
			return nil, ErrNotFound
		}

		if product.StockQuantity < item.Quantity {
			return nil, ErrInsufficientStock
		}

		salePrice := utils.FromDecimal128(product.SalePrice)
		costPrice := utils.FromDecimal128(product.PurchasePrice)
		itemSubtotal := salePrice * item.Quantity
		itemProfit := (salePrice - costPrice) * item.Quantity

		saleItems = append(saleItems, models.SaleItem{
			ProductID: prodOID,
			Name:      product.Name,
			Quantity:  item.Quantity,
			UnitPrice: product.SalePrice,
			CostPrice: product.PurchasePrice,
			Subtotal:  utils.ToDecimal128(itemSubtotal),
			Profit:    utils.ToDecimal128(itemProfit),
		})

		totalSubtotal += itemSubtotal
		totalProfit += itemProfit

		// Decrement stock atomically only if sufficient stock remains
		res, err := s.db.Products().UpdateOne(ctx,
			bson.M{
				"_id":            prodOID,
				"tenant_id":      tenantID,
				"stock_quantity": bson.M{"$gte": item.Quantity},
			},
			bson.M{"$inc": bson.M{"stock_quantity": -item.Quantity}},
		)
		if err != nil {
			return nil, err
		}
		if res.MatchedCount == 0 {
			return nil, ErrInsufficientStock
		}
	}

	totalAmount := totalSubtotal + req.CreditExtraFee
	creditAmount := totalAmount - req.CashPaid
	if creditAmount < 0 {
		creditAmount = 0
	}

	if creditAmount > 0 && req.CustomerID == "" {
		return nil, ErrCustomerRequired
	}

	sale := models.Sale{
		TenantID:        tenantID,
		Items:           saleItems,
		Subtotal:        utils.ToDecimal128(totalSubtotal),
		CreditExtraFee:  utils.ToDecimal128(req.CreditExtraFee),
		TotalAmount:     utils.ToDecimal128(totalAmount),
		TotalProfit:     utils.ToDecimal128(totalProfit),
		CashPaid:        utils.ToDecimal128(req.CashPaid),
		CreditAmount:    utils.ToDecimal128(creditAmount),
		RemainingCredit: utils.ToDecimal128(creditAmount),
		SoldBy:          userID,
		SoldByName:      userName,
		Status:          models.SaleStatusCompleted,
		SaleDate:        time.Now(),
	}

	// Attach customer when specified and update credit balance if credit sale
	if req.CustomerID != "" {
		custOID, err := primitive.ObjectIDFromHex(req.CustomerID)
		if err != nil {
			return nil, ErrInvalidID
		}

		var customer models.Customer
		if err := s.db.Customers().FindOne(ctx, bson.M{"_id": custOID, "tenant_id": tenantID}).Decode(&customer); err != nil {
			return nil, ErrNotFound
		}
		sale.CustomerID = &custOID
		sale.CustomerName = customer.Name

		if creditAmount > 0 {
			_, err = s.db.Customers().UpdateOne(ctx,
				bson.M{"_id": custOID, "tenant_id": tenantID},
				bson.M{"$inc": bson.M{"total_credit_balance": utils.ToDecimal128(creditAmount)}},
			)
			if err != nil {
				return nil, err
			}
		}
	}

	result, err := s.db.Sales().InsertOne(ctx, sale)
	if err != nil {
		return nil, err
	}
	sale.ID = result.InsertedID.(primitive.ObjectID)
	return &sale, nil
}

// RefundSale cancels a sale, restores stock, and reverses customer credit
func (s *SaleService) RefundSale(ctx context.Context, tenantID primitive.ObjectID, saleID string) error {
	oid, err := primitive.ObjectIDFromHex(saleID)
	if err != nil {
		return ErrInvalidID
	}

	if s.supportsTransactions {
		return s.refundWithTransaction(ctx, tenantID, oid)
	}
	return s.refundWithoutTransaction(ctx, tenantID, oid)
}

func (s *SaleService) refundWithTransaction(ctx context.Context, tenantID, saleID primitive.ObjectID) error {
	session, err := s.db.Client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return nil, s.executeRefundLogic(sessCtx, tenantID, saleID)
	})
	return err
}

func (s *SaleService) refundWithoutTransaction(ctx context.Context, tenantID, saleID primitive.ObjectID) error {
	log.Println("⚠️  Running refund without transaction (standalone MongoDB)")
	return s.executeRefundLogic(ctx, tenantID, saleID)
}

func (s *SaleService) executeRefundLogic(ctx context.Context, tenantID, saleID primitive.ObjectID) error {
	var sale models.Sale
	err := s.db.Sales().FindOne(ctx, bson.M{"_id": saleID, "tenant_id": tenantID}).Decode(&sale)
	if err != nil {
		return ErrNotFound
	}

	if sale.Status != models.SaleStatusCompleted {
		return ErrSaleAlreadyCancelled
	}

	// Restore stock for each item
	for _, item := range sale.Items {
		_, err = s.db.Products().UpdateOne(ctx,
			bson.M{"_id": item.ProductID, "tenant_id": tenantID},
			bson.M{"$inc": bson.M{"stock_quantity": item.Quantity}},
		)
		if err != nil {
			return err
		}
	}

	// Reverse customer credit if applicable
	if sale.CustomerID != nil {
		remaining := utils.FromDecimal128(sale.RemainingCredit)
		if remaining > 0 {
			_, err = s.db.Customers().UpdateOne(ctx,
				bson.M{"_id": sale.CustomerID, "tenant_id": tenantID},
				bson.M{"$inc": bson.M{"total_credit_balance": utils.ToDecimal128(-remaining)}},
			)
			if err != nil {
				return err
			}
		}
	}

	// Mark sale as cancelled atomically and clear remaining credit
	res, err := s.db.Sales().UpdateOne(ctx,
		bson.M{"_id": saleID, "tenant_id": tenantID, "status": models.SaleStatusCompleted},
		bson.M{"$set": bson.M{
			"status":           models.SaleStatusCancelled,
			"remaining_credit": utils.DecimalZero(),
		}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrSaleAlreadyCancelled
	}
	return nil
}

// GetSaleByID returns a single sale
func (s *SaleService) GetSaleByID(ctx context.Context, tenantID, saleID primitive.ObjectID) (*models.Sale, error) {
	var sale models.Sale
	err := s.db.Sales().FindOne(ctx, bson.M{"_id": saleID, "tenant_id": tenantID}).Decode(&sale)
	if err != nil {
		return nil, ErrNotFound
	}
	return &sale, nil
}
