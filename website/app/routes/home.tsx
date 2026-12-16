import { useState } from 'react';
import { Link, useParams } from 'react-router';
import { ArrowRight, Check, Copy, ExternalLink, Layers } from 'lucide-react';
import { SiteHeader } from '~/components/site-header';
import { WasmCanvas } from '~/components/wasm-canvas';
import { CHAPTERS, getStoriesByChapter } from '~/data/components';
import { UI_COPY, localePath, resolveLocale } from '~/lib/i18n';
import { useYuruiTheme, type ThemeContrast, type ThemePreset } from '~/lib/theme-context';

export function meta() {
  return [
    { title: 'Yurui — Warm & Quiet Native UI for MyGo' },
    {
      name: 'description',
      content:
        'Warm & Quiet opaque native UI component library for MyGo, running live in the browser via Go WebAssembly and WebGL 2.',
    },
  ];
}

const INSTALL_CMD = 'go get github.com/ScaredCube/Yurui';

const PRESET_CARDS: {
  id: ThemePreset;
  name: string;
  desc: { en: string; zh: string };
  dark: { canvas: string; surface: string; accent: string; border: string };
  light: { canvas: string; surface: string; accent: string; border: string };
}[] = [
  {
    id: 'lavender',
    name: 'Lavender',
    desc: { en: 'Muted lavender-gray palette (Default)', zh: '柔和薰衣草灰调（默认）' },
    dark: { canvas: '#141318', surface: '#1C1B20', accent: '#CDBDFF', border: '#48454E' },
    light: { canvas: '#F9F7FE', surface: '#FCFBFF', accent: '#7858D6', border: '#D1C9E6' },
  },
  {
    id: 'sakura',
    name: 'Sakura',
    desc: { en: 'Warm plum and sakura highlights', zh: '温润梅红与樱花强调色' },
    dark: { canvas: '#191113', surface: '#22191C', accent: '#FFB0C8', border: '#514347' },
    light: { canvas: '#FFF9FA', surface: '#FFFCFD', accent: '#D42B69', border: '#E2C6CC' },
  },
  {
    id: 'ink',
    name: 'Monochrome Ink',
    desc: { en: 'Minimal neutral ink on warm paper', zh: '温暖中性纸面上的极简水墨' },
    dark: { canvas: '#141413', surface: '#1C1C1A', accent: '#F2F1ED', border: '#383834' },
    light: { canvas: '#F7F6F3', surface: '#FFFFFF', accent: '#1C1B18', border: '#DCD8CF' },
  },
];

export default function HomePage() {
  const { lang } = useParams();
  const locale = resolveLocale(lang);
  const t = UI_COPY[locale].home;
  const themeCopy = UI_COPY[locale].theme;
  const { theme, setPreset, setMode, setContrast } = useYuruiTheme();
  const [copiedCmd, setCopiedCmd] = useState(false);

  const copyInstall = async () => {
    try {
      await navigator.clipboard.writeText(INSTALL_CMD);
      setCopiedCmd(true);
      setTimeout(() => setCopiedCmd(false), 1600);
    } catch {
      // Ignore clipboard failures
    }
  };

  return (
    <div className="flex min-h-screen flex-col bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} />

      <main className="flex-1">
        {/* Hero Section */}
        <section className="border-b border-[var(--yurui-border-subtle)]">
          <div className="mx-auto max-w-[1360px] px-4 py-14 sm:px-6 lg:py-20">
            <div className="grid items-center gap-10 lg:grid-cols-12 lg:gap-12">
              <div className="space-y-6 lg:col-span-5">
                <h1 className="text-4xl font-semibold tracking-tight text-[var(--yurui-text-primary)] sm:text-5xl lg:text-[52px] lg:leading-[1.06]">
                  {t.heroTitle}
                </h1>

                <p className="max-w-lg text-[15px] leading-relaxed text-[var(--yurui-text-secondary)] sm:text-base">
                  {t.heroSub}
                </p>

                <div className="flex flex-wrap items-center gap-3 pt-1">
                  <Link
                    to={localePath(locale, '/components')}
                    className="inline-flex h-10 items-center gap-2 rounded-full bg-[var(--yurui-accent)] px-5 text-sm font-medium text-[var(--yurui-accent-text)] transition-opacity hover:opacity-90"
                  >
                    <span>{t.browseCta}</span>
                    <ArrowRight className="h-4 w-4" />
                  </Link>

                  <Link
                    to={localePath(locale, '/playground')}
                    className="inline-flex h-10 items-center gap-2 rounded-full border border-[var(--yurui-border-strong)] bg-[var(--yurui-bg-surface)] px-5 text-sm font-medium text-[var(--yurui-text-primary)] transition-colors hover:bg-[var(--yurui-bg-hover)]"
                  >
                    <Layers className="h-4 w-4 text-[var(--yurui-accent)]" />
                    <span>{t.playgroundCta}</span>
                  </Link>
                </div>

                <div className="pt-2">
                  <button
                    type="button"
                    onClick={copyInstall}
                    title={t.installHint}
                    className="yurui-control inline-flex items-center gap-3 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-3.5 py-2 font-mono text-xs text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
                  >
                    <span className="select-all text-[var(--yurui-text-primary)]">$ {INSTALL_CMD}</span>
                    {copiedCmd ? (
                      <Check className="h-3.5 w-3.5 text-[var(--yurui-success)]" />
                    ) : (
                      <Copy className="h-3.5 w-3.5" />
                    )}
                  </button>
                </div>
              </div>

              <div className="lg:col-span-7">
                <WasmCanvas
                  story="home-hero"
                  title={t.heroCanvasTitle}
                  locale={locale}
                  height={420}
                />
              </div>
            </div>
          </div>
        </section>

        {/* 4 Alternating Live Feature Bands */}
        {t.liveFeatures.map((feat, idx) => {
          const reversed = idx % 2 === 1;
          return (
            <section
              key={feat.story}
              className="border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)]"
            >
              <div className="mx-auto max-w-[1360px] px-4 py-16 sm:px-6 lg:py-22">
                <div className="grid items-center gap-10 lg:grid-cols-12 lg:gap-12">
                  <div className={`space-y-4 lg:col-span-4 ${reversed ? 'lg:order-2' : ''}`}>
                    <div className="font-mono text-xs text-[var(--yurui-accent)]">
                      {feat.index}
                    </div>
                    <h2 className="text-3xl font-semibold tracking-tight text-[var(--yurui-text-primary)] sm:text-4xl">
                      {feat.title}
                    </h2>
                    <p className="text-[15px] leading-relaxed text-[var(--yurui-text-secondary)]">
                      {feat.desc}
                    </p>
                    <div className="pt-2">
                      <Link
                        to={feat.linkHref}
                        className="inline-flex items-center gap-1.5 text-sm font-medium text-[var(--yurui-accent)] hover:underline"
                      >
                        <span>{feat.linkText}</span>
                        <ArrowRight className="h-3.5 w-3.5" />
                      </Link>
                    </div>
                  </div>

                  <div className={`lg:col-span-8 ${reversed ? 'lg:order-1' : ''}`}>
                    <WasmCanvas
                      story={feat.story}
                      title={feat.canvasTitle}
                      locale={locale}
                      height={430}
                    />
                  </div>
                </div>
              </div>
            </section>
          );
        })}

        {/* Three Opaque Palettes & Live Theme Matrix */}
        <section className="border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)]">
          <div className="mx-auto max-w-[1360px] px-4 py-16 sm:px-6 lg:py-20">
            <div className="flex flex-col justify-between gap-6 md:flex-row md:items-end">
              <div className="max-w-xl space-y-3">
                <h2 className="text-3xl font-semibold tracking-tight text-[var(--yurui-text-primary)]">
                  {t.themeBandTitle}
                </h2>
                <p className="text-[15px] leading-relaxed text-[var(--yurui-text-secondary)]">
                  {t.themeBandSub}
                </p>
              </div>

              <div className="flex flex-wrap items-center gap-2">
                <div className="yurui-control inline-flex border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] p-0.5 text-xs">
                  {(['dark', 'light'] as const).map((m) => (
                    <button
                      key={m}
                      type="button"
                      onClick={() => setMode(m)}
                      className={`rounded-[4px] px-3 py-1.5 font-medium transition-colors cursor-pointer ${
                        theme.mode === m
                          ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
                          : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
                      }`}
                    >
                      {m === 'dark' ? themeCopy.dark : themeCopy.light}
                    </button>
                  ))}
                </div>

                <div className="yurui-control inline-flex border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] p-0.5 text-xs">
                  {(['standard', 'medium', 'high'] as ThemeContrast[]).map((c) => (
                    <button
                      key={c}
                      type="button"
                      onClick={() => setContrast(c)}
                      className={`rounded-[4px] px-2.5 py-1.5 font-medium transition-colors cursor-pointer ${
                        theme.contrast === c
                          ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
                          : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
                      }`}
                    >
                      {c === 'standard'
                        ? themeCopy.standard
                        : c === 'medium'
                          ? themeCopy.medium
                          : themeCopy.high}
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="mt-8 grid gap-4 md:grid-cols-3">
              {PRESET_CARDS.map((card) => {
                const active = theme.preset === card.id;
                return (
                  <button
                    key={card.id}
                    type="button"
                    onClick={() => setPreset(card.id)}
                    className={`yurui-container group flex flex-col justify-between border p-5 text-left transition-colors cursor-pointer ${
                      active
                        ? 'border-[var(--yurui-accent)] bg-[var(--yurui-bg-elevated)]'
                        : 'border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] hover:border-[var(--yurui-border-strong)]'
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-base font-semibold text-[var(--yurui-text-primary)]">
                        {card.name}
                      </span>
                      <span
                        className={`text-xs ${
                          active ? 'text-[var(--yurui-accent)]' : 'text-[var(--yurui-text-secondary)] opacity-60'
                        }`}
                      >
                        {active ? 'Active' : 'Apply'}
                      </span>
                    </div>
                    <p className="mt-2 text-xs text-[var(--yurui-text-secondary)]">
                      {card.desc[locale]}
                    </p>
                  </button>
                );
              })}
            </div>
          </div>
        </section>

        {/* 5 Chapters Directory */}
        <section className="border-b border-[var(--yurui-border-subtle)]">
          <div className="mx-auto max-w-[1360px] px-4 py-16 sm:px-6 lg:py-20">
            <div className="mb-10 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
              <div>
                <h2 className="text-3xl font-semibold tracking-tight text-[var(--yurui-text-primary)]">
                  {t.chaptersTitle}
                </h2>
                <p className="mt-2 text-sm text-[var(--yurui-text-secondary)]">{t.chaptersSub}</p>
              </div>
              <Link
                to={localePath(locale, '/components')}
                className="inline-flex items-center gap-1.5 text-sm font-medium text-[var(--yurui-accent)] hover:underline"
              >
                <span>{t.browseCta}</span>
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            </div>

            <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
              {CHAPTERS.map((chap) => {
                const items = getStoriesByChapter(chap.id);
                return (
                  <div
                    key={chap.id}
                    className="yurui-container border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-5"
                  >
                    <span className="font-mono text-xs text-[var(--yurui-accent)]">
                      {chap.number}
                    </span>
                    <h3 className="mt-2 text-lg font-semibold text-[var(--yurui-text-primary)]">
                      {chap.title[locale]}
                    </h3>
                    <p className="mt-1 text-xs leading-relaxed text-[var(--yurui-text-secondary)]">
                      {chap.description[locale]}
                    </p>
                    <div className="mt-4 flex flex-wrap gap-1.5">
                      {items.map((st) => (
                        <Link
                          key={st.id}
                          to={localePath(locale, `/components/${st.chapterId}/${st.slug}`)}
                          className="yurui-control border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] px-2.5 py-1 text-xs text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)]"
                        >
                          {st.title[locale]}
                        </Link>
                      ))}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </section>

        {/* Bottom CTA */}
        <section>
          <div className="mx-auto max-w-[1360px] px-4 py-16 sm:px-6 lg:py-22">
            <div className="yurui-container flex flex-col items-start justify-between gap-8 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-8 lg:flex-row lg:items-center lg:p-10">
              <div className="space-y-2">
                <h2 className="text-3xl font-semibold tracking-tight text-[var(--yurui-text-primary)]">
                  {t.ctaTitle}
                </h2>
                <p className="text-sm text-[var(--yurui-text-secondary)]">{t.ctaSub}</p>
              </div>

              <div className="flex flex-wrap items-center gap-3">
                <Link
                  to={localePath(locale, '/components')}
                  className="inline-flex h-10 items-center gap-2 rounded-full bg-[var(--yurui-accent)] px-5 text-sm font-medium text-[var(--yurui-accent-text)] transition-opacity hover:opacity-90"
                >
                  <span>{t.browseCta}</span>
                  <ArrowRight className="h-4 w-4" />
                </Link>
                <Link
                  to={localePath(locale, '/docs')}
                  className="inline-flex h-10 items-center gap-2 rounded-full border border-[var(--yurui-border-strong)] bg-[var(--yurui-bg-canvas)] px-5 text-sm font-medium text-[var(--yurui-text-primary)] transition-colors hover:bg-[var(--yurui-bg-hover)]"
                >
                  <span>{t.readDocs}</span>
                </Link>
                <a
                  href="https://pkg.go.dev/github.com/ScaredCube/Yurui/yui"
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex h-10 items-center gap-1.5 px-3 text-sm text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]"
                >
                  <span>pkg.go.dev</span>
                  <ExternalLink className="h-3.5 w-3.5" />
                </a>
              </div>
            </div>
          </div>
        </section>
      </main>
    </div>
  );
}
