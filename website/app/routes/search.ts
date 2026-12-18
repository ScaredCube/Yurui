import { createI18nSearchAPI, type AdvancedIndex } from 'fumadocs-core/search/server';
import { getChapterMeta } from '~/lib/chapters';
import { i18n } from '~/lib/i18n';
import { componentsSource, source } from '~/lib/source';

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

    const loc = locale === 'zh' ? 'zh' : 'en';
    const componentPages = componentsSource.getPages(locale);
    for (const page of componentPages) {
      const loaded = await page.data.load();
      const ch = getChapterMeta(page.data.chapter);
      indexes.push({
        id: `component:${loc}:${page.data.story}`,
        title: page.data.title,
        description: page.data.description,
        breadcrumbs: ch ? [loc === 'zh' ? '组件画廊' : 'Components', ch.title[loc]] : undefined,
        url: page.url,
        locale: loc,
        structuredData: loaded.structuredData,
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
