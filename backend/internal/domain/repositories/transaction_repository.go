package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error)
	List(ctx context.Context, limit, offset int) ([]models.Transaction, error)
	Update(ctx context.Context, transaction *models.Transaction) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetWithItems(ctx context.Context, id uuid.UUID) (*models.Transaction, error)
	ListWithStats(ctx context.Context, limit, offset int) ([]models.Transaction, int64, error)
}

type StoreRepository interface {
	Create(ctx context.Context, store *models.Store) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error)
	GetByName(ctx context.Context, name string) (*models.Store, error)
	List(ctx context.Context) ([]models.Store, error)
}

type CategoryRepository interface {
	Create(ctx context.Context, category *models.Category) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error)
	List(ctx context.Context) ([]models.Category, error)
}
