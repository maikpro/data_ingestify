<script lang="ts">
	import { onMount } from 'svelte';
	import { Search, Filter, Download } from 'lucide-svelte';
	import type { Transaction } from '$lib/api/client';
	import { apiClient } from '$lib/api/client';

	let transactions: Transaction[] = [];
	let loading = true;
	let searchQuery = '';
	let currentPage = 0;
	let totalPages = 0;
	let limit = 20;

	onMount(async () => {
		await loadTransactions();
	});

	async function loadTransactions() {
		loading = true;
		try {
			const response = await apiClient.getTransactions(limit, currentPage * limit);
			transactions = response.data || [];
			totalPages = Math.ceil((response.total || 0) / limit);
		} catch (error) {
			console.error('Error loading transactions:', error);
		} finally {
			loading = false;
		}
	}

	function formatCurrency(amount: number): string {
		return new Intl.NumberFormat('de-DE', {
			style: 'currency',
			currency: 'EUR'
		}).format(amount);
	}

	function formatDate(date: string): string {
		return new Date(date).toLocaleDateString('de-DE');
	}

	function nextPage() {
		if (currentPage < totalPages - 1) {
			currentPage++;
			loadTransactions();
		}
	}

	function prevPage() {
		if (currentPage > 0) {
			currentPage--;
			loadTransactions();
		}
	}
</script>

<div class="p-8">
	<div class="mb-8">
		<h1 class="text-3xl font-bold text-vscode-text mb-2">Transactions</h1>
		<p class="text-vscode-textSecondary">View and manage all your transactions</p>
	</div>

	<!-- Filters and Search -->
	<div class="flex gap-4 mb-6">
		<div class="flex-1 relative">
			<Search class="absolute left-3 top-1/2 transform -translate-y-1/2 text-vscode-textSecondary" size={20} />
			<input
				type="text"
				placeholder="Search transactions..."
				bind:value={searchQuery}
				class="w-full bg-vscode-input border border-vscode-border rounded-lg pl-10 pr-4 py-2 text-vscode-text placeholder-vscode-textSecondary focus:outline-none focus:border-vscode-accent"
			/>
		</div>
		<button
			class="flex items-center gap-2 bg-vscode-input border border-vscode-border rounded-lg px-4 py-2 text-vscode-text hover:bg-vscode-border transition-colors"
		>
			<Filter size={20} />
			<span>Filters</span>
		</button>
		<button
			class="flex items-center gap-2 bg-vscode-accent hover:bg-vscode-accentHover rounded-lg px-4 py-2 text-white transition-colors"
		>
			<Download size={20} />
			<span>Export</span>
		</button>
	</div>

	<!-- Transactions Table -->
	<div class="bg-vscode-sidebar border border-vscode-border rounded-lg">
		<div class="overflow-x-auto">
			{#if loading}
				<div class="p-8 text-center text-vscode-textSecondary">Loading transactions...</div>
			{:else if transactions.length === 0}
				<div class="p-8 text-center text-vscode-textSecondary">
					No transactions found.
				</div>
			{:else}
				<table class="w-full">
					<thead class="bg-vscode-input">
						<tr>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Date
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Time
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Store
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Amount
							</th>
							<th class="px-6 py-3 text-left text-xs font-medium text-vscode-textSecondary uppercase">
								Items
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
									{transaction.transaction_time || 'N/A'}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-text">
									{transaction.store?.name || 'Unknown'}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-vscode-success">
									{formatCurrency(transaction.total_amount)}
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-textSecondary">
									{transaction.line_items?.length || 0} items
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm text-vscode-textSecondary">
									<span class="px-2 py-1 bg-vscode-input rounded text-xs">
										{transaction.source}
									</span>
								</td>
								<td class="px-6 py-4 whitespace-nowrap text-sm">
									<a
										href="/transactions/{transaction.id}"
										class="text-vscode-accent hover:text-vscode-accentHover"
									>
										View
									</a>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</div>

		<!-- Pagination -->
		{#if !loading && transactions.length > 0}
			<div class="flex items-center justify-between px-6 py-4 border-t border-vscode-border">
				<div class="text-sm text-vscode-textSecondary">
					Page {currentPage + 1} of {totalPages}
				</div>
				<div class="flex gap-2">
					<button
						on:click={prevPage}
						disabled={currentPage === 0}
						class="px-4 py-2 bg-vscode-input border border-vscode-border rounded-lg text-vscode-text hover:bg-vscode-border transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
					>
						Previous
					</button>
					<button
						on:click={nextPage}
						disabled={currentPage >= totalPages - 1}
						class="px-4 py-2 bg-vscode-input border border-vscode-border rounded-lg text-vscode-text hover:bg-vscode-border transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
					>
						Next
					</button>
				</div>
			</div>
		{/if}
	</div>
</div>
