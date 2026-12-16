import { useEffect, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { UI_COPY, type Locale } from '~/lib/i18n';
import { useYuruiTheme } from '~/lib/theme-context';

let highlighterPromise: Promise<import('shiki').Highlighter> | null = null;

async function getGoHighlighter() {
  if (!highlighterPromise) {
    highlighterPromise = import('shiki').then((shiki) =>
      shiki.createHighlighter({
        themes: ['github-dark-default', 'github-light'],
        langs: ['go'],
      }),
    );
  }
  return highlighterPromise;
}

interface CodePanelProps {
  snippet: string;
  fullExample: string;
  locale: Locale;
  filename?: string;
}

export function CodePanel({
  snippet,
  fullExample,
  locale,
  filename = 'main.go',
}: CodePanelProps) {
  const { theme } = useYuruiTheme();
  const [tab, setTab] = useState<'snippet' | 'full'>('snippet');
  const [copied, setCopied] = useState(false);
  const [html, setHtml] = useState<string>('');
  const t = UI_COPY[locale].componentsPage;

  const activeCode = tab === 'snippet' ? snippet : fullExample;

  useEffect(() => {
    let cancelled = false;
    getGoHighlighter()
      .then((hl) => {
        if (cancelled) return;
        const out = hl.codeToHtml(activeCode, {
          lang: 'go',
          theme: theme.mode === 'dark' ? 'github-dark-default' : 'github-light',
        });
        setHtml(out);
      })
      .catch(() => {
        if (!cancelled) setHtml('');
      });
    return () => {
      cancelled = true;
    };
  }, [activeCode, theme.mode]);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(activeCode);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      // Ignore clipboard failures
    }
  };

  return (
    <div className="yurui-container overflow-hidden border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)]">
      <div className="flex h-10 items-center justify-between border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-3.5">
        <div className="flex items-center gap-2">
          <div className="yurui-control inline-flex border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] p-0.5 text-xs">
            <button
              type="button"
              onClick={() => setTab('snippet')}
              className={`rounded-[4px] px-2.5 py-0.5 font-medium transition-colors cursor-pointer ${
                tab === 'snippet'
                  ? 'bg-[var(--yurui-bg-elevated)] text-[var(--yurui-text-primary)]'
                  : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
              }`}
            >
              {t.snippetTab}
            </button>
            <button
              type="button"
              onClick={() => setTab('full')}
              className={`rounded-[4px] px-2.5 py-0.5 font-medium transition-colors cursor-pointer ${
                tab === 'full'
                  ? 'bg-[var(--yurui-bg-elevated)] text-[var(--yurui-text-primary)]'
                  : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
              }`}
            >
              {t.fullTab}
            </button>
          </div>
          {tab === 'full' && (
            <span className="hidden font-mono text-[11px] text-[var(--yurui-text-secondary)] sm:inline">
              {filename}
            </span>
          )}
        </div>

        <button
          type="button"
          onClick={handleCopy}
          className="yurui-control inline-flex h-7 items-center gap-1.5 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] px-2.5 text-xs font-medium text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
        >
          {copied ? (
            <>
              <Check className="h-3.5 w-3.5 text-[var(--yurui-success)]" />
              <span className="text-[var(--yurui-text-primary)]">{UI_COPY[locale].home.copied}</span>
            </>
          ) : (
            <>
              <Copy className="h-3.5 w-3.5" />
              <span>{t.copyCode}</span>
            </>
          )}
        </button>
      </div>

      <div className="max-h-[420px] overflow-auto bg-[var(--yurui-bg-canvas)] text-[12.5px] leading-relaxed">
        {html ? (
          <div
            className="p-4 [&_pre]:!m-0 [&_pre]:!bg-transparent [&_pre]:!p-0 [&_code]:font-mono"
            dangerouslySetInnerHTML={{ __html: html }}
          />
        ) : (
          <pre className="p-4 font-mono text-[var(--yurui-text-primary)]">
            <code>{activeCode}</code>
          </pre>
        )}
      </div>
    </div>
  );
}
