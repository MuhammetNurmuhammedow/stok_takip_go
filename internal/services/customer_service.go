package services

import (
	"context"
	"log"
	"regexp"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CustomerService struct {
	db                  *database.MongoDB
	supportsTransactions bool
}

func NewCustomerService(db *database.MongoDB) *CustomerService {
	return &CustomerService{
		db:                  db,
		supportsTransactions: db.SupportsTransactions(),
	}
}

func (s *CustomerService) List(ctx context.Context, tenantID primitive.ObjectID, search string, page, limit int) ([]models.Customer, int64, error) {
	filter := bson.M{"tenant_id": tenantID}
	if search != "" {
		escaped := regexp.QuoteMeta(search)
		filter["$or"] = bson.A{
			bson.M{"name": bson.M{"$regex": escaped, "$options": "i"}},
			bson.M{"phone": bson.M{"$regex": escaped, "$options": "i"}},
		}
	}

	total, err := s.db.Customers().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := s.db.Customers().Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var customers []models.Customer
	if err = cursor.All(ctx, &customers); err != nil {
		return nil, 0, err
	}
	if customers == nil {
		customers = []models.Customer{}
	}
	return customers, total, nil
}

func (s *CustomerService) GetByID(ctx context.Context, tenantID, customerID primitive.ObjectID) (*models.Customer, error) {
	var customer models.Customer
	err := s.db.Customers().FindOne(ctx, bson.M{"_id": customerID, "tenant_id": tenantID}).Decode(&customer)
	if err != nil {
		return nil, ErrNotFound
	}
	return &customer, nil
}

func (s *CustomerService) Create(ctx context.Context, tenantID primitive.ObjectID, name, phone, address string) (*models.Customer, error) {
	customer := models.Customer{
		TenantID:           tenantID,
		Name:               name,
		Phone:              phone,
		Address:            address,
		TotalCreditBalance: utils.DecimalZero(),
		CreatedAt:          time.Now(),
	}

	result, err := s.db.Customers().InsertOne(ctx, customer)
	if err != nil {
		return nil, err
	}
	customer.ID = result.InsertedID.(primitive.ObjectID)
	return &customer, nil
}

func (s *CustomerService) Update(ctx context.Context, tenantID primitive.ObjectID, id, name, phone, address string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	result, err := s.db.Customers().UpdateOne(ctx,
		bson.M{"_id": oid, "tenant_id": tenantID},
		bson.M{"$set": bson.M{"name": name, "phone": phone, "address": address}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// CollectPayment implements FIFO credit collection
// Distributes payment starting from the oldest unpaid sale
func (s *CustomerService) CollectPayment(ctx context.Context, tenantID, customerID, collectedBy primitive.ObjectID, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if s.supportsTransactions {
		return s.collectWithTransaction(ctx, tenantID, customerID, collectedBy, amount)
	}
	return s.collectWithoutTransaction(ctx, tenantID, customerID, collectedBy, amount)
}

func (s *CustomerService) collectWithTransaction(ctx context.Context, tenantID, customerID, collectedBy primitive.ObjectID, amount float64) error {
	session, err := s.db.Client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return nil, s.executeCollectLogic(sessCtx, tenantID, customerID, collectedBy, amount)
	})
	return err
}

func (s *CustomerService) collectWithoutTransaction(ctx context.Context, tenantID, customerID, collectedBy primitive.ObjectID, amount float64) error {
	log.Println("⚠️  Running payment collection without transaction")
	return s.executeCollectLogic(ctx, tenantID, customerID, collectedBy, amount)
}

func (s *CustomerService) executeCollectLogic(ctx context.Context, tenantID, customerID, collectedBy primitive.ObjectID, amount float64) error {
	// Verify customer exists within tenant
	var customer models.Customer
	if err := s.db.Customers().FindOne(ctx, bson.M{"_id": customerID, "tenant_id": tenantID}).Decode(&customer); err != nil {
		return ErrNotFound
	}

	// Find oldest unpaid sales for this customer (FIFO)
	cursor, err := s.db.Sales().Find(ctx,
		bson.M{
			"tenant_id":        tenantID,
			"customer_id":      customerID,
			"status":           models.SaleStatusCompleted,
			"remaining_credit": bson.M{"$gt": utils.ToDecimal128(0)},
		},
		options.Find().SetSort(bson.D{{Key: "sale_date", Value: 1}}),
	)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	remaining := amount

	for cursor.Next(ctx) && remaining > 0 {
		var sale models.Sale
		if err := cursor.Decode(&sale); err != nil {
			continue
		}

		saleRemaining := utils.FromDecimal128(sale.RemainingCredit)
		if saleRemaining <= 0 {
			continue
		}

		payForThisSale := remaining
		if payForThisSale > saleRemaining {
			payForThisSale = saleRemaining
		}

		newRemaining := saleRemaining - payForThisSale

		// Update sale's remaining credit
		_, err = s.db.Sales().UpdateOne(ctx,
			bson.M{"_id": sale.ID, "tenant_id": tenantID},
			bson.M{"$set": bson.M{"remaining_credit": utils.ToDecimal128(newRemaining)}},
		)
		if err != nil {
			return err
		}

		// Create payment record
		payment := models.SalePayment{
			TenantID:    tenantID,
			SaleID:      sale.ID,
			CustomerID:  customerID,
			Amount:      utils.ToDecimal128(payForThisSale),
			CollectedBy: collectedBy,
			PaymentDate: time.Now(),
		}
		_, err = s.db.SalePayments().InsertOne(ctx, payment)
		if err != nil {
			return err
		}

		remaining -= payForThisSale
	}

	paidAmount := amount - remaining
	if paidAmount <= 0 {
		return ErrNoUnpaidCredit
	}

	// Update customer's total credit balance
	_, err = s.db.Customers().UpdateOne(ctx,
		bson.M{"_id": customerID, "tenant_id": tenantID},
		bson.M{"$inc": bson.M{"total_credit_balance": utils.ToDecimal128(-paidAmount)}},
	)
	return err
}

// GetCustomerSales returns sales for a specific customer
func (s *CustomerService) GetCustomerSales(ctx context.Context, tenantID, customerID primitive.ObjectID) ([]models.Sale, error) {
	cursor, err := s.db.Sales().Find(ctx,
		bson.M{"tenant_id": tenantID, "customer_id": customerID},
		options.Find().SetSort(bson.D{{Key: "sale_date", Value: -1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var sales []models.Sale
	if err = cursor.All(ctx, &sales); err != nil {
		return nil, err
	}
	if sales == nil {
		sales = []models.Sale{}
	}
	return sales, nil
}

// GetCustomerPayments returns payment history for a customer
func (s *CustomerService) GetCustomerPayments(ctx context.Context, tenantID, customerID primitive.ObjectID) ([]models.SalePayment, error) {
	cursor, err := s.db.SalePayments().Find(ctx,
		bson.M{"tenant_id": tenantID, "customer_id": customerID},
		options.Find().SetSort(bson.D{{Key: "payment_date", Value: -1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var payments []models.SalePayment
	if err = cursor.All(ctx, &payments); err != nil {
		return nil, err
	}
	if payments == nil {
		payments = []models.SalePayment{}
	}
	return payments, nil
}
