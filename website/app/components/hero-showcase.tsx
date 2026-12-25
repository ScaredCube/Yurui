import { useState } from 'react';
import { Check, Code2, Copy, Play } from 'lucide-react';
import { WasmCanvas } from '~/components/wasm-canvas';
import { UI_COPY, type Locale } from '~/lib/i18n';

interface HeroShowcaseProps {
  locale: Locale;
  codeHtml: string;
  rawCode: string;
}

type TabView = 'preview' | 'code';

export function HeroShowcase({ locale, codeHtml, rawCode }: HeroShowcaseProps) {
  const [active, setActive] = useState<TabView>('preview');
  const [copied, setCopied] = useState(false);
  const t = UI_COPY[locale].home;

  const isPreview = active === 'preview';
  const isCode = active === 'code';

  const copyCode = async () => {
    try {
      await navigator.clipboard.writeText(rawCode);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      // Ignore clipboard errors
    }
  };

  const tabSwitcher = (
    <div
      role="tablist"
      aria-label={t.heroCanvasTitle}
      className="yurui-control inline-flex items-center border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-canvas)] p-0.5 text-[11px]"
    >
      <button
        type="button"
        role="tab"
        aria-selected={isPreview}
        onClick={() => setActive('preview')}
        className={`inline-flex items-center gap-1.5 rounded-[4px] px-2.5 py-1 font-medium transition-colors cursor-pointer ${
          isPreview
            ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
            : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
        }`}
      >
        <Play className="h-3 w-3" />
        <span>{t.heroTabPreview}</span>
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={isCode}
        onClick={() => setActive('code')}
        className={`inline-flex items-center gap-1.5 rounded-[4px] px-2.5 py-1 font-medium transition-colors cursor-pointer ${
          isCode
            ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
            : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
        }`}
      >
        <Code2 className="h-3 w-3" />
        <span className="font-mono">{t.heroTabCode}</span>
      </button>
    </div>
  );

  const codeCopyAction = (
    <button
      type="button"
      onClick={copyCode}
      title={t.heroCopyCode}
      aria-label={t.heroCopyCode}
      className="yurui-control inline-flex h-7 items-center gap-1.5 px-2 text-[11px] font-medium text-[var(--yurui-text-secondary)] transition-colors hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
    >
      {copied ? (
        <>
          <Check className="h-3.5 w-3.5 text-[var(--yurui-success)]" />
          <span className="text-[var(--yurui-success)]">{t.copied}</span>
        </>
      ) : (
        <>
          <Copy className="h-3.5 w-3.5" />
          <span className="hidden sm:inline">{t.heroCopyShort}</span>
        </>
      )}
    </button>
  );

  return (
    <WasmCanvas
      story="home-hero"
      title={t.heroCanvasTitle}
      locale={locale}
      height={440}
      headerLeft={
        <span className="truncate font-medium text-[var(--yurui-text-primary)]">
          {t.heroAppLabel}
        </span>
      }
      headerCenter={tabSwitcher}
      headerRight={isCode ? codeCopyAction : undefined}
      bodyOverlay={
        <div
          aria-hidden={!isCode}
          className={`yurui-code-block absolute inset-0 z-20 overflow-auto bg-[var(--yurui-bg-canvas)] px-4 py-3.5 font-mono text-[12px] leading-[1.6] transition-opacity duration-150 ${
            isCode ? 'opacity-100 pointer-events-auto' : 'opacity-0 pointer-events-none'
          }`}
          // Pre-rendered static Shiki HTML generated at build time from HERO_TODO_CODE
          dangerouslySetInnerHTML={{ __html: codeHtml }}
        />
      }
    />
  );
}
