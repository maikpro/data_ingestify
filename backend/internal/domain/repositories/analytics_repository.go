package repositories

import (
	"context"

	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
)

type AnalyticsRepository interface {
	GetMonthlySpending(ctx context.Context, limit int) ([]models.MonthlySpending, error)
	GetProductStats(ctx context.Context, limit int) ([]models.ProductStats, error)
	GetCategorySpending(ctx context.Context) ([]models.CategorySpending, error)
	GetStoreStats(ctx context.Context) ([]models.StoreStats, error)
	GetDailySpending(ctx context.Context, limit int) ([]models.DailySpending, error)
	GetExpensiveItems(ctx context.Context, limit int) ([]models.ExpensiveItem, error)
	GetAnalyticsSummary(ctx context.Context) (*models.AnalyticsSummary, error)
}
