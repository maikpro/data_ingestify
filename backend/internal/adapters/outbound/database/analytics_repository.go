package database

import (
	"context"
	"database/sql"

	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
)

type AnalyticsRepositoryImpl struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepositoryImpl {
	return &AnalyticsRepositoryImpl{db: db}
}

func (r *AnalyticsRepositoryImpl) GetMonthlySpending(ctx context.Context, limit int) ([]models.MonthlySpending, error) {
	query := `SELECT * FROM monthly_spending LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.MonthlySpending
	for rows.Next() {
		var m models.MonthlySpending
		if err := rows.Scan(&m.Month, &m.TransactionCount, &m.TotalSpent, &m.AvgTransaction, &m.MinTransaction, &m.MaxTransaction); err != nil {
			return nil, err
		}
		results = append(results, m)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetProductStats(ctx context.Context, limit int) ([]models.ProductStats, error) {
	query := `SELECT * FROM product_stats LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ProductStats
	for rows.Next() {
		var p models.ProductStats
		if err := rows.Scan(&p.ProductName, &p.PurchaseCount, &p.TotalQuantity, &p.TotalSpent, &p.AvgUnitPrice, &p.MaxUnitPrice, &p.MinUnitPrice, &p.LastPurchased); err != nil {
			return nil, err
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetCategorySpending(ctx context.Context) ([]models.CategorySpending, error) {
	query := `SELECT * FROM category_spending`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.CategorySpending
	for rows.Next() {
		var c models.CategorySpending
		if err := rows.Scan(&c.Category, &c.TransactionCount, &c.ItemCount, &c.TotalSpent, &c.AvgItemPrice); err != nil {
			return nil, err
		}
		results = append(results, c)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetStoreStats(ctx context.Context) ([]models.StoreStats, error) {
	query := `SELECT * FROM store_stats`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.StoreStats
	for rows.Next() {
		var s models.StoreStats
		if err := rows.Scan(&s.StoreName, &s.VisitCount, &s.TotalSpent, &s.AvgTransaction, &s.LastVisit, &s.FirstVisit); err != nil {
			return nil, err
		}
		results = append(results, s)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetDailySpending(ctx context.Context, limit int) ([]models.DailySpending, error) {
	query := `SELECT * FROM daily_spending LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.DailySpending
	for rows.Next() {
		var d models.DailySpending
		if err := rows.Scan(&d.TransactionDate, &d.TransactionCount, &d.TotalSpent, &d.AvgTransaction); err != nil {
			return nil, err
		}
		results = append(results, d)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetExpensiveItems(ctx context.Context, limit int) ([]models.ExpensiveItem, error) {
	query := `SELECT * FROM expensive_items LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ExpensiveItem
	for rows.Next() {
		var e models.ExpensiveItem
		if err := rows.Scan(&e.ProductName, &e.TotalPrice, &e.Quantity, &e.UnitPrice, &e.TransactionDate, &e.StoreName); err != nil {
			return nil, err
		}
		results = append(results, e)
	}

	return results, nil
}

func (r *AnalyticsRepositoryImpl) GetAnalyticsSummary(ctx context.Context) (*models.AnalyticsSummary, error) {
	summary := &models.AnalyticsSummary{}

	// Get total transactions and spending
	query := `
		SELECT 
			COUNT(*) as total_transactions,
			COALESCE(SUM(total_amount), 0) as total_spent,
			COALESCE(AVG(total_amount), 0) as avg_transaction
		FROM transactions
	`
	err := r.db.QueryRowContext(ctx, query).Scan(&summary.TotalTransactions, &summary.TotalSpent, &summary.AvgTransaction)
	if err != nil {
		return nil, err
	}

	// Get total items and unique products
	itemQuery := `
		SELECT 
			COUNT(*) as total_items,
			COUNT(DISTINCT product_name) as unique_products
		FROM line_items
		WHERE is_discount = FALSE AND is_deposit = FALSE
	`
	err = r.db.QueryRowContext(ctx, itemQuery).Scan(&summary.TotalItems, &summary.UniqueProducts)
	if err != nil {
		return nil, err
	}

	// Get monthly spending (last 12 months)
	summary.MonthlySpending, err = r.GetMonthlySpending(ctx, 12)
	if err != nil {
		return nil, err
	}

	// Get top 10 products
	summary.TopProducts, err = r.GetProductStats(ctx, 10)
	if err != nil {
		return nil, err
	}

	// Get category breakdown
	summary.CategoryBreakdown, err = r.GetCategorySpending(ctx)
	if err != nil {
		return nil, err
	}

	// Get store stats
	summary.StoreStats, err = r.GetStoreStats(ctx)
	if err != nil {
		return nil, err
	}

	return summary, nil
}
