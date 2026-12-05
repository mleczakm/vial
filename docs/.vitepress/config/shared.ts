import { defineConfig } from 'vitepress'

// https://vitepress.dev/reference/site-config
export const shared = defineConfig({
	title: 'Vial',
	base: '/vial/',
	appearance: 'dark',
	lastUpdated: true,
	cleanUrls: true,
	ignoreDeadLinks: 'localhostLinks',
	rewrites: {
		'en/:rest*': ':rest*',
	},
	head: [
		['link', { rel: 'icon', type: 'image/svg+xml', href: '/vial/icon.svg?v=2' }],
		['meta', { property: 'og:type', content: 'website' }],
		['meta', { property: 'og:site_name', content: 'Vial' }],
		['meta', { property: 'og:title', content: 'Vial | Simple, lightweight server monitoring (a Beszel fork)' }],
		['meta', { property: 'og:url', content: 'https://mleczakm.github.io/vial/' }],
		['meta', { property: 'og:image', content: 'https://mleczakm.github.io/vial/image/dashboard.png' }],
	],
	themeConfig: {
		// https://vitepress.dev/reference/default-theme-config
		logo: '/logo.svg',
		siteTitle: false,
		search: {
			provider: 'local',
		},

		editLink: {
			pattern: 'https://github.com/mleczakm/vial/tree/main/docs/edit/main/:path',
		},

		nav: [
			{ text: 'Home', link: '/' },
			{ text: 'Guide', link: '/guide/what-is-vial' },
		],

		sidebar: [
			{
				text: 'Introduction',
				items: [
					{ text: 'What is Vial?', link: '/guide/what-is-vial' },
					{ text: 'Getting Started', link: '/guide/getting-started' },
				],
			},
		],

		socialLinks: [{ icon: 'github', link: 'https://github.com/mleczakm/vial' }],

		footer: {
			message: 'Released under the MIT License. Vial is a fork of <a href="https://github.com/henrygd/beszel">Beszel</a>.',
			copyright: '<a href="https://suppi.pl/mleczakm">Support Vial</a>',
		},
	},
})
