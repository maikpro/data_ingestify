<script lang="ts">
	import { onMount } from 'svelte';
	import { Receipt, TrendingUp, DollarSign, Calendar } from 'lucide-svelte';
	import type { Transaction } from '$lib/api/client';
	import { apiClient } from '$lib/api/client';

	let transactions: Transaction[] = [];
	let totalAmount = 0;
	let totalTransactions = 0;
	let loading = true;

	onMount(async () => {
		try {
			const response = await apiClient.getTransactions(10, 0);
			transactions = response.data || [];
			totalTransactions = response.total || 0;
			totalAmount = transactions.reduce((sum, t) => sum + t.total_amount, 0);
		} catch (error) {
			console.error('Error loading transactions:', error);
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

	function formatDate(date: string): string {
		return new Date(date).toLocaleDateString('de-DE');
	}
</script>

<div class="p-8">
	<div class="mb-8">
		<h1 class="text-3xl font-bold text-vscode-text mb-2">Dashboard</h1>
		<p class="text-vscode-textSecondary">Welcome to DataIngestify</p>
	</div>

	<!-- Stats Grid -->
	<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
			<div class="flex items-center justify-between">
				<div>
					<p class="text-vscode-textSecondary text-sm mb-1">Total Transactions</p>
					<p class="text-2xl font-bold text-vscode-text">{totalTransactions}</p>
				</div>
				<div class="bg-vscode-input p-3 rounded-lg">
					<Receipt class="text-vscode-accent" size={24} />
				</div>
			</div>
		</div>

		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
			<div class="flex items-center justify-between">
				<div>
					<p class="text-vscode-textSecondary text-sm mb-1">Total Spent</p>
					<p class="text-2xl font-bold text-vscode-text">{formatCurrency(totalAmount)}</p>
				</div>
				<div class="bg-vscode-input p-3 rounded-lg">
					<DollarSign class="text-vscode-success" size={24} />
				</div>
			</div>
		</div>

		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
			<div class="flex items-center justify-between">
				<div>
					<p class="text-vscode-textSecondary text-sm mb-1">This Month</p>
					<p class="text-2xl font-bold text-vscode-text">
						{formatCurrency(totalAmount)}
					</p>
				</div>
				<div class="bg-vscode-input p-3 rounded-lg">
					<Calendar class="text-vscode-warning" size={24} />
				</div>
			</div>
		</div>

		<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
			<div class="flex items-center justify-between">
				<div>
					<p class="text-vscode-textSecondary text-sm mb-1">Avg. Transaction</p>
					<p class="text-2xl font-bold text-vscode-text">
						{formatCurrency(totalTransactions > 0 ? totalAmount / totalTransactions : 0)}
					</p>
				</div>
				<div class="bg-vscode-input p-3 rounded-lg">
					<TrendingUp class="text-vscode-accentHover" size={24} />
				</div>
			</div>
		</div>
	</div>

	<!-- Recent Transactions -->
	<div class="bg-vscode-sidebar border border-vscode-border rounded-lg">
		<div class="p-6 border-b border-vscode-border">
			<h2 class="text-xl font-semibold text-vscode-text">Recent Transactions</h2>
		</div>
		<div class="overflow-x-auto">
			{#if loading}
				<div class="p-8 text-center text-vscode-textSecondary">Loading transactions...</div>
			{:else if transactions.length === 0}
				<div class="p-8 text-center text-vscode-textSecondary">
					No transactions found. Upload a receipt to get started!
				</div>
			{:else}
				<table class="w-full">
					<thead class="bg-vscode-input">
						<tr>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Date
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Store
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Amount
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Source
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Actions
							</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-vscode-border">
						{#each transactions as transaction}
							<tr class="hover:bg-vscode-input transition-colors">
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-text">
									{transaction.transaction_date
										? formatDate(transaction.transaction_date)
										: 'N/A'}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-text">
									{transaction.store?.name || 'Unknown'}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-vscode-success">
									{formatCurrency(transaction.total_amount)}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-textSecondary">
									{transaction.source}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm">
									<a
										href="/transactions/{transaction.id}"
										class="text-vscode-accent hover:text-vscode-accentHover"
									>
										View Details
									</a>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</div>
		{#if transactions.length > 0}
			<div class="p-4 border-t border-vscode-border">
				<a
					href="/transactions"
					class="text-vscode-accent hover:text-vscode-accentHover text-sm font-medium"
				>
					View all transactions →
				</a>
			</div>
		{/if}
	</div>
</div>
