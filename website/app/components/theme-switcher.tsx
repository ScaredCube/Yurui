import { useEffect, useRef, useState } from 'react';
import { ChevronDown, Moon, Palette, Sun } from 'lucide-react';
import { UI_COPY, type Locale } from '~/lib/i18n';
import {
  useYuruiTheme,
  type ThemeContrast,
  type ThemePreset,
} from '~/lib/theme-context';

export function ThemeSwitcher({ locale }: { locale: Locale }) {
  const { theme, setMode, setPreset, setContrast } = useYuruiTheme();
  const [open, setOpen] = useState(false);
  const popRef = useRef<HTMLDivElement>(null);
  const t = UI_COPY[locale].theme;

  useEffect(() => {
    if (!open) return;
    function onDocClick(e: MouseEvent) {
      if (popRef.current && !popRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false);
    }
    document.addEventListener('mousedown', onDocClick);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDocClick);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={popRef} className="relative flex items-center gap-1.5">
      <button
        type="button"
        onClick={() => setMode(theme.mode === 'dark' ? 'light' : 'dark')}
        title={theme.mode === 'dark' ? t.light : t.dark}
        aria-label={theme.mode === 'dark' ? t.light : t.dark}
        className="yurui-control inline-flex h-8 w-8 items-center justify-center border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
      >
        {theme.mode === 'dark' ? <Moon className="h-3.5 w-3.5" /> : <Sun className="h-3.5 w-3.5" />}
      </button>

      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        aria-haspopup="dialog"
        className="yurui-control inline-flex h-8 items-center gap-1.5 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] px-2.5 text-xs font-medium text-[var(--yurui-text-primary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)] cursor-pointer"
      >
        <span className="hidden sm:inline">{t.presets[theme.preset]}</span>
        <Palette className="h-3.5 w-3.5 sm:hidden" />
        <ChevronDown className="h-3.5 w-3.5 text-[var(--yurui-text-secondary)]" />
      </button>

      {open && (
        <div
          role="dialog"
          aria-label={t.title}
          className="yurui-container absolute right-0 top-10 z-50 w-72 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-elevated)] p-4 text-xs"
          style={{ boxShadow: 'var(--yurui-shadow-overlay)' }}
        >
          <div className="mb-3 flex items-center justify-between">
            <span className="text-[13px] font-semibold text-[var(--yurui-text-primary)]">
              {t.title}
            </span>
          </div>

          <div className="space-y-3">
            {/* Mode */}
            <div className="flex items-center justify-between gap-2">
              <span className="text-[var(--yurui-text-secondary)]">{t.mode}</span>
              <div className="yurui-control inline-flex border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-0.5">
                {(['dark', 'light'] as const).map((m) => {
                  const active = theme.mode === m;
                  return (
                    <button
                      key={m}
                      type="button"
                      onClick={() => setMode(m)}
                      className={`rounded-[4px] px-2.5 py-1 font-medium transition-colors cursor-pointer ${
                        active
                          ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
                          : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
                      }`}
                    >
                      {m === 'dark' ? t.dark : t.light}
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Palette */}
            <div className="space-y-1.5">
              <span className="block text-[var(--yurui-text-secondary)]">{t.palette}</span>
              <div className="grid grid-cols-3 gap-1.5">
                {(['lavender', 'sakura', 'ink'] as ThemePreset[]).map((p) => {
                  const active = theme.preset === p;
                  return (
                    <button
                      key={p}
                      type="button"
                      onClick={() => setPreset(p)}
                      className={`yurui-control flex items-center justify-center border px-2 py-1.5 font-medium transition-colors cursor-pointer ${
                        active
                          ? 'border-[var(--yurui-accent)] bg-[var(--yurui-bg-hover)] text-[var(--yurui-text-primary)]'
                          : 'border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] text-[var(--yurui-text-secondary)] hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)]'
                      }`}
                    >
                      <span className="truncate">
                        {p === 'ink' ? 'Ink' : p.charAt(0).toUpperCase() + p.slice(1)}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Contrast */}
            <div className="flex items-center justify-between gap-2">
              <span className="text-[var(--yurui-text-secondary)]">{t.contrast}</span>
              <div className="yurui-control inline-flex border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] p-0.5">
                {(['standard', 'medium', 'high'] as ThemeContrast[]).map((c) => {
                  const active = theme.contrast === c;
                  const label =
                    c === 'standard' ? t.standard : c === 'medium' ? t.medium : t.high;
                  return (
                    <button
                      key={c}
                      type="button"
                      onClick={() => setContrast(c)}
                      className={`rounded-[4px] px-2 py-1 font-medium transition-colors cursor-pointer ${
                        active
                          ? 'bg-[var(--yurui-accent)] text-[var(--yurui-accent-text)]'
                          : 'text-[var(--yurui-text-secondary)] hover:text-[var(--yurui-text-primary)]'
                      }`}
                    >
                      {label}
                    </button>
                  );
                })}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
