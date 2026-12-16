import { type RouteConfig, route } from '@react-router/dev/routes';

export default [
  route(':lang?', 'routes/home.tsx'),
  route(':lang?/components', 'routes/components-index.tsx'),
  route(':lang?/components/:chapter/:story', 'routes/component-story.tsx'),
  route(':lang?/docs/*', 'routes/docs.tsx'),
  route(':lang?/playground', 'routes/playground.tsx'),
  route('api/search', 'routes/search.ts'),
  route('llms.txt', 'routes/llms.txt.ts'),
  route('llms-full.txt', 'routes/llms-full.txt.ts'),
  route('docs.md', 'routes/llms.md.ts', { id: 'llms-docs-index-en' }),
  route('zh/docs.md', 'routes/llms.md.ts', { id: 'llms-docs-index-zh' }),
  route('docs/:slug.md', 'routes/llms.md.ts', { id: 'llms-docs-page-en' }),
  route('zh/docs/:slug.md', 'routes/llms.md.ts', { id: 'llms-docs-page-zh' }),
  route('components/:chapter/:story.md', 'routes/llms.md.ts', { id: 'llms-components-page-en' }),
  route('zh/components/:chapter/:story.md', 'routes/llms.md.ts', { id: 'llms-components-page-zh' }),
] satisfies RouteConfig;
