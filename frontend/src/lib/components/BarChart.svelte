<script lang="ts">
	export let data: { label: string; value: number; color?: string }[] = [];
	export let title: string = '';
	export let valueFormatter: (value: number) => string = (v) => v.toString();

	$: maxValue = Math.max(...data.map((d) => d.value), 1);
</script>

<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6">
	{#if title}
		<h3 class="text-lg font-semibold text-vscode-text mb-4">{title}</h3>
	{/if}
	
	<div class="space-y-3">
		{#each data as item}
			<div>
				<div class="flex justify-between items-center mb-1">
					<span class="text-sm text-vscode-text truncate flex-1 mr-2">{item.label}</span>
					<span class="text-sm font-medium text-vscode-success">
						{valueFormatter(item.value)}
					</span>
				</div>
				<div class="w-full bg-vscode-input rounded-full h-2">
					<div
						class="h-2 rounded-full transition-all duration-300"
						style="width: {(item.value / maxValue) * 100}%; background-color: {item.color || '#007acc'}"
					/>
				</div>
			</div>
		{/each}
	</div>
</div>
