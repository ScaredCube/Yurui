import { type RouteConfig, route } from '@react-router/dev/routes';

export default [
  route(':lang?', 'routes/home.tsx'),
  route(':lang?/components', 'routes/components-index.tsx'),
  route(':lang?/components/:chapter/:story', 'routes/component-story.tsx'),
  route(':lang?/docs/*', 'routes/docs.tsx'),
  route(':lang?/playground', 'routes/playground.tsx'),
  route('api/search', 'routes/search.ts'),
] satisfies RouteConfig;
