const API_BASE_URL = import.meta.env.PUBLIC_API_URL || 'http://localhost:8080';

export interface Transaction {
	id: string;
	store_id?: string;
	transaction_date?: string;
	transaction_time?: string;
	total_amount: number;
	currency: string;
	source: string;
	raw_data?: string;
	pdf_path?: string;
	created_at: string;
	updated_at: string;
	line_items?: LineItem[];
	store?: Store;
}

export interface LineItem {
	id: string;
	transaction_id: string;
	product_name: string;
	quantity: number;
	unit_price: number;
	total_price: number;
	category?: string;
	created_at: string;
}

export interface Store {
	id: string;
	name: string;
	type?: string;
	created_at: string;
	updated_at: string;
}

export interface TransactionListResponse {
	data: Transaction[];
	total: number;
	limit: number;
	offset: number;
}

class ApiClient {
	private baseUrl: string;

	constructor(baseUrl: string) {
		this.baseUrl = baseUrl;
	}

	private async request<T>(endpoint: string, options?: RequestInit): Promise<T> {
		const url = `${this.baseUrl}${endpoint}`;
		const response = await fetch(url, {
			...options,
			headers: {
				'Content-Type': 'application/json',
				...options?.headers
			}
		});

		if (!response.ok) {
			throw new Error(`API Error: ${response.statusText}`);
		}

		return response.json();
	}

	async getTransactions(limit = 20, offset = 0): Promise<TransactionListResponse> {
		return this.request<TransactionListResponse>(
			`/api/transactions?limit=${limit}&offset=${offset}`
		);
	}

	async getTransaction(id: string): Promise<Transaction> {
		return this.request<Transaction>(`/api/transactions/${id}`);
	}

	async createTransaction(data: Partial<Transaction>): Promise<Transaction> {
		return this.request<Transaction>('/api/transactions', {
			method: 'POST',
			body: JSON.stringify(data)
		});
	}

	async deleteTransaction(id: string): Promise<void> {
		return this.request<void>(`/api/transactions/${id}`, {
			method: 'DELETE'
		});
	}
}

// Analytics interfaces
export interface AnalyticsSummary {
	total_transactions: number;
	total_spent: number;
	avg_transaction: number;
	total_items: number;
	unique_products: number;
	monthly_spending: MonthlySpending[];
	top_products: ProductStats[];
	category_breakdown: CategorySpending[];
	store_stats: StoreStats[];
}

export interface MonthlySpending {
	month: string;
	transaction_count: number;
	total_spent: number;
	avg_transaction: number;
	min_transaction: number;
	max_transaction: number;
}

export interface ProductStats {
	product_name: string;
	purchase_count: number;
	total_quantity: number;
	total_spent: number;
	avg_unit_price: number;
	max_unit_price: number;
	min_unit_price: number;
	last_purchased: string;
}

export interface CategorySpending {
	category: string;
	transaction_count: number;
	item_count: number;
	total_spent: number;
	avg_item_price: number;
}

export interface StoreStats {
	store_name: string;
	visit_count: number;
	total_spent: number;
	avg_transaction: number;
	last_visit?: string;
	first_visit?: string;
}

export interface ExpensiveItem {
	product_name: string;
	total_price: number;
	quantity: number;
	unit_price: number;
	transaction_date?: string;
	store_name?: string;
}

export const apiClient = new ApiClient(API_BASE_URL);
