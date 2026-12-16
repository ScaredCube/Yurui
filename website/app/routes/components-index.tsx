import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router';
import { Search } from 'lucide-react';
import { SiteHeader } from '~/components/site-header';
import { CHAPTERS, getStoriesByChapter } from '~/data/components';
import { UI_COPY, localePath, resolveLocale } from '~/lib/i18n';

export function meta() {
  return [{ title: 'Components — Yurui' }];
}

export default function ComponentsIndexPage() {
  const { lang } = useParams();
  const locale = resolveLocale(lang);
  const t = UI_COPY[locale].componentsPage;
  const [query, setQuery] = useState('');

  const filteredByChapter = useMemo(() => {
    const q = query.trim().toLowerCase();
    return CHAPTERS.map((chap) => {
      const items = getStoriesByChapter(chap.id).filter((st) => {
        if (!q) return true;
        const hay = [
          st.title.en,
          st.title.zh,
          st.summary.en,
          st.summary.zh,
          st.pkgSymbol,
          st.sourceFile,
          ...st.keywords,
        ]
          .join(' ')
          .toLowerCase();
        return hay.includes(q);
      });
      return { chapter: chap, items };
    }).filter((group) => group.items.length > 0);
  }, [query]);

  return (
    <div className="flex min-h-screen flex-col bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} />

      <main className="mx-auto w-full max-w-[1160px] flex-1 px-4 py-12 sm:px-6 lg:py-16">
        <div className="space-y-4">
          <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">{t.title}</h1>
          <p className="max-w-2xl text-[15px] text-[var(--yurui-text-secondary)]">{t.subtitle}</p>
        </div>

        {/* elygpui-inspired bottom-bordered search input */}
        <div className="relative mt-10 border-b border-[var(--yurui-border-strong)] pb-2.5">
          <Search className="pointer-events-none absolute left-0 top-1.5 h-4 w-4 text-[var(--yurui-text-secondary)]" />
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t.searchPlaceholder}
            className="w-full bg-transparent pl-7 text-base text-[var(--yurui-text-primary)] placeholder:text-[var(--yurui-text-disabled)] focus:outline-none"
          />
        </div>

        <div className="mt-6 divide-y divide-[var(--yurui-border-subtle)]">
          {filteredByChapter.length === 0 ? (
            <div className="py-16 text-center text-sm text-[var(--yurui-text-secondary)]">
              {t.empty}
            </div>
          ) : (
            filteredByChapter.map(({ chapter, items }) => (
              <div
                key={chapter.id}
                className="grid gap-4 py-7 md:grid-cols-12 md:items-baseline md:gap-8"
              >
                <div className="font-mono text-xs text-[var(--yurui-text-secondary)] md:col-span-1">
                  {chapter.number}
                </div>

                <div className="md:col-span-4">
                  <h2 className="text-base font-semibold text-[var(--yurui-text-primary)]">
                    {chapter.title[locale]}
                  </h2>
                  <p className="mt-1 text-xs leading-relaxed text-[var(--yurui-text-secondary)]">
                    {chapter.description[locale]}
                  </p>
                </div>

                <div className="flex flex-wrap gap-2 md:col-span-7">
                  {items.map((st) => (
                    <Link
                      key={st.id}
                      to={localePath(locale, `/components/${st.chapterId}/${st.slug}`)}
                      className="yurui-control inline-flex items-center gap-1.5 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-3 py-1.5 text-xs font-medium text-[var(--yurui-text-primary)] transition-colors hover:border-[var(--yurui-accent)] hover:bg-[var(--yurui-bg-hover)]"
                    >
                      <span>{st.title[locale]}</span>
                    </Link>
                  ))}
                </div>
              </div>
            ))
          )}
        </div>
      </main>
    </div>
  );
}
