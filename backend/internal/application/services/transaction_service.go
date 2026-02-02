package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/repositories"
)

type TransactionService struct {
	transactionRepo repositories.TransactionRepository
	storeRepo       repositories.StoreRepository
}

func NewTransactionService(
	transactionRepo repositories.TransactionRepository,
	storeRepo repositories.StoreRepository,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		storeRepo:       storeRepo,
	}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, req *models.CreateTransactionRequest) (*models.Transaction, error) {
	transaction := &models.Transaction{
		ID:              uuid.New(),
		StoreID:         req.StoreID,
		TransactionDate: req.TransactionDate,
		TransactionTime: req.TransactionTime,
		TotalAmount:     req.TotalAmount,
		Currency:        req.Currency,
		Source:          req.Source,
		RawData:         req.RawData,
		PDFPath:         req.PDFPath,
	}

	// Convert line items
	for _, itemReq := range req.LineItems {
		item := models.LineItem{
			ID:          uuid.New(),
			ProductName: itemReq.ProductName,
			Quantity:    itemReq.Quantity,
			UnitPrice:   itemReq.UnitPrice,
			TotalPrice:  itemReq.TotalPrice,
			Category:    itemReq.Category,
		}
		transaction.LineItems = append(transaction.LineItems, item)
	}

	if err := s.transactionRepo.Create(ctx, transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return transaction, nil
}

func (s *TransactionService) GetTransaction(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	return s.transactionRepo.GetWithItems(ctx, id)
}

func (s *TransactionService) ListTransactions(ctx context.Context, limit, offset int) ([]models.Transaction, int64, error) {
	return s.transactionRepo.ListWithStats(ctx, limit, offset)
}

func (s *TransactionService) DeleteTransaction(ctx context.Context, id uuid.UUID) error {
	return s.transactionRepo.Delete(ctx, id)
}

func (s *TransactionService) GetOrCreateStore(ctx context.Context, name string, storeType string) (*models.Store, error) {
	// Try to find existing store
	store, err := s.storeRepo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("error finding store: %w", err)
	}

	if store != nil {
		return store, nil
	}

	// Create new store
	newStore := &models.Store{
		ID:   uuid.New(),
		Name: name,
		Type: &storeType,
	}

	if err := s.storeRepo.Create(ctx, newStore); err != nil {
		return nil, fmt.Errorf("error creating store: %w", err)
	}

	return newStore, nil
}
