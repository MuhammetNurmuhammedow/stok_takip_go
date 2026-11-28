package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func Connect(uri, dbName string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}

	log.Println("✅ MongoDB connected successfully")

	db := &MongoDB{
		Client: client,
		DB:     client.Database(dbName),
	}
	return db, nil
}

func (m *MongoDB) Disconnect() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = m.Client.Disconnect(ctx)
}

// Collection getters
func (m *MongoDB) Tenants() *mongo.Collection      { return m.DB.Collection("tenants") }
func (m *MongoDB) Users() *mongo.Collection         { return m.DB.Collection("users") }
func (m *MongoDB) Suppliers() *mongo.Collection     { return m.DB.Collection("suppliers") }
func (m *MongoDB) Categories() *mongo.Collection    { return m.DB.Collection("categories") }
func (m *MongoDB) Products() *mongo.Collection      { return m.DB.Collection("products") }
func (m *MongoDB) Customers() *mongo.Collection     { return m.DB.Collection("customers") }
func (m *MongoDB) Sales() *mongo.Collection         { return m.DB.Collection("sales") }
func (m *MongoDB) SalePayments() *mongo.Collection  { return m.DB.Collection("sale_payments") }
func (m *MongoDB) Purchases() *mongo.Collection     { return m.DB.Collection("purchases") }
func (m *MongoDB) Expenses() *mongo.Collection      { return m.DB.Collection("expenses") }
func (m *MongoDB) AuditLogs() *mongo.Collection     { return m.DB.Collection("audit_logs") }

// EnsureIndexes creates required indexes for multi-tenant isolation and performance
func (m *MongoDB) EnsureIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	indexes := map[string][]mongo.IndexModel{
		"users": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "username", Value: 1}},
				Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "phone", Value: 1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "role", Value: 1}}},
		},
		"products": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "barcode", Value: 1}},
				Options: options.Index().SetUnique(true).SetSparse(true)},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "category_id", Value: 1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "name", Value: 1}}},
		},
		"categories": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "name", Value: 1}},
				Options: options.Index().SetUnique(true)},
		},
		"suppliers": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}}},
		},
		"customers": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "phone", Value: 1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}}},
		},
		"sales": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "sale_date", Value: -1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "customer_id", Value: 1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}}},
		},
		"sale_payments": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "customer_id", Value: 1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "sale_id", Value: 1}}},
		},
		"purchases": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "purchase_date", Value: -1}}},
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "supplier_id", Value: 1}}},
		},
		"expenses": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "created_at", Value: -1}}},
		},
		"audit_logs": {
			{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "created_at", Value: -1}}},
		},
		"tenants": {
			{Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true)},
		},
	}

	for col, idxModels := range indexes {
		_, err := m.DB.Collection(col).Indexes().CreateMany(ctx, idxModels)
		if err != nil {
			return fmt.Errorf("create indexes for %s: %w", col, err)
		}
	}

	log.Println("✅ MongoDB indexes ensured")
	return nil
}

// SupportsTransactions checks if MongoDB is running as a replica set
func (m *MongoDB) SupportsTransactions() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result := m.Client.Database("admin").RunCommand(ctx, bson.D{{Key: "replSetGetStatus", Value: 1}})
	return result.Err() == nil
}
