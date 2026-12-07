import type { Config } from 'tailwindcss';

export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],

	theme: {
		extend: {
			colors: {
				porcelain: '#FAF7F2',
				glaze: '#2F6F8F',
				mist: '#A8D5E5',
				chrome: '#B7BEC3',
				ink: '#16262E',
				muted: '#6B7A80',
				line: '#EDE7DE',
				danger: {
					DEFAULT: '#D6455D',
					soft: '#FBEEF1',
					line: '#F3D6DC'
				},
				'open-soft': '#EAF3F7',
				'open-line': '#D7E8F0',
				'cleared-soft': '#F4F1EC',
				'cleared-line': '#E8E1D6'
			},
			fontFamily: {
				inter: ['Inter', 'ui-sans-serif', 'system-ui', 'sans-serif'],
				display: ['Fraunces', 'Georgia', 'serif']
			}
		}
	},

	plugins: []
} satisfies Config;
