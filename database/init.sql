-- DataIngestify Database Schema
-- PostgreSQL initialization script

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Stores table (supermarkets, shops, etc.)
CREATE TABLE IF NOT EXISTS stores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Transactions table (receipts/invoices)
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    store_id UUID REFERENCES stores(id) ON DELETE SET NULL,
    transaction_date DATE,
    transaction_time TIME,
    total_amount DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    currency VARCHAR(3) DEFAULT 'EUR',
    source VARCHAR(100),
    
    -- Receipt specific fields
    receipt_number VARCHAR(100),
    market_number VARCHAR(50),
    register_number VARCHAR(50),
    operator_number VARCHAR(50),
    payment_method VARCHAR(50),
    
    -- Tax breakdown
    tax_a_net DECIMAL(10, 2),
    tax_a_rate DECIMAL(5, 2),
    tax_a_amount DECIMAL(10, 2),
    tax_b_net DECIMAL(10, 2),
    tax_b_rate DECIMAL(5, 2),
    tax_b_amount DECIMAL(10, 2),
    
    -- Loyalty/Bonus
    bonus_balance DECIMAL(10, 2),
    
    raw_data JSONB,
    pdf_path VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Line items table (individual products on receipts)
CREATE TABLE IF NOT EXISTS line_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    product_name VARCHAR(500) NOT NULL,
    quantity DECIMAL(10, 3) DEFAULT 1.000,
    unit_price DECIMAL(10, 2) NOT NULL,
    total_price DECIMAL(10, 2) NOT NULL,
    category VARCHAR(100),
    
    -- Additional fields from receipt
    tax_category VARCHAR(10),  -- A or B
    is_discount BOOLEAN DEFAULT FALSE,
    is_deposit BOOLEAN DEFAULT FALSE,
    discount_amount DECIMAL(10, 2),
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Categories table (for organizing products)
CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL UNIQUE,
    parent_id UUID REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Telegram users table
CREATE TABLE IF NOT EXISTS telegram_users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    telegram_id BIGINT UNIQUE NOT NULL,
    username VARCHAR(255),
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Email accounts table (for Gmail integration)
CREATE TABLE IF NOT EXISTS email_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    provider VARCHAR(100) DEFAULT 'gmail',
    is_active BOOLEAN DEFAULT true,
    last_sync TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(transaction_date DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_store ON transactions(store_id);
CREATE INDEX IF NOT EXISTS idx_transactions_receipt ON transactions(receipt_number);
CREATE INDEX IF NOT EXISTS idx_line_items_transaction ON line_items(transaction_id);
CREATE INDEX IF NOT EXISTS idx_line_items_product ON line_items(product_name);
CREATE INDEX IF NOT EXISTS idx_line_items_category ON line_items(category);
CREATE INDEX IF NOT EXISTS idx_telegram_users_telegram_id ON telegram_users(telegram_id);
CREATE INDEX IF NOT EXISTS idx_store_locations_market ON store_locations(market_number);

-- Stores locations table (for tracking specific store branches)
CREATE TABLE IF NOT EXISTS store_locations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    store_id UUID REFERENCES stores(id) ON DELETE CASCADE,
    address VARCHAR(500),
    city VARCHAR(100),
    postal_code VARCHAR(20),
    market_number VARCHAR(50) UNIQUE,
    phone VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert some default stores
INSERT INTO stores (name, type) VALUES 
    ('REWE', 'Supermarket'),
    ('EDEKA', 'Supermarket'),
    ('ALDI', 'Discount Supermarket'),
    ('LIDL', 'Discount Supermarket')
ON CONFLICT DO NOTHING;

-- Insert some default categories
INSERT INTO categories (name) VALUES 
    ('Groceries'),
    ('Electronics'),
    ('Clothing'),
    ('Health & Beauty'),
    ('Home & Garden'),
    ('Other')
ON CONFLICT DO NOTHING;

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers to auto-update updated_at
CREATE TRIGGER update_stores_updated_at BEFORE UPDATE ON stores
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_transactions_updated_at BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_telegram_users_updated_at BEFORE UPDATE ON telegram_users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_email_accounts_updated_at BEFORE UPDATE ON email_accounts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_store_locations_updated_at BEFORE UPDATE ON store_locations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Analytics Views
-- View for monthly spending
CREATE OR REPLACE VIEW monthly_spending AS
SELECT 
    DATE_TRUNC('month', transaction_date) as month,
    COUNT(*) as transaction_count,
    SUM(total_amount) as total_spent,
    AVG(total_amount) as avg_transaction,
    MIN(total_amount) as min_transaction,
    MAX(total_amount) as max_transaction
FROM transactions
WHERE transaction_date IS NOT NULL
GROUP BY DATE_TRUNC('month', transaction_date)
ORDER BY month DESC;

-- View for most bought products
CREATE OR REPLACE VIEW product_stats AS
SELECT 
    product_name,
    COUNT(*) as purchase_count,
    SUM(quantity) as total_quantity,
    SUM(total_price) as total_spent,
    AVG(unit_price) as avg_unit_price,
    MAX(unit_price) as max_unit_price,
    MIN(unit_price) as min_unit_price,
    MAX(created_at) as last_purchased
FROM line_items
WHERE is_discount = FALSE AND is_deposit = FALSE
GROUP BY product_name
ORDER BY purchase_count DESC;

-- View for category spending
CREATE OR REPLACE VIEW category_spending AS
SELECT 
    COALESCE(category, 'Uncategorized') as category,
    COUNT(DISTINCT transaction_id) as transaction_count,
    COUNT(*) as item_count,
    SUM(total_price) as total_spent,
    AVG(total_price) as avg_item_price
FROM line_items
WHERE is_discount = FALSE AND is_deposit = FALSE
GROUP BY category
ORDER BY total_spent DESC;

-- View for store statistics
CREATE OR REPLACE VIEW store_stats AS
SELECT 
    s.name as store_name,
    COUNT(t.id) as visit_count,
    SUM(t.total_amount) as total_spent,
    AVG(t.total_amount) as avg_transaction,
    MAX(t.transaction_date) as last_visit,
    MIN(t.transaction_date) as first_visit
FROM stores s
LEFT JOIN transactions t ON s.id = t.store_id
WHERE t.transaction_date IS NOT NULL
GROUP BY s.id, s.name
ORDER BY total_spent DESC;

-- View for daily spending trends
CREATE OR REPLACE VIEW daily_spending AS
SELECT 
    transaction_date,
    COUNT(*) as transaction_count,
    SUM(total_amount) as total_spent,
    AVG(total_amount) as avg_transaction
FROM transactions
WHERE transaction_date IS NOT NULL
GROUP BY transaction_date
ORDER BY transaction_date DESC;

-- View for top expensive items
CREATE OR REPLACE VIEW expensive_items AS
SELECT 
    li.product_name,
    li.total_price,
    li.quantity,
    li.unit_price,
    t.transaction_date,
    s.name as store_name
FROM line_items li
JOIN transactions t ON li.transaction_id = t.id
LEFT JOIN stores s ON t.store_id = s.id
WHERE li.is_discount = FALSE AND li.is_deposit = FALSE
ORDER BY li.total_price DESC
LIMIT 100;
