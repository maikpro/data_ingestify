<script lang="ts">
	import {
		Home,
		Receipt,
		BarChart3,
		Settings,
		Upload,
		Store,
		Tag
	} from 'lucide-svelte';

	interface MenuItem {
		name: string;
		path: string;
		icon: any;
	}

	const menuItems: MenuItem[] = [
		{ name: 'Dashboard', path: '/', icon: Home },
		{ name: 'Transactions', path: '/transactions', icon: Receipt },
		{ name: 'Analytics', path: '/analytics', icon: BarChart3 },
		{ name: 'Stores', path: '/stores', icon: Store },
		{ name: 'Categories', path: '/categories', icon: Tag },
		{ name: 'Upload', path: '/upload', icon: Upload },
		{ name: 'Settings', path: '/settings', icon: Settings }
	];

	let currentPath = '/';

	$: {
		if (typeof window !== 'undefined') {
			currentPath = window.location.pathname;
		}
	}
</script>

<aside class="w-64 bg-vscode-sidebar border-r border-vscode-border h-screen flex flex-col">
	<div class="p-4 border-b border-vscode-border">
		<h1 class="text-xl font-bold text-vscode-accent">DataIngestify</h1>
		<p class="text-xs text-vscode-textSecondary mt-1">Receipt Management</p>
	</div>

	<nav class="flex-1 overflow-y-auto">
		<ul class="py-2">
			{#each menuItems as item}
				<li>
					<a
						href={item.path}
						class="flex items-center gap-3 px-4 py-2.5 text-vscode-text hover:bg-vscode-input transition-colors {currentPath ===
						item.path
							? 'bg-vscode-input border-l-2 border-vscode-accent'
							: ''}"
					>
						<svelte:component this={item.icon} size={20} />
						<span class="text-sm">{item.name}</span>
					</a>
				</li>
			{/each}
		</ul>
	</nav>

	<div class="p-4 border-t border-vscode-border">
		<div class="text-xs text-vscode-textSecondary">
			<p>Version 1.0.0</p>
			<p class="mt-1">© 2026 DataIngestify</p>
		</div>
	</div>
</aside>

<style>
	/* Additional component-specific styles if needed */
</style>
