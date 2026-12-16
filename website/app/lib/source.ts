import { llms, loader } from 'fumadocs-core/source';
import { defineDocs } from 'fumadocs-mdx/macro';
import { i18n } from './i18n';

export const docs = defineDocs({
  dir: 'content/docs',
  docs: {
    async: true,
    postprocess: {
      includeProcessedMarkdown: true,
    },
  },
});

export const source = loader({
  baseUrl: '/docs',
  source: docs.toFumadocsSource(),
  i18n,
});

export const docsLlms = llms(source, {
  renderPage: async (page) => {
    const processed = await page.data.getText('processed');
    return `# ${page.data.title} (${page.url})\n\n${processed}`;
  },
});
