import react from '@astrojs/react';
import starlight from '@astrojs/starlight';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'astro/config';

export default defineConfig({
  site: 'https://ipgw.unbalancedcat.cn',
  server: {
    allowedHosts: ['ipgw-dev.unbalancedcat.cn'],
  },
  integrations: [
    react(),
    starlight({
      title: 'IPGW-Meta',
      description: '东北大学非官方、跨平台校园网客户端（桌面 GUI / NAS WebUI / CLI）与 Go SDK',
      defaultLocale: 'root',
      locales: { root: { label: '简体中文', lang: 'zh-CN' } },
      logo: { src: './src/assets/logo.png', alt: 'IPGW-Meta' },
      favicon: '/favicon.png',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/UnbalancedCat/ipgw-meta' }],
      customCss: ['./src/styles/custom.css'],
      head: [{
        tag: 'script',
        content: `try {
          if (localStorage.getItem('starlight-theme') === null) {
            localStorage.setItem('starlight-theme', 'dark');
          }
        } catch { /* Storage can be unavailable in private browsing. */ }`,
      }],
      sidebar: [
        {
          label: '快速开始',
          items: [
            'getting-started/desktop-gui',
            'getting-started/web-docker',
            'getting-started/cli',
            'getting-started/migration',
          ],
        },
        {
          label: '使用指南',
          items: ['guides/auth-methods', 'guides/network-and-reconnect', 'guides/devices-and-billing'],
        },
        'faq',
        'changelog',
      ],
    }),
  ],
  vite: {
    plugins: [tailwindcss()],
    server: { allowedHosts: ['ipgw-dev.unbalancedcat.cn'] },
    preview: { allowedHosts: ['ipgw-dev.unbalancedcat.cn'] },
  },
});
