import { glob } from 'node:fs/promises';
import type { Config } from '@react-router/dev/config';
import { COMPONENT_ROUTE_SEEDS } from './app/data/component-slugs';

function normalizeBasename(raw?: string): string {
  if (!raw || raw.trim() === '' || raw.trim() === '/') return '/';
  let s = raw.trim();
  if (!s.startsWith('/')) s = `/${s}`;
  if (s.length > 1 && s.endsWith('/')) s = s.slice(0, -1);
  return s;
}

export default {
  ssr: false,
  basename: normalizeBasename(process.env.BASE_PATH),
  async prerender({ getStaticPaths }) {
    const paths = new Set<string>(getStaticPaths());

    for (const prefix of ['', '/zh']) {
      paths.add(prefix || '/');
      paths.add(`${prefix}/components`);
      paths.add(`${prefix}/playground`);
      paths.add(`${prefix}/docs`);

      for (const item of COMPONENT_ROUTE_SEEDS) {
        const compPath = `${prefix}/components/${item.chapter}/${item.story}`;
        paths.add(compPath);
        paths.add(`${compPath}.md`);
      }
    }

    for await (const file of glob('**/*.mdx', { cwd: 'content/docs' })) {
      const normalized = file.replaceAll('\\', '/');
      const isZh = normalized.endsWith('.zh.mdx');
      const base = normalized.replace(/(\.zh)?\.mdx$/, '');
      const slug = base === 'index' ? '' : base.replace(/\/index$/, '');
      const prefix = isZh ? '/zh' : '';
      const docPath = slug ? `${prefix}/docs/${slug}` : `${prefix}/docs`;
      paths.add(docPath);
      paths.add(`${docPath}.md`);
    }

    paths.add('/api/search');
    paths.add('/llms.txt');
    paths.add('/llms-full.txt');
    return Array.from(paths);
  },
} satisfies Config;
