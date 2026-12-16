import { createI18nSearchAPI, type AdvancedIndex } from 'fumadocs-core/search/server';
import { CHAPTERS, STORIES } from '~/data/components';
import { i18n, localePath } from '~/lib/i18n';
import { source } from '~/lib/source';

type I18nAdvancedIndex = AdvancedIndex & { locale: string };

async function buildAllIndexes(): Promise<I18nAdvancedIndex[]> {
  const indexes: I18nAdvancedIndex[] = [];

  for (const locale of i18n.languages) {
    const pages = source.getPages(locale);
    for (const page of pages) {
      const loaded = await page.data.load();
      indexes.push({
        id: `doc:${locale}:${page.url}`,
        title: page.data.title,
        description: page.data.description,
        url: page.url,
        locale,
        structuredData: loaded.structuredData,
      });
    }

    for (const st of STORIES) {
      const ch = CHAPTERS.find((c) => c.id === st.chapterId);
      const loc = locale === 'zh' ? 'zh' : 'en';
      const url = localePath(loc, `/components/${st.chapterId}/${st.slug}`);
      indexes.push({
        id: `component:${loc}:${st.id}`,
        title: st.title[loc],
        description: st.summary[loc],
        breadcrumbs: ch ? [loc === 'zh' ? '组件画廊' : 'Components', ch.title[loc]] : undefined,
        url,
        locale: loc,
        structuredData: {
          headings: [
            { id: 'constructors', content: st.constructors.join(' ') },
            { id: 'methods', content: st.methods.join(' ') },
          ],
          contents: [
            {
              heading: 'constructors',
              content: `${st.summary[loc]} ${st.pkgSymbol} ${st.sourceFile} ${st.keywords.join(' ')}`,
            },
          ],
        },
      });
    }
  }

  return indexes;
}

export async function loader() {
  const indexes = await buildAllIndexes();
  const server = createI18nSearchAPI('advanced', {
    i18n,
    indexes,
  });
  return server.staticGET();
}
