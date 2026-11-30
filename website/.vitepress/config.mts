import { defineConfig } from 'vitepress'
import pun from './pun.tmLanguage.json'
import punTheme from './pun-theme.json'

export default defineConfig({
  title: 'Pun',
  description: 'Go, made readable. Pun has the semantics of Go and a clean, indentation-based syntax.',
  base: '/pun/',
  cleanUrls: true,
  lastUpdated: true,
  appearance: false,

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/pun/logo.svg' }],
    ['link', { rel: 'preconnect', href: 'https://fonts.googleapis.com' }],
    ['link', { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' }],
    [
      'link',
      {
        rel: 'stylesheet',
        href: 'https://fonts.googleapis.com/css2?family=Fredoka:wght@500;600&family=Inter:wght@400;500;600&family=JetBrains+Mono:wght@400;500&display=swap',
      },
    ],
    // Cloudflare Web Analytics
    [
      'script',
      {
        type: 'module',
        src: 'https://static.cloudflareinsights.com/beacon.min.js',
        'data-cf-beacon': '{"token": "0b63d07f6c854808afd8db3e1c95ef98"}',
      },
    ],
  ],

  vite: {
    plugins: [
      {
        // VitePress puts all CSS in one stylesheet for every page. Monaco's CSS
        // instead travels in the playground's lazy chunk and is injected when it loads.
        name: 'monaco-lazy-css',
        enforce: 'pre',
        transform(code, id) {
          if (!id.includes('/monaco-editor/') || !id.endsWith('.js')) return
          let n = 0
          return code.replace(
            /^import '([^']+\.css)';$/gm,
            (_, css) =>
              `import __css${n} from '${css}?inline'; ` +
              `document.head.append(Object.assign(document.createElement('style'), { textContent: __css${n++} }));`,
          )
        },
      },
    ],
  },

  markdown: {
    languages: [pun as any],
    // Plain ``` fences are Pun code, as in the repository docs.
    defaultHighlightLang: 'pun',
    theme: punTheme as any,
  },

  themeConfig: {
    logo: '/logo.svg',
    siteTitle: 'pun',

    nav: [
      { text: 'Docs', link: '/learn' },
      { text: 'Get started', link: '/start' },
      { text: 'Examples', link: '/examples' },
      { text: 'Playground', link: '/playground' },
    ],

    sidebar: [
      {
        text: 'Guide',
        items: [
          { text: 'Get started', link: '/start' },
          { text: 'Syntax tour', link: '/learn' },
          { text: 'Examples', link: '/examples' },
          { text: 'Playground', link: '/playground' },
        ],
      },
      {
        text: 'Standard library',
        items: [
          { text: 'Overview', link: '/stdlib/' },
          { text: 'Str and char', link: '/stdlib/str' },
          { text: 'Slice', link: '/stdlib/slice' },
          { text: 'Dict', link: '/stdlib/dict' },
          { text: 'Set', link: '/stdlib/set' },
        ],
      },
    ],

    outline: { level: 2, label: 'On this page' },
    socialLinks: [{ icon: 'github', link: 'https://github.com/orkhan-huseyn/pun' }],
    editLink: {
      pattern: 'https://github.com/orkhan-huseyn/pun/edit/main/website/:path',
      text: 'Edit this page on GitHub',
    },
    search: { provider: 'local' },
    footer: { message: 'Open source under the MIT licence.' },
  },
})
