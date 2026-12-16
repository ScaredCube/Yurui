import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router';
import { ArrowLeft, ArrowRight, ChevronDown, ExternalLink, FileCode2, Search } from 'lucide-react';
import { CodePanel } from '~/components/code-panel';
import { SiteHeader } from '~/components/site-header';
import { WasmCanvas } from '~/components/wasm-canvas';
import {
  CHAPTERS,
  STORIES,
  buildFullExample,
  getAdjacentStories,
  getChapter,
  getStoriesByChapter,
  getStory,
} from '~/data/components';
import { UI_COPY, localePath, resolveLocale } from '~/lib/i18n';

export function meta({ params }: { params: { chapter?: string; story?: string } }) {
  const st =
    params.chapter && params.story ? getStory(params.chapter, params.story) : STORIES[0];
  return [{ title: st ? `${st.title.en} — Yurui Components` : 'Components — Yurui' }];
}

export default function ComponentStoryPage() {
  const { lang, chapter, story } = useParams();
  const locale = resolveLocale(lang);
  const t = UI_COPY[locale].componentsPage;

  const activeStory = (chapter && story ? getStory(chapter, story) : undefined) || STORIES[0];
  const activeChapter = getChapter(activeStory.chapterId) || CHAPTERS[0];
  const { prev, next } = getAdjacentStories(activeStory.id);
  const fullExample = useMemo(() => buildFullExample(activeStory), [activeStory]);

  const [sidebarQuery, setSidebarQuery] = useState('');
  const [mobileChaptersOpen, setMobileChaptersOpen] = useState(false);

  const filteredChapters = useMemo(() => {
    const q = sidebarQuery.trim().toLowerCase();
    return CHAPTERS.map((ch) => ({
      chapter: ch,
      items: getStoriesByChapter(ch.id).filter((st) => {
        if (!q) return true;
        return [st.title.en, st.title.zh, st.pkgSymbol, ...st.keywords]
          .join(' ')
          .toLowerCase()
          .includes(q);
      }),
    })).filter((g) => g.items.length > 0);
  }, [sidebarQuery]);

  const githubUrl = `https://github.com/ScaredCube/Yurui/blob/main/${activeStory.sourceFile}`;
  const pkgUrl = `https://pkg.go.dev/github.com/ScaredCube/Yurui/${activeStory.pkg}#${activeStory.pkgSymbol}`;

  const SidebarTree = (
    <div className="space-y-4">
      <div className="relative">
        <Search className="pointer-events-none absolute left-2.5 top-2.5 h-3.5 w-3.5 text-[var(--yurui-text-secondary)]" />
        <input
          type="search"
          value={sidebarQuery}
          onChange={(e) => setSidebarQuery(e.target.value)}
          placeholder={t.searchPlaceholder}
          className="yurui-control h-8 w-full border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] pl-8 pr-2.5 text-xs text-[var(--yurui-text-primary)] placeholder:text-[var(--yurui-text-disabled)] focus:border-[var(--yurui-accent)] focus:outline-none"
        />
      </div>

      <div className="space-y-4">
        {filteredChapters.map(({ chapter: ch, items }) => (
          <div key={ch.id} className="space-y-1">
            <div className="flex items-center justify-between px-2 py-1 text-[11px] font-semibold uppercase tracking-wider text-[var(--yurui-text-secondary)]">
              <span>{ch.title[locale]}</span>
              <span className="font-mono text-[10px] opacity-70">{ch.number}</span>
            </div>
            <div className="space-y-0.5">
              {items.map((item) => {
                const isActive = item.id === activeStory.id;
                return (
                  <Link
                    key={item.id}
                    to={localePath(locale, `/components/${item.chapterId}/${item.slug}`)}
                    onClick={() => setMobileChaptersOpen(false)}
                    className={`yurui-control flex items-center justify-between px-2.5 py-1.5 text-[13px] transition-colors ${
                      isActive
                        ? 'bg-[var(--yurui-bg-muted)] font-medium text-[var(--yurui-accent)]'
                        : 'text-[var(--yurui-text-secondary)] hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)]'
                    }`}
                  >
                    <span className="truncate">{item.title[locale]}</span>
                  </Link>
                );
              })}
            </div>
          </div>
        ))}
      </div>
    </div>
  );

  return (
    <div className="flex min-h-screen flex-col bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} />

      <div className="mx-auto flex w-full max-w-[1360px] flex-1 gap-8 px-4 py-8 sm:px-6">
        {/* Left Sticky Sidebar */}
        <aside className="hidden w-64 shrink-0 lg:block">
          <div className="sticky top-[76px] max-h-[calc(100vh-100px)] overflow-y-auto pr-2">
            {SidebarTree}
          </div>
        </aside>

        {/* Main Gallery Article */}
        <main className="min-w-0 flex-1 space-y-8 pb-10">
          {/* Mobile chapter selector */}
          <div className="lg:hidden">
            <button
              type="button"
              onClick={() => setMobileChaptersOpen((v) => !v)}
              className="yurui-control flex w-full items-center justify-between border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-3.5 py-2 text-xs font-medium text-[var(--yurui-text-primary)] cursor-pointer"
            >
              <span>
                {activeChapter.title[locale]} / {activeStory.title[locale]}
              </span>
              <ChevronDown className="h-4 w-4 text-[var(--yurui-text-secondary)]" />
            </button>
            {mobileChaptersOpen && (
              <div className="yurui-container mt-2 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-4">
                {SidebarTree}
              </div>
            )}
          </div>

          {/* Breadcrumb & Header */}
          <div className="space-y-3">
            <div className="flex flex-wrap items-center gap-2 text-xs text-[var(--yurui-text-secondary)]">
              <Link
                to={localePath(locale, '/components')}
                className="hover:text-[var(--yurui-text-primary)]"
              >
                {UI_COPY[locale].nav.components}
              </Link>
              <span>/</span>
              <span>
                {activeChapter.number} {activeChapter.title[locale]}
              </span>
            </div>

            <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
              {activeStory.title[locale]}
            </h1>
            <p className="max-w-3xl text-[15px] leading-relaxed text-[var(--yurui-text-secondary)]">
              {activeStory.summary[locale]}
            </p>
          </div>

          {/* Live Native WebAssembly Stage */}
          <WasmCanvas
            story={activeStory.id}
            title={activeStory.title[locale]}
            locale={locale}
            height={activeStory.canvasHeight}
            keepAlive
          />

          {/* Runnable Go Source Panel */}
          <CodePanel
            snippet={activeStory.snippet}
            fullExample={fullExample}
            locale={locale}
            filename={`${activeStory.slug}_main.go`}
          />

          {/* Compact Gallery API Quick-Reference Card */}
          <section className="yurui-container border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-5 sm:p-6">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--yurui-border-subtle)] pb-4">
              <h2 className="text-sm font-semibold text-[var(--yurui-text-primary)]">
                {t.apiTitle}
              </h2>
              <div className="flex flex-wrap items-center gap-3 text-xs">
                <a
                  href={githubUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]"
                >
                  <FileCode2 className="h-3.5 w-3.5" />
                  <span>{t.viewSource}</span>
                </a>
                <a
                  href={pkgUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 text-[var(--yurui-accent)] hover:underline"
                >
                  <span>{t.pkgGoDev}</span>
                  <ExternalLink className="h-3.5 w-3.5" />
                </a>
              </div>
            </div>

            <div className="mt-4 grid gap-6 md:grid-cols-2">
              <div className="space-y-2">
                <div className="text-xs font-medium text-[var(--yurui-text-secondary)]">
                  {t.constructors}
                </div>
                <div className="space-y-1.5">
                  {activeStory.constructors.map((sig) => (
                    <div
                      key={sig}
                      className="yurui-control overflow-x-auto border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] px-3 py-1.5 font-mono text-[11.5px] text-[var(--yurui-text-primary)]"
                    >
                      {sig}
                    </div>
                  ))}
                </div>
              </div>

              <div className="space-y-2">
                <div className="text-xs font-medium text-[var(--yurui-text-secondary)]">
                  {t.methods}
                </div>
                <div className="space-y-1.5">
                  {activeStory.methods.map((m) => (
                    <div
                      key={m}
                      className="yurui-control overflow-x-auto border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] px-3 py-1.5 font-mono text-[11.5px] text-[var(--yurui-text-secondary)]"
                    >
                      {m}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </section>

          {/* Prev / Next Navigation */}
          <nav
            aria-label="Pagination"
            className="grid gap-3 border-t border-[var(--yurui-border-subtle)] pt-6 sm:grid-cols-2"
          >
            {prev ? (
              <Link
                to={localePath(locale, `/components/${prev.chapterId}/${prev.slug}`)}
                className="yurui-container flex items-center gap-3 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-4 transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)]"
              >
                <ArrowLeft className="h-4 w-4 shrink-0 text-[var(--yurui-text-secondary)]" />
                <div className="min-w-0">
                  <div className="text-[11px] text-[var(--yurui-text-secondary)]">{t.prev}</div>
                  <div className="truncate text-sm font-medium text-[var(--yurui-text-primary)]">
                    {prev.title[locale]}
                  </div>
                </div>
              </Link>
            ) : (
              <div />
            )}

            {next && (
              <Link
                to={localePath(locale, `/components/${next.chapterId}/${next.slug}`)}
                className="yurui-container flex items-center justify-end gap-3 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-4 text-right transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)]"
              >
                <div className="min-w-0">
                  <div className="text-[11px] text-[var(--yurui-text-secondary)]">{t.next}</div>
                  <div className="truncate text-sm font-medium text-[var(--yurui-text-primary)]">
                    {next.title[locale]}
                  </div>
                </div>
                <ArrowRight className="h-4 w-4 shrink-0 text-[var(--yurui-text-secondary)]" />
              </Link>
            )}
          </nav>
        </main>
      </div>
    </div>
  );
}
