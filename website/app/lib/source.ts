import { llms, loader } from 'fumadocs-core/source';
import { defineDocs } from 'fumadocs-mdx/macro';
import { z } from 'zod';
import { COMPONENT_CHAPTERS, type ChapterMeta } from './chapters';
import { i18n, type Locale } from './i18n';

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

export const componentFrontmatterSchema = z.object({
  title: z.string(),
  description: z.string().optional(),
  icon: z.string().optional(),
  full: z.boolean().optional(),
  chapter: z.string(),
  story: z.string(),
  pkg: z.string(),
  sourceFile: z.string(),
  pkgSymbol: z.string(),
  canvasHeight: z.number(),
  keywords: z.array(z.string()).default([]),
});

export const componentsDocs = defineDocs({
  dir: 'content/components',
  docs: {
    async: true,
    schema: componentFrontmatterSchema,
    postprocess: {
      includeProcessedMarkdown: true,
    },
  },
});

export const componentsSource = loader({
  baseUrl: '/components',
  source: componentsDocs.toFumadocsSource(),
  i18n,
});

export const componentsLlms = llms(componentsSource, {
  renderPage: async (page) => {
    const processed = await page.data.getText('processed');
    return `# ${page.data.title} (${page.url})\n\n${processed}`;
  },
});

export interface ComponentStorySummary {
  url: string;
  chapter: string;
  story: string;
  title: string;
  description: string;
}

export interface ChapterGroup {
  chapter: ChapterMeta;
  stories: ComponentStorySummary[];
}

export function getChapterGroups(locale: Locale): ChapterGroup[] {
  const tree = componentsSource.getPageTree(locale);
  const byUrl = new Map(
    componentsSource.getPages(locale).map((page) => [page.url, page]),
  );

  const orderedByChapter = new Map<string, ComponentStorySummary[]>();
  for (const ch of COMPONENT_CHAPTERS) {
    orderedByChapter.set(ch.id, []);
  }

  for (const node of tree.children) {
    if (node.type !== 'page') continue;
    const page = byUrl.get(node.url);
    if (!page) continue;
    const list = orderedByChapter.get(page.data.chapter);
    if (!list) continue;
    list.push({
      url: page.url,
      chapter: page.data.chapter,
      story: page.data.story,
      title: page.data.title,
      description: page.data.description ?? '',
    });
  }

  return COMPONENT_CHAPTERS.map((chapter) => ({
    chapter,
    stories: orderedByChapter.get(chapter.id) ?? [],
  }));
}
