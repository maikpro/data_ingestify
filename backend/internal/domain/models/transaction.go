package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	StoreID         *uuid.UUID `json:"store_id" db:"store_id"`
	TransactionDate *time.Time `json:"transaction_date" db:"transaction_date"`
	TransactionTime *string    `json:"transaction_time" db:"transaction_time"`
	TotalAmount     float64    `json:"total_amount" db:"total_amount"`
	Currency        string     `json:"currency" db:"currency"`
	Source          string     `json:"source" db:"source"`

	// Receipt specific fields
	ReceiptNumber  *string `json:"receipt_number" db:"receipt_number"`
	MarketNumber   *string `json:"market_number" db:"market_number"`
	RegisterNumber *string `json:"register_number" db:"register_number"`
	OperatorNumber *string `json:"operator_number" db:"operator_number"`
	PaymentMethod  *string `json:"payment_method" db:"payment_method"`

	// Tax breakdown
	TaxANet    *float64 `json:"tax_a_net" db:"tax_a_net"`
	TaxARate   *float64 `json:"tax_a_rate" db:"tax_a_rate"`
	TaxAAmount *float64 `json:"tax_a_amount" db:"tax_a_amount"`
	TaxBNet    *float64 `json:"tax_b_net" db:"tax_b_net"`
	TaxBRate   *float64 `json:"tax_b_rate" db:"tax_b_rate"`
	TaxBAmount *float64 `json:"tax_b_amount" db:"tax_b_amount"`

	// Loyalty
	BonusBalance *float64 `json:"bonus_balance" db:"bonus_balance"`

	RawData   *string   `json:"raw_data" db:"raw_data"`
	PDFPath   *string   `json:"pdf_path" db:"pdf_path"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Relations
	LineItems []LineItem `json:"line_items,omitempty"`
	Store     *Store     `json:"store,omitempty"`
}

type LineItem struct {
	ID             uuid.UUID `json:"id" db:"id"`
	TransactionID  uuid.UUID `json:"transaction_id" db:"transaction_id"`
	ProductName    string    `json:"product_name" db:"product_name"`
	Quantity       float64   `json:"quantity" db:"quantity"`
	UnitPrice      float64   `json:"unit_price" db:"unit_price"`
	TotalPrice     float64   `json:"total_price" db:"total_price"`
	Category       *string   `json:"category" db:"category"`
	TaxCategory    *string   `json:"tax_category" db:"tax_category"`
	IsDiscount     bool      `json:"is_discount" db:"is_discount"`
	IsDeposit      bool      `json:"is_deposit" db:"is_deposit"`
	DiscountAmount *float64  `json:"discount_amount" db:"discount_amount"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type Store struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      *string   `json:"type" db:"type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Category struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	Name      string     `json:"name" db:"name"`
	ParentID  *uuid.UUID `json:"parent_id" db:"parent_id"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type CreateTransactionRequest struct {
	StoreID         *uuid.UUID              `json:"store_id"`
	TransactionDate *time.Time              `json:"transaction_date"`
	TransactionTime *string                 `json:"transaction_time"`
	TotalAmount     float64                 `json:"total_amount"`
	Currency        string                  `json:"currency"`
	Source          string                  `json:"source"`
	RawData         *string                 `json:"raw_data"`
	PDFPath         *string                 `json:"pdf_path"`
	LineItems       []CreateLineItemRequest `json:"line_items"`
}

type CreateLineItemRequest struct {
	ProductName string  `json:"product_name"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
	Category    *string `json:"category"`
}
