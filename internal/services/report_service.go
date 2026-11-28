package services

import (
	"context"
	"time"

	"stok_takip_go/internal/database"
	"stok_takip_go/internal/models"
	"stok_takip_go/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ReportService struct {
	db *database.MongoDB
}

func NewReportService(db *database.MongoDB) *ReportService {
	return &ReportService{db: db}
}

type DashboardReport struct {
	TodayRevenue     float64           `json:"today_revenue"`
	WeekRevenue      float64           `json:"week_revenue"`
	MonthRevenue     float64           `json:"month_revenue"`
	TodayProfit      float64           `json:"today_profit"`
	WeekProfit       float64           `json:"week_profit"`
	MonthProfit      float64           `json:"month_profit"`
	TodaySalesCount  int64             `json:"today_sales_count"`
	TotalProducts    int64             `json:"total_products"`
	TotalCustomers   int64             `json:"total_customers"`
	TotalCredit      float64           `json:"total_credit"`
	TotalExpenses    float64           `json:"total_expenses_month"`
	CashInRegister   float64           `json:"cash_in_register"`
	LowStockCount    int64             `json:"low_stock_count"`
	LowStockProducts []models.Product  `json:"low_stock_products"`
	TopProducts      []TopProduct      `json:"top_products"`
}

type TopProduct struct {
	ProductID primitive.ObjectID `json:"product_id"`
	Name      string             `json:"name"`
	Quantity  float64            `json:"total_quantity"`
	Revenue   float64            `json:"total_revenue"`
}

func (s *ReportService) GetDashboard(ctx context.Context, tenantID primitive.ObjectID) (*DashboardReport, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekStart := todayStart.AddDate(0, 0, -int(now.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	report := &DashboardReport{}

	// Today's revenue and profit
	todayRev, todayProfit, todayCnt := s.getRevenueAndProfit(ctx, tenantID, todayStart, now)
	report.TodayRevenue = todayRev
	report.TodayProfit = todayProfit
	report.TodaySalesCount = todayCnt

	// Weekly
	weekRev, weekProfit, _ := s.getRevenueAndProfit(ctx, tenantID, weekStart, now)
	report.WeekRevenue = weekRev
	report.WeekProfit = weekProfit

	// Monthly
	monthRev, monthProfit, _ := s.getRevenueAndProfit(ctx, tenantID, monthStart, now)
	report.MonthRevenue = monthRev
	report.MonthProfit = monthProfit

	// Total counts
	report.TotalProducts, _ = s.db.Products().CountDocuments(ctx, bson.M{"tenant_id": tenantID})
	report.TotalCustomers, _ = s.db.Customers().CountDocuments(ctx, bson.M{"tenant_id": tenantID})

	// Total outstanding credit
	report.TotalCredit = s.getTotalCredit(ctx, tenantID)

	// Monthly expenses
	report.TotalExpenses = s.getMonthlyExpenses(ctx, tenantID, monthStart, now)

	// Cash in register: monthly cash paid on sales + monthly credit collections - monthly expenses
	monthCashSales := s.getMonthlyCashSales(ctx, tenantID, monthStart, now)
	monthCollections := s.getMonthlyPaymentCollections(ctx, tenantID, monthStart, now)
	report.CashInRegister = monthCashSales + monthCollections - report.TotalExpenses

	// Low stock
	lowStockFilter := bson.M{
		"tenant_id": tenantID,
		"$expr":     bson.M{"$lte": []string{"$stock_quantity", "$min_stock_level"}},
	}
	report.LowStockCount, _ = s.db.Products().CountDocuments(ctx, lowStockFilter)

	cursor, _ := s.db.Products().Find(ctx, lowStockFilter, options.Find().SetLimit(10))
	if cursor != nil {
		defer cursor.Close(ctx)
		var products []models.Product
		_ = cursor.All(ctx, &products)
		if products == nil {
			products = []models.Product{}
		}
		report.LowStockProducts = products
	} else {
		report.LowStockProducts = []models.Product{}
	}

	// Top products (this month)
	report.TopProducts = s.getTopProducts(ctx, tenantID, monthStart, now)

	return report, nil
}

func (s *ReportService) getRevenueAndProfit(ctx context.Context, tenantID primitive.ObjectID, from, to time.Time) (float64, float64, int64) {
	pipeline := []bson.M{
		{"$match": bson.M{
			"tenant_id": tenantID,
			"status":    models.SaleStatusCompleted,
			"sale_date": bson.M{"$gte": from, "$lte": to},
		}},
		{"$group": bson.M{
			"_id":          nil,
			"total_amount": bson.M{"$sum": "$total_amount"},
			"total_profit": bson.M{"$sum": "$total_profit"},
			"count":        bson.M{"$sum": 1},
		}},
	}

	cursor, err := s.db.Sales().Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, 0
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		return 0, 0, 0
	}

	r := results[0]
	revenue := toFloat64(r["total_amount"])
	profit := toFloat64(r["total_profit"])
	count := toInt64(r["count"])

	return revenue, profit, count
}

func (s *ReportService) getTotalCredit(ctx context.Context, tenantID primitive.ObjectID) float64 {
	pipeline := []bson.M{
		{"$match": bson.M{"tenant_id": tenantID}},
		{"$group": bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$total_credit_balance"},
		}},
	}

	cursor, err := s.db.Customers().Aggregate(ctx, pipeline)
	if err != nil {
		return 0
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		return 0
	}
	return toFloat64(results[0]["total"])
}

func (s *ReportService) getMonthlyExpenses(ctx context.Context, tenantID primitive.ObjectID, from, to time.Time) float64 {
	pipeline := []bson.M{
		{"$match": bson.M{
			"tenant_id":  tenantID,
			"created_at": bson.M{"$gte": from, "$lte": to},
		}},
		{"$group": bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$amount"},
		}},
	}

	cursor, err := s.db.Expenses().Aggregate(ctx, pipeline)
	if err != nil {
		return 0
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		return 0
	}
	return toFloat64(results[0]["total"])
}

func (s *ReportService) getMonthlyCashSales(ctx context.Context, tenantID primitive.ObjectID, from, to time.Time) float64 {
	pipeline := []bson.M{
		{"$match": bson.M{
			"tenant_id": tenantID,
			"status":    models.SaleStatusCompleted,
			"sale_date": bson.M{"$gte": from, "$lte": to},
		}},
		{"$group": bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$cash_paid"},
		}},
	}

	cursor, err := s.db.Sales().Aggregate(ctx, pipeline)
	if err != nil {
		return 0
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		return 0
	}
	return toFloat64(results[0]["total"])
}

func (s *ReportService) getMonthlyPaymentCollections(ctx context.Context, tenantID primitive.ObjectID, from, to time.Time) float64 {
	pipeline := []bson.M{
		{"$match": bson.M{
			"tenant_id":    tenantID,
			"payment_date": bson.M{"$gte": from, "$lte": to},
		}},
		{"$group": bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$amount"},
		}},
	}

	cursor, err := s.db.SalePayments().Aggregate(ctx, pipeline)
	if err != nil {
		return 0
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		return 0
	}
	return toFloat64(results[0]["total"])
}

func (s *ReportService) getTopProducts(ctx context.Context, tenantID primitive.ObjectID, from, to time.Time) []TopProduct {
	pipeline := []bson.M{
		{"$match": bson.M{
			"tenant_id": tenantID,
			"status":    models.SaleStatusCompleted,
			"sale_date": bson.M{"$gte": from, "$lte": to},
		}},
		{"$unwind": "$items"},
		{"$group": bson.M{
			"_id":            "$items.product_id",
			"name":           bson.M{"$first": "$items.name"},
			"total_quantity": bson.M{"$sum": "$items.quantity"},
			"total_revenue":  bson.M{"$sum": "$items.subtotal"},
		}},
		{"$sort": bson.M{"total_quantity": -1}},
		{"$limit": 10},
	}

	cursor, err := s.db.Sales().Aggregate(ctx, pipeline)
	if err != nil {
		return []TopProduct{}
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return []TopProduct{}
	}

	var top []TopProduct
	for _, r := range results {
		tp := TopProduct{
			Name:     toString(r["name"]),
			Quantity: toFloat64(r["total_quantity"]),
			Revenue:  toFloat64(r["total_revenue"]),
		}
		if oid, ok := r["_id"].(primitive.ObjectID); ok {
			tp.ProductID = oid
		}
		top = append(top, tp)
	}
	if top == nil {
		top = []TopProduct{}
	}
	return top
}

// Helper type converters for aggregation results
func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case primitive.Decimal128:
		return utils.FromDecimal128(val)
	default:
		return 0
	}
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int32:
		return int64(val)
	case int64:
		return val
	case float64:
		return int64(val)
	default:
		return 0
	}
}

func toString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
