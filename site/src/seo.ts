import { defineRouteMiddleware } from '@astrojs/starlight/route-data';

const brand = 'IPGW-Meta';
const imageAlt = 'IPGW-Meta，东北大学校园网非官方开源客户端';

// Only use real overview pages as intermediate breadcrumb links.
const sections: Record<string, [string, string]> = {
  cli: ['命令行概览', '/cli/overview/'],
  developer: ['接入概览', '/developer/overview/'],
  changelog: ['更新概览', '/changelog/'],
};

export const onRequest = defineRouteMiddleware(({ locals, site, url }) => {
  const { entry, head } = locals.starlightRoute;
  if (!site || head.some(tag => tag.attrs?.name === 'robots' && tag.attrs.content === 'noindex')) return;

  const { title, searchTitle, description } = entry.data;
  const path = url.pathname;
  const home = path === '/';
  const href = new URL(path, site).href;
  const image = new URL('/share.png', site).href;
  const label = home ? brand + ' | ' + title : (searchTitle || title) + ' | ' + brand;
  for (const tag of head) {
    // Starlight renders the title as raw HTML.
    if (tag.tag === 'title') tag.content = label.replaceAll('&', '&amp;').replaceAll('<', '&lt;');
    if (tag.attrs?.property === 'og:title') tag.attrs.content = label;
    if (tag.attrs?.property === 'og:type' && home) tag.attrs.content = 'website';
    if (tag.attrs?.property === 'og:locale') tag.attrs.content = 'zh_CN';
  }
  for (const [property, content] of Object.entries({
    'og:image': image, 'og:image:width': '1200', 'og:image:height': '630',
    'og:image:type': 'image/png', 'og:image:alt': imageAlt,
  })) head.push({ tag: 'meta', attrs: { property, content } });
  for (const [name, content] of Object.entries({
    'twitter:title': label, 'twitter:description': description,
    'twitter:image': image, 'twitter:image:alt': imageAlt,
  })) head.push({ tag: 'meta', attrs: { name, content } });

  const graph: object[] = [];
  if (home) {
    // Public ownership proof belongs on the production URL prefix only.
    if (process.env.GITHUB_REPOSITORY === 'UnbalancedCat/ipgw-meta' &&
        process.env.GITHUB_REF === 'refs/heads/main' &&
        process.env.PROJECT === 'ipgw-meta-production' && process.env.GITHUB_EVENT_NAME !== 'pull_request') {
      head.push({ tag: 'meta', attrs: {
        name: 'google-site-verification',
        content: 'JGkl7vn-V90DLnIC_AZ7frxILfm8Imt9oAtGdCPrEqA',
      } });
    }
    graph.push(
      { '@type': 'WebSite', name: brand, url: href, inLanguage: 'zh-CN' },
      {
        '@type': 'SoftwareApplication', name: brand, description, url: href, image,
        operatingSystem: ['Windows', 'macOS', 'Linux'], applicationCategory: 'UtilitiesApplication',
        downloadUrl: new URL('#install', site).href, isAccessibleForFree: true,
        license: 'https://github.com/UnbalancedCat/ipgw-meta/blob/main/LICENSE',
        offers: { '@type': 'Offer', price: 0, priceCurrency: 'CNY' },
      },
    );
  } else {
    const trail = [[brand, '/']];
    const parent = sections[path.split('/')[1]];
    if (parent && parent[1] !== path) trail.push(parent);
    trail.push([title, path]);
    graph.push({
      '@type': 'BreadcrumbList',
      itemListElement: trail.map(([name, page], index) => ({
        '@type': 'ListItem', position: index + 1, name, item: new URL(page, site).href,
      })),
    });
    if (/^\/(guides|getting-started|cli|developer)\//.test(path)) {
      graph.push({ '@type': 'TechArticle', headline: searchTitle || title, description,
        url: href, mainEntityOfPage: href, inLanguage: 'zh-CN', image });
    }
  }
  head.push({
    tag: 'script', attrs: { type: 'application/ld+json' },
    content: JSON.stringify({ '@context': 'https://schema.org', '@graph': graph }).replaceAll('<', '\\u003c'),
  });
});
