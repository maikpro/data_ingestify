<script lang="ts">
	import { Upload, FileText } from 'lucide-svelte';

	let files: FileList;
	let uploading = false;

	async function handleUpload() {
		if (!files || files.length === 0) return;

		uploading = true;
		// TODO: Implement file upload to PDF parser service
		await new Promise((resolve) => setTimeout(resolve, 2000));
		uploading = false;
		alert('Upload functionality coming soon!');
	}
</script>

<div class="p-8">
	<div class="mb-8">
		<h1 class="text-3xl font-bold text-vscode-text mb-2">Upload Receipt</h1>
		<p class="text-vscode-textSecondary">Upload PDF receipts to extract transaction data</p>
	</div>

	<div class="bg-vscode-sidebar border border-vscode-border rounded-lg p-8">
		<div class="max-w-xl mx-auto">
			<div
				class="border-2 border-dashed border-vscode-border rounded-lg p-12 text-center hover:border-vscode-accent transition-colors"
			>
				<Upload class="mx-auto mb-4 text-vscode-textSecondary" size={48} />
				<h3 class="text-lg font-semibold text-vscode-text mb-2">Upload PDF Receipt</h3>
				<p class="text-vscode-textSecondary mb-4">
					Drag and drop a PDF file here, or click to select
				</p>
				<input
					type="file"
					bind:files
					accept=".pdf"
					class="hidden"
					id="file-upload"
				/>
				<label
					for="file-upload"
					class="inline-block bg-vscode-accent hover:bg-vscode-accentHover rounded-lg px-6 py-2 text-white cursor-pointer transition-colors"
				>
					Select File
				</label>
			</div>

			{#if files && files.length > 0}
				<div class="mt-6 bg-vscode-input border border-vscode-border rounded-lg p-4">
					<div class="flex items-center gap-3">
						<FileText class="text-vscode-accent" size={24} />
						<div class="flex-1">
							<p class="text-vscode-text font-medium">{files[0].name}</p>
							<p class="text-vscode-textSecondary text-sm">
								{(files[0].size / 1024).toFixed(2)} KB
							</p>
						</div>
						<button
							on:click={handleUpload}
							disabled={uploading}
							class="bg-vscode-accent hover:bg-vscode-accentHover rounded-lg px-4 py-2 text-white transition-colors disabled:opacity-50"
						>
							{uploading ? 'Uploading...' : 'Upload'}
						</button>
					</div>
				</div>
			{/if}

			<div class="mt-8 text-sm text-vscode-textSecondary">
				<p class="font-semibold mb-2">Supported formats:</p>
				<ul class="list-disc list-inside space-y-1">
					<li>PDF receipts from REWE, EDEKA, ALDI, LIDL</li>
					<li>Maximum file size: 10 MB</li>
				</ul>
			</div>
		</div>
	</div>
</div>
