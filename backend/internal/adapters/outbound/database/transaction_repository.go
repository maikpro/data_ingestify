package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/maik.proba/data_ingestify/backend/internal/domain/models"
)

type TransactionRepositoryImpl struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepositoryImpl {
	return &TransactionRepositoryImpl{db: db}
}

func (r *TransactionRepositoryImpl) Create(ctx context.Context, transaction *models.Transaction) error {
	query := `
		INSERT INTO transactions (id, store_id, transaction_date, transaction_time, total_amount, currency, source, raw_data, pdf_path)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)
		RETURNING created_at, updated_at
	`

	var rawDataJSON interface{}
	if transaction.RawData != nil && *transaction.RawData != "" {
		rawDataJSON = *transaction.RawData
	} else {
		rawDataJSON = nil
	}

	err := r.db.QueryRowContext(
		ctx, query,
		transaction.ID,
		transaction.StoreID,
		transaction.TransactionDate,
		transaction.TransactionTime,
		transaction.TotalAmount,
		transaction.Currency,
		transaction.Source,
		rawDataJSON,
		transaction.PDFPath,
	).Scan(&transaction.CreatedAt, &transaction.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}

	// Insert line items if any
	for i := range transaction.LineItems {
		item := &transaction.LineItems[i]
		item.TransactionID = transaction.ID
		if err := r.createLineItem(ctx, item); err != nil {
			return fmt.Errorf("error creating line item: %w", err)
		}
	}

	return nil
}

func (r *TransactionRepositoryImpl) createLineItem(ctx context.Context, item *models.LineItem) error {
	query := `
		INSERT INTO line_items (id, transaction_id, product_name, quantity, unit_price, total_price, category)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at
	`

	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}

	err := r.db.QueryRowContext(
		ctx, query,
		item.ID,
		item.TransactionID,
		item.ProductName,
		item.Quantity,
		item.UnitPrice,
		item.TotalPrice,
		item.Category,
	).Scan(&item.CreatedAt)

	return err
}

func (r *TransactionRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	query := `
		SELECT id, store_id, transaction_date, transaction_time, total_amount, currency, source, raw_data, pdf_path, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`

	var transaction models.Transaction
	var rawDataJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transaction.ID,
		&transaction.StoreID,
		&transaction.TransactionDate,
		&transaction.TransactionTime,
		&transaction.TotalAmount,
		&transaction.Currency,
		&transaction.Source,
		&rawDataJSON,
		&transaction.PDFPath,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error getting transaction: %w", err)
	}

	if rawDataJSON != nil {
		rawDataStr := string(rawDataJSON)
		transaction.RawData = &rawDataStr
	}

	return &transaction, nil
}

func (r *TransactionRepositoryImpl) GetWithItems(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	transaction, err := r.GetByID(ctx, id)
	if err != nil || transaction == nil {
		return transaction, err
	}

	// Get line items
	itemsQuery := `
		SELECT id, transaction_id, product_name, quantity, unit_price, total_price, category, created_at
		FROM line_items
		WHERE transaction_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("error getting line items: %w", err)
	}
	defer rows.Close()

	var items []models.LineItem
	for rows.Next() {
		var item models.LineItem
		if err := rows.Scan(
			&item.ID,
			&item.TransactionID,
			&item.ProductName,
			&item.Quantity,
			&item.UnitPrice,
			&item.TotalPrice,
			&item.Category,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning line item: %w", err)
		}
		items = append(items, item)
	}

	transaction.LineItems = items
	return transaction, nil
}

func (r *TransactionRepositoryImpl) List(ctx context.Context, limit, offset int) ([]models.Transaction, error) {
	query := `
		SELECT id, store_id, transaction_date, transaction_time, total_amount, currency, source, raw_data, pdf_path, created_at, updated_at
		FROM transactions
		ORDER BY transaction_date DESC, created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("error listing transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var rawDataJSON []byte

		if err := rows.Scan(
			&t.ID,
			&t.StoreID,
			&t.TransactionDate,
			&t.TransactionTime,
			&t.TotalAmount,
			&t.Currency,
			&t.Source,
			&rawDataJSON,
			&t.PDFPath,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning transaction: %w", err)
		}

		if rawDataJSON != nil {
			rawDataStr := string(rawDataJSON)
			t.RawData = &rawDataStr
		}

		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *TransactionRepositoryImpl) ListWithStats(ctx context.Context, limit, offset int) ([]models.Transaction, int64, error) {
	// Get total count
	var total int64
	countQuery := `SELECT COUNT(*) FROM transactions`
	if err := r.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("error counting transactions: %w", err)
	}

	transactions, err := r.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (r *TransactionRepositoryImpl) Update(ctx context.Context, transaction *models.Transaction) error {
	query := `
		UPDATE transactions
		SET store_id = $2, transaction_date = $3, transaction_time = $4, total_amount = $5, currency = $6, source = $7, raw_data = $8, pdf_path = $9
		WHERE id = $1
		RETURNING updated_at
	`

	var rawDataJSON []byte
	if transaction.RawData != nil {
		rawDataJSON = []byte(*transaction.RawData)
	}

	err := r.db.QueryRowContext(
		ctx, query,
		transaction.ID,
		transaction.StoreID,
		transaction.TransactionDate,
		transaction.TransactionTime,
		transaction.TotalAmount,
		transaction.Currency,
		transaction.Source,
		rawDataJSON,
		transaction.PDFPath,
	).Scan(&transaction.UpdatedAt)

	return err
}

func (r *TransactionRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM transactions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

type StoreRepositoryImpl struct {
	db *sql.DB
}

func NewStoreRepository(db *sql.DB) *StoreRepositoryImpl {
	return &StoreRepositoryImpl{db: db}
}

func (r *StoreRepositoryImpl) Create(ctx context.Context, store *models.Store) error {
	query := `
		INSERT INTO stores (id, name, type)
		VALUES ($1, $2, $3)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query, store.ID, store.Name, store.Type).
		Scan(&store.CreatedAt, &store.UpdatedAt)
}

func (r *StoreRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error) {
	query := `SELECT id, name, type, created_at, updated_at FROM stores WHERE id = $1`

	var store models.Store
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&store.ID,
		&store.Name,
		&store.Type,
		&store.CreatedAt,
		&store.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &store, nil
}

func (r *StoreRepositoryImpl) GetByName(ctx context.Context, name string) (*models.Store, error) {
	query := `SELECT id, name, type, created_at, updated_at FROM stores WHERE name = $1`

	var store models.Store
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&store.ID,
		&store.Name,
		&store.Type,
		&store.CreatedAt,
		&store.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &store, nil
}

func (r *StoreRepositoryImpl) List(ctx context.Context) ([]models.Store, error) {
	query := `SELECT id, name, type, created_at, updated_at FROM stores ORDER BY name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stores []models.Store
	for rows.Next() {
		var store models.Store
		if err := rows.Scan(&store.ID, &store.Name, &store.Type, &store.CreatedAt, &store.UpdatedAt); err != nil {
			return nil, err
		}
		stores = append(stores, store)
	}

	return stores, nil
}
