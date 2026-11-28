package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"stok_takip_go/internal/config"
	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.MongoURI, cfg.DBName)
	if err != nil {
		log.Fatalf("❌ MongoDB bağlantı hatası: %v", err)
	}
	defer db.Disconnect()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("🌱 Gerçekçi test verileri ekleniyor...")

	// 0. Clean up any previous demo tenant data cleanly
	oldCursor, err := db.Tenants().Find(ctx, bson.M{"name": "Gülşat Süpermarket"})
	if err == nil {
		var oldTenants []models.Tenant
		if err := oldCursor.All(ctx, &oldTenants); err == nil && len(oldTenants) > 0 {
			oldIDs := make([]primitive.ObjectID, 0, len(oldTenants))
			for _, t := range oldTenants {
				oldIDs = append(oldIDs, t.ID)
			}
			tenantFilter := bson.M{"tenant_id": bson.M{"$in": oldIDs}}
			_, _ = db.Users().DeleteMany(ctx, tenantFilter)
			_, _ = db.Categories().DeleteMany(ctx, tenantFilter)
			_, _ = db.Suppliers().DeleteMany(ctx, tenantFilter)
			_, _ = db.Products().DeleteMany(ctx, tenantFilter)
			_, _ = db.Customers().DeleteMany(ctx, tenantFilter)
			_, _ = db.Sales().DeleteMany(ctx, tenantFilter)
			_, _ = db.SalePayments().DeleteMany(ctx, tenantFilter)
			_, _ = db.Purchases().DeleteMany(ctx, tenantFilter)
			_, _ = db.Expenses().DeleteMany(ctx, tenantFilter)
			_, _ = db.AuditLogs().DeleteMany(ctx, tenantFilter)
			_, _ = db.Tenants().DeleteMany(ctx, bson.M{"_id": bson.M{"$in": oldIDs}})
		}
		_ = oldCursor.Close(ctx)
	}

	// 1. Create Demo Tenant
	tenantID := primitive.NewObjectID()
	tenant := models.Tenant{
		ID:             tenantID,
		Name:           "Gülşat Süpermarket",
		IsActive:       true,
		LicenseEndDate: time.Now().AddDate(1, 0, 0), // 1 yıl lisans
		CreatedAt:      time.Now(),
	}

	_, err = db.Tenants().InsertOne(ctx, tenant)
	if err != nil {
		log.Fatalf("Tenant oluşturulamadı: %v", err)
	}
	fmt.Println("✅ Tenant oluşturuldu: Gülşat Süpermarket")

	// 2. Create Users
	hashPass, _ := bcrypt.GenerateFromPassword([]byte("pass123"), bcrypt.DefaultCost)

	users := []interface{}{
		models.User{
			ID:           primitive.NewObjectID(),
			TenantID:     tenantID,
			Username:     "gulsat_admin",
			PasswordHash: string(hashPass),
			Name:         "Gülşat Hanım (Market Sahibi)",
			Phone:        "+993 65 111111",
			Role:         models.RoleStoreAdmin,
			CreatedAt:    time.Now(),
		},
		models.User{
			ID:           primitive.NewObjectID(),
			TenantID:     tenantID,
			Username:     "kasiyer1",
			PasswordHash: string(hashPass),
			Name:         "Merve Kasiyer",
			Phone:        "+993 65 222222",
			Role:         models.RoleSeller,
			CreatedAt:    time.Now(),
		},
	}

	_, _ = db.Users().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, err = db.Users().InsertMany(ctx, users)
	if err != nil {
		log.Fatalf("Kullanıcılar eklenemedi: %v", err)
	}
	fmt.Println("✅ Kullanıcılar eklendi (gulsat_admin / kasiyer1, şifre: pass123)")

	// 3. Create Categories
	catGidaID := primitive.NewObjectID()
	catIcecekID := primitive.NewObjectID()
	catTemizlikID := primitive.NewObjectID()
	catTatliID := primitive.NewObjectID()

	categories := []interface{}{
		models.Category{ID: catGidaID, TenantID: tenantID, Name: "Gıda & Temel Gıda", CreatedAt: time.Now()},
		models.Category{ID: catIcecekID, TenantID: tenantID, Name: "İçecekler", CreatedAt: time.Now()},
		models.Category{ID: catTemizlikID, TenantID: tenantID, Name: "Temizlik & Hijyen", CreatedAt: time.Now()},
		models.Category{ID: catTatliID, TenantID: tenantID, Name: "Atıştırmalık & Tatlı", CreatedAt: time.Now()},
	}

	_, _ = db.Categories().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Categories().InsertMany(ctx, categories)
	fmt.Println("✅ Kategoriler eklendi")

	// 4. Create Suppliers
	supGidaID := primitive.NewObjectID()
	supIcecekID := primitive.NewObjectID()

	suppliers := []interface{}{
		models.Supplier{
			ID:        supGidaID,
			TenantID:  tenantID,
			Name:      "Özlem Gıda Dağıtım A.Ş.",
			Phone:     "+993 61 998877",
			Address:   "Aşgabat Sanayi Bölgesi No:4",
			Balance:   utils.ToDecimal128(1450.50),
			CreatedAt: time.Now(),
		},
		models.Supplier{
			ID:        supIcecekID,
			TenantID:  tenantID,
			Name:      "Doğan İçecek & Lojistik",
			Phone:     "+993 61 334455",
			Address:   "Aşgabat Lojistik Merkezi",
			Balance:   utils.ToDecimal128(0.0),
			CreatedAt: time.Now(),
		},
	}

	_, _ = db.Suppliers().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Suppliers().InsertMany(ctx, suppliers)
	fmt.Println("✅ Tedarikçiler eklendi")

	// 5. Create Products
	pSutID := primitive.NewObjectID()
	pCayID := primitive.NewObjectID()
	pUnID := primitive.NewObjectID()
	pKolaID := primitive.NewObjectID()
	pDeterjanID := primitive.NewObjectID()
	pCikolataID := primitive.NewObjectID()

	products := []interface{}{
		models.Product{
			ID:            pSutID,
			TenantID:      tenantID,
			CategoryID:    catGidaID,
			Name:          "Tam Yağlı Süt 1L",
			Barcode:       "8690504011111",
			PurchasePrice: utils.ToDecimal128(14.50),
			SalePrice:     utils.ToDecimal128(22.00),
			StockQuantity: 4.0, // Critical stock!
			MinStockLevel: 10.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
		models.Product{
			ID:            pCayID,
			TenantID:      tenantID,
			CategoryID:    catGidaID,
			Name:          "Rize Siyah Çay 1000g",
			Barcode:       "8690504022222",
			PurchasePrice: utils.ToDecimal128(85.00),
			SalePrice:     utils.ToDecimal128(125.00),
			StockQuantity: 45.0, // Adequate
			MinStockLevel: 5.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
		models.Product{
			ID:            pUnID,
			TenantID:      tenantID,
			CategoryID:    catGidaID,
			Name:          "Buğday Unu 5kg",
			Barcode:       "8690504033333",
			PurchasePrice: utils.ToDecimal128(60.00),
			SalePrice:     utils.ToDecimal128(95.00),
			StockQuantity: 0.0, // Out of stock!
			MinStockLevel: 8.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
		models.Product{
			ID:            pKolaID,
			TenantID:      tenantID,
			CategoryID:    catIcecekID,
			Name:          "Gazlı İçecek 2.5L",
			Barcode:       "8690504044444",
			PurchasePrice: utils.ToDecimal128(20.00),
			SalePrice:     utils.ToDecimal128(32.50),
			StockQuantity: 60.0,
			MinStockLevel: 12.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
		models.Product{
			ID:            pDeterjanID,
			TenantID:      tenantID,
			CategoryID:    catTemizlikID,
			Name:          "Matik Deterjan 4kg",
			Barcode:       "8690504055555",
			PurchasePrice: utils.ToDecimal128(110.00),
			SalePrice:     utils.ToDecimal128(175.00),
			StockQuantity: 18.0,
			MinStockLevel: 5.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
		models.Product{
			ID:            pCikolataID,
			TenantID:      tenantID,
			CategoryID:    catTatliID,
			Name:          "Sütlü Çikolata 100g",
			Barcode:       "8690504066666",
			PurchasePrice: utils.ToDecimal128(8.00),
			SalePrice:     utils.ToDecimal128(15.00),
			StockQuantity: 120.0,
			MinStockLevel: 20.0,
			Unit:          "adet",
			CreatedAt:     time.Now(),
		},
	}

	_, _ = db.Products().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Products().InsertMany(ctx, products)
	fmt.Println("✅ Ürünler eklendi (Barkodlu & stok seviyeli)")

	// 6. Create Customers (with Veresiye borç)
	cAhmetID := primitive.NewObjectID()
	cMuratID := primitive.NewObjectID()
	cOgulcanID := primitive.NewObjectID()

	// Customer user account for portal login
	custUser := models.User{
		ID:           primitive.NewObjectID(),
		TenantID:     tenantID,
		Username:     "ahmet_musteri",
		PasswordHash: string(hashPass),
		Name:         "Ahmet Yılmaz",
		Phone:        "+993 65 778899",
		Role:         models.RoleCustomer,
		CreatedAt:    time.Now(),
	}
	_, _ = db.Users().InsertOne(ctx, custUser)

	customers := []interface{}{
		models.Customer{
			ID:                 cAhmetID,
			TenantID:           tenantID,
			UserID:             &custUser.ID,
			Name:               "Ahmet Yılmaz",
			Phone:              "+993 65 778899",
			Address:            "Aşgabat, 10. Etap 45. Binalar D:12",
			TotalCreditBalance: utils.ToDecimal128(285.50), // Debt!
			CreatedAt:          time.Now(),
		},
		models.Customer{
			ID:                 cMuratID,
			TenantID:           tenantID,
			Name:               "Murat Durmaz",
			Phone:              "+993 64 554433",
			Address:            "Aşgabat, Köşi mahallesi No:8",
			TotalCreditBalance: utils.ToDecimal128(120.00), // Debt!
			CreatedAt:          time.Now(),
		},
		models.Customer{
			ID:                 cOgulcanID,
			TenantID:           tenantID,
			Name:               "Oğulcan Berdiyev",
			Phone:              "+993 62 112233",
			Address:            "Aşgabat, Parahat 2",
			TotalCreditBalance: utils.ToDecimal128(0.0), // No debt
			CreatedAt:          time.Now(),
		},
	}

	_, _ = db.Customers().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Customers().InsertMany(ctx, customers)
	fmt.Println("✅ Müşteriler ve Veresiye Borçları eklendi (Müşteri Portalı Hesabı: ahmet_musteri / pass123)")

	// 7. Create Demo Sales (Past Sales & Veresiye Records)
	kasiyerID := users[1].(models.User).ID

	sales := []interface{}{
		models.Sale{
			ID:           primitive.NewObjectID(),
			TenantID:     tenantID,
			CustomerID:   &cAhmetID,
			CustomerName: "Ahmet Yılmaz",
			SoldBy:       kasiyerID,
			SoldByName:   "Merve Kasiyer",
			Items: []models.SaleItem{
				{ProductID: pCayID, Name: "Rize Siyah Çay 1000g", Quantity: 2, UnitPrice: utils.ToDecimal128(125.00), CostPrice: utils.ToDecimal128(85.00), Subtotal: utils.ToDecimal128(250.00), Profit: utils.ToDecimal128(80.00)},
				{ProductID: pSutID, Name: "Tam Yağlı Süt 1L", Quantity: 2, UnitPrice: utils.ToDecimal128(22.00), CostPrice: utils.ToDecimal128(14.50), Subtotal: utils.ToDecimal128(44.00), Profit: utils.ToDecimal128(15.00)},
			},
			Subtotal:        utils.ToDecimal128(294.00),
			CreditExtraFee:  utils.ToDecimal128(0.0),
			TotalAmount:     utils.ToDecimal128(294.00),
			TotalProfit:     utils.ToDecimal128(95.00),
			CashPaid:        utils.ToDecimal128(100.00),
			CreditAmount:    utils.ToDecimal128(194.00),
			RemainingCredit: utils.ToDecimal128(194.00),
			Status:          models.SaleStatusCompleted,
			SaleDate:        time.Now().Add(-48 * time.Hour),
		},
		models.Sale{
			ID:           primitive.NewObjectID(),
			TenantID:     tenantID,
			CustomerID:   &cAhmetID,
			CustomerName: "Ahmet Yılmaz",
			SoldBy:       kasiyerID,
			SoldByName:   "Merve Kasiyer",
			Items: []models.SaleItem{
				{ProductID: pDeterjanID, Name: "Matik Deterjan 4kg", Quantity: 1, UnitPrice: utils.ToDecimal128(175.00), CostPrice: utils.ToDecimal128(110.00), Subtotal: utils.ToDecimal128(175.00), Profit: utils.ToDecimal128(65.00)},
			},
			Subtotal:        utils.ToDecimal128(175.00),
			CreditExtraFee:  utils.ToDecimal128(0.0),
			TotalAmount:     utils.ToDecimal128(175.00),
			TotalProfit:     utils.ToDecimal128(65.00),
			CashPaid:        utils.ToDecimal128(83.50),
			CreditAmount:    utils.ToDecimal128(91.50),
			RemainingCredit: utils.ToDecimal128(91.50),
			Status:          models.SaleStatusCompleted,
			SaleDate:        time.Now().Add(-24 * time.Hour),
		},
		models.Sale{
			ID:           primitive.NewObjectID(),
			TenantID:     tenantID,
			CustomerID:   &cMuratID,
			CustomerName: "Murat Durmaz",
			SoldBy:       kasiyerID,
			SoldByName:   "Merve Kasiyer",
			Items: []models.SaleItem{
				{ProductID: pUnID, Name: "Buğday Unu 5kg", Quantity: 1, UnitPrice: utils.ToDecimal128(95.00), CostPrice: utils.ToDecimal128(60.00), Subtotal: utils.ToDecimal128(95.00), Profit: utils.ToDecimal128(35.00)},
				{ProductID: pCikolataID, Name: "Sütlü Çikolata 100g", Quantity: 2, UnitPrice: utils.ToDecimal128(15.00), CostPrice: utils.ToDecimal128(8.00), Subtotal: utils.ToDecimal128(30.00), Profit: utils.ToDecimal128(14.00)},
			},
			Subtotal:        utils.ToDecimal128(125.00),
			CreditExtraFee:  utils.ToDecimal128(0.0),
			TotalAmount:     utils.ToDecimal128(125.00),
			TotalProfit:     utils.ToDecimal128(49.00),
			CashPaid:        utils.ToDecimal128(5.00),
			CreditAmount:    utils.ToDecimal128(120.00),
			RemainingCredit: utils.ToDecimal128(120.00),
			Status:          models.SaleStatusCompleted,
			SaleDate:        time.Now().Add(-12 * time.Hour),
		},
	}

	_, _ = db.Sales().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Sales().InsertMany(ctx, sales)
	fmt.Println("✅ Geçmiş satışlar ve Veresiye kayıtları eklendi")

	// 8. Create Demo Expenses
	adminID := users[0].(models.User).ID

	expenses := []interface{}{
		models.Expense{
			ID:          primitive.NewObjectID(),
			TenantID:    tenantID,
			Category:    "Kira",
			Description: "Ağustos Ayı Dükkan Kirası",
			Amount:      utils.ToDecimal128(2500.00),
			CreatedBy:   adminID,
			CreatedAt:   time.Now().Add(-72 * time.Hour),
		},
		models.Expense{
			ID:          primitive.NewObjectID(),
			TenantID:    tenantID,
			Category:    "Elektrik",
			Description: "Elektrik Faturası Ödemesi",
			Amount:      utils.ToDecimal128(320.00),
			CreatedBy:   adminID,
			CreatedAt:   time.Now().Add(-24 * time.Hour),
		},
	}

	_, _ = db.Expenses().DeleteMany(ctx, bson.M{"tenant_id": tenantID})
	_, _ = db.Expenses().InsertMany(ctx, expenses)
	fmt.Println("✅ İşletme giderleri eklendi")

	fmt.Println("\n🎉 TÜM GERÇEKÇİ DEMO VERİLER BAŞARIYLA YÜKLENDİ!")
	fmt.Println("--------------------------------------------------")
	fmt.Println("🔑 Giriş Bilgileri:")
	fmt.Println("1) Super Admin (Sistem Sahibi):  username: admin         password: admin123")
	fmt.Println("2) Market Sahibi (Store Admin):  username: gulsat_admin  password: pass123")
	fmt.Println("3) Kasiyer (Seller):             username: kasiyer1      password: pass123")
	fmt.Println("4) Müşteri Portalı (Customer):   username: ahmet_musteri password: pass123")
	fmt.Println("--------------------------------------------------")
}
