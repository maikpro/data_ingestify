/** @type {import('tailwindcss').Config} */
export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],
	theme: {
		extend: {
			colors: {
				vscode: {
					bg: '#1e1e1e',
					sidebar: '#252526',
					input: '#3c3c3c',
					border: '#454545',
					text: '#cccccc',
					textSecondary: '#858585',
					accent: '#007acc',
					accentHover: '#0098ff',
					success: '#89d185',
					warning: '#d7ba7d',
					error: '#f14c4c'
				}
			}
		}
	},
	plugins: []
};
