<script lang="ts">
	export let title: string;
	export let value: string | number;
	export let subtitle: string = '';
	export let icon: any;
	export let color: string = '#007acc';
	export let trend: 'up' | 'down' | 'neutral' = 'neutral';
	export let trendValue: string = '';
</script>

<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-6 hover:border-vscode-accent transition-colors">
	<div class="flex items-start justify-between">
		<div class="flex-1">
			<p class="text-vscode-textSecondary text-sm mb-2">{title}</p>
			<p class="text-3xl font-bold text-vscode-text mb-1">{value}</p>
			{#if subtitle}
				<p class="text-vscode-textSecondary text-xs">{subtitle}</p>
			{/if}
			{#if trendValue}
				<div class="flex items-center gap-1 mt-2">
					<span class="text-xs" class:text-vscode-success={trend === 'up'} class:text-vscode-error={trend === 'down'} class:text-vscode-textSecondary={trend === 'neutral'}>
						{trend === 'up' ? '↑' : trend === 'down' ? '↓' : '→'} {trendValue}
					</span>
				</div>
			{/if}
		</div>
		<div class="p-3 rounded-lg" style="background-color: {color}20;">
			<svelte:component this={icon} size={28} style="color: {color}" />
		</div>
	</div>
</div>
