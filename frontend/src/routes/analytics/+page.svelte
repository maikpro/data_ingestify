<script lang="ts">
	import { onMount } from 'svelte';
	import { TrendingUp, ShoppingCart, Package, Euro, Calendar, BarChart3 } from 'lucide-svelte';
	import { apiClient } from '$lib/api/client';
	import type { AnalyticsSummary, ProductStats, CategorySpending } from '$lib/api/client';
	import BarChart from '$lib/components/BarChart.svelte';
	import StatsCard from '$lib/components/StatsCard.svelte';

	let summary: AnalyticsSummary | null = null;
	let loading = true;

	onMount(async () => {
		try {
			summary = await apiClient.getAnalyticsSummary();
		} catch (error) {
			console.error('Error loading analytics:', error);
		} finally {
			loading = false;
		}
	});

	function formatCurrency(amount: number): string {
		return new Intl.NumberFormat('de-DE', {
			style: 'currency',
			currency: 'EUR'
		}).format(amount);
	}

	function formatMonth(dateStr: string): string {
		const date = new Date(dateStr);
		return new Intl.DateTimeFormat('de-DE', { month: 'short', year: 'numeric' }).format(date);
	}

	$: monthlyData = summary?.monthly_spending?.slice(0, 6).reverse().map(m => ({
		label: formatMonth(m.month),
		value: m.total_spent
	})) || [];

	$: topProductsData = summary?.top_products?.slice(0, 10).map(p => ({
		label: p.product_name,
		value: p.purchase_count,
		color: '#89d185'
	})) || [];

	$: categoryData = summary?.category_breakdown?.map(c => ({
		label: c.category,
		value: c.total_spent
	})) || [];

	$: mostExpensiveProductsData = summary?.top_products?.slice(0, 10).map(p => ({
		label: p.product_name,
		value: p.total_spent,
		color: '#f14c4c'
	})) || [];
</script>

<div class="p-8">
	<div class="mb-8">
		<h1 class="text-3xl font-bold text-vscode-text mb-2">Analytics</h1>
		<p class="text-vscode-textSecondary">View spending analytics and insights</p>
	</div>

	{#if loading}
		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-12 text-center">
			<p class="text-vscode-textSecondary">Loading analytics...</p>
		</div>
	{:else if !summary}
		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-12 text-center">
			<BarChart3 class="mx-auto mb-4 text-vscode-textSecondary" size={64} />
			<h2 class="text-xl font-semibold text-vscode-text mb-2">No Data Available</h2>
			<p class="text-vscode-textSecondary">
				Upload receipts to see analytics about your spending.
			</p>
		</div>
	{:else}
		<!-- Stats Cards -->
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
			<StatsCard
				title="Total Spent"
				value={formatCurrency(summary.total_spent)}
				subtitle="All time"
				icon={Euro}
				color="#89d185"
			/>
			<StatsCard
				title="Total Transactions"
				value={summary.total_transactions}
				subtitle="{summary.store_stats?.length || 0} stores"
				icon={ShoppingCart}
				color="#007acc"
			/>
			<StatsCard
				title="Total Items"
				value={summary.total_items}
				subtitle="{summary.unique_products} unique products"
				icon={Package}
				color="#d7ba7d"
			/>
			<StatsCard
				title="Avg Transaction"
				value={formatCurrency(summary.avg_transaction)}
				subtitle="Per receipt"
				icon={TrendingUp}
				color="#0098ff"
			/>
		</div>

		<!-- Charts Row 1 -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
			<BarChart
				title="Monthly Spending (Last 6 Months)"
				data={monthlyData}
				valueFormatter={formatCurrency}
			/>
			<BarChart
				title="Top 10 Most Purchased Products"
				data={topProductsData}
				valueFormatter={(v) => `${v}x`}
			/>
		</div>

		<!-- Charts Row 2 -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
			<BarChart
				title="Spending by Category"
				data={categoryData}
				valueFormatter={formatCurrency}
			/>
			<BarChart
				title="Top 10 Most Expensive Products (Total Spent)"
				data={mostExpensiveProductsData}
				valueFormatter={formatCurrency}
			/>
		</div>

		<!-- Store Statistics -->
		{#if summary.store_stats && summary.store_stats.length > 0}
			<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6 mb-6">
				<h3 class="text-lg font-semibold text-vscode-text mb-4">Store Statistics</h3>
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each summary.store_stats as store}
						<div class="bg-vscode-input border border-vscode-border rounded-lg p-4">
							<h4 class="font-medium text-vscode-text mb-2">{store.store_name}</h4>
							<div class="space-y-1 text-sm">
								<p class="text-vscode-textSecondary">
									Visits: <span class="text-vscode-text font-medium">{store.visit_count}</span>
								</p>
								<p class="text-vscode-textSecondary">
									Total: <span class="text-vscode-success font-medium">{formatCurrency(store.total_spent)}</span>
								</p>
								<p class="text-vscode-textSecondary">
									Avg: <span class="text-vscode-text font-medium">{formatCurrency(store.avg_transaction)}</span>
								</p>
								{#if store.last_visit}
									<p class="text-vscode-textSecondary text-xs">
										Last visit: {new Date(store.last_visit).toLocaleDateString('de-DE')}
									</p>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Product Insights -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Top Products by Purchase Count -->
			<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
				<h3 class="text-lg font-semibold text-vscode-text mb-4">Most Frequently Bought</h3>
				<div class="space-y-3">
					{#each summary.top_products.slice(0, 5) as product}
						<div class="flex justify-between items-center">
							<div class="flex-1 mr-2">
								<p class="text-sm text-vscode-text truncate">{product.product_name}</p>
								<p class="text-xs text-vscode-textSecondary">
									{product.purchase_count} times • {formatCurrency(product.avg_unit_price)} avg
								</p>
							</div>
							<span class="text-sm font-medium text-vscode-success">
								{formatCurrency(product.total_spent)}
							</span>
						</div>
					{/each}
				</div>
			</div>

			<!-- Category Breakdown -->
			<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
				<h3 class="text-lg font-semibold text-vscode-text mb-4">Category Breakdown</h3>
				<div class="space-y-3">
					{#each summary.category_breakdown.slice(0, 5) as category}
						<div class="flex justify-between items-center">
							<div class="flex-1 mr-2">
								<p class="text-sm text-vscode-text">{category.category}</p>
								<p class="text-xs text-vscode-textSecondary">
									{category.item_count} items • {formatCurrency(category.avg_item_price)} avg
								</p>
							</div>
							<span class="text-sm font-medium text-vscode-success">
								{formatCurrency(category.total_spent)}
							</span>
						</div>
					{/each}
				</div>
			</div>
		</div>
	{/if}
</div>
