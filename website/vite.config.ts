import { reactRouter } from '@react-router/dev/vite';
import tailwindcss from '@tailwindcss/vite';
import { fumadocsMdx } from 'fumadocs-mdx/vite';
import { defineConfig } from 'vite';
import tsconfigPaths from 'vite-tsconfig-paths';

function normalizeBase(raw?: string): string {
  if (!raw || raw.trim() === '' || raw.trim() === '/') return '/';
  let s = raw.trim();
  if (!s.startsWith('/')) s = `/${s}`;
  if (!s.endsWith('/')) s = `${s}/`;
  return s;
}

export default defineConfig({
  base: normalizeBase(process.env.BASE_PATH),
  plugins: [fumadocsMdx(), tailwindcss(), reactRouter(), tsconfigPaths()],
});
