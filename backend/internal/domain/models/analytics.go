package models

import "time"

// MonthlySpending represents spending aggregated by month
type MonthlySpending struct {
	Month            time.Time `json:"month" db:"month"`
	TransactionCount int       `json:"transaction_count" db:"transaction_count"`
	TotalSpent       float64   `json:"total_spent" db:"total_spent"`
	AvgTransaction   float64   `json:"avg_transaction" db:"avg_transaction"`
	MinTransaction   float64   `json:"min_transaction" db:"min_transaction"`
	MaxTransaction   float64   `json:"max_transaction" db:"max_transaction"`
}

// ProductStats represents statistics for a product
type ProductStats struct {
	ProductName   string    `json:"product_name" db:"product_name"`
	PurchaseCount int       `json:"purchase_count" db:"purchase_count"`
	TotalQuantity float64   `json:"total_quantity" db:"total_quantity"`
	TotalSpent    float64   `json:"total_spent" db:"total_spent"`
	AvgUnitPrice  float64   `json:"avg_unit_price" db:"avg_unit_price"`
	MaxUnitPrice  float64   `json:"max_unit_price" db:"max_unit_price"`
	MinUnitPrice  float64   `json:"min_unit_price" db:"min_unit_price"`
	LastPurchased time.Time `json:"last_purchased" db:"last_purchased"`
}

// CategorySpending represents spending by category
type CategorySpending struct {
	Category         string  `json:"category" db:"category"`
	TransactionCount int     `json:"transaction_count" db:"transaction_count"`
	ItemCount        int     `json:"item_count" db:"item_count"`
	TotalSpent       float64 `json:"total_spent" db:"total_spent"`
	AvgItemPrice     float64 `json:"avg_item_price" db:"avg_item_price"`
}

// StoreStats represents statistics for a store
type StoreStats struct {
	StoreName      string     `json:"store_name" db:"store_name"`
	VisitCount     int        `json:"visit_count" db:"visit_count"`
	TotalSpent     float64    `json:"total_spent" db:"total_spent"`
	AvgTransaction float64    `json:"avg_transaction" db:"avg_transaction"`
	LastVisit      *time.Time `json:"last_visit" db:"last_visit"`
	FirstVisit     *time.Time `json:"first_visit" db:"first_visit"`
}

// DailySpending represents daily spending
type DailySpending struct {
	TransactionDate  time.Time `json:"transaction_date" db:"transaction_date"`
	TransactionCount int       `json:"transaction_count" db:"transaction_count"`
	TotalSpent       float64   `json:"total_spent" db:"total_spent"`
	AvgTransaction   float64   `json:"avg_transaction" db:"avg_transaction"`
}

// ExpensiveItem represents an expensive item purchase
type ExpensiveItem struct {
	ProductName     string     `json:"product_name" db:"product_name"`
	TotalPrice      float64    `json:"total_price" db:"total_price"`
	Quantity        float64    `json:"quantity" db:"quantity"`
	UnitPrice       float64    `json:"unit_price" db:"unit_price"`
	TransactionDate *time.Time `json:"transaction_date" db:"transaction_date"`
	StoreName       *string    `json:"store_name" db:"store_name"`
}

// AnalyticsSummary provides overall analytics summary
type AnalyticsSummary struct {
	TotalTransactions int                `json:"total_transactions"`
	TotalSpent        float64            `json:"total_spent"`
	AvgTransaction    float64            `json:"avg_transaction"`
	TotalItems        int                `json:"total_items"`
	UniqueProducts    int                `json:"unique_products"`
	MonthlySpending   []MonthlySpending  `json:"monthly_spending"`
	TopProducts       []ProductStats     `json:"top_products"`
	CategoryBreakdown []CategorySpending `json:"category_breakdown"`
	StoreStats        []StoreStats       `json:"store_stats"`
}
