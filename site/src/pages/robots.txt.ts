import type { APIRoute } from 'astro';

// Cloudflare prepends its managed rules. Do not override them with another user-agent group.
export const GET: APIRoute = ({ site }) =>
  new Response('Sitemap: ' + new URL('/sitemap-index.xml', site).href + '\n', {
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
