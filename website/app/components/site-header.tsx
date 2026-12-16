import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router';
import { useSearchContext } from 'fumadocs-ui/contexts/search';
import { Languages, Menu, Search, X } from 'lucide-react';
import { ThemeSwitcher } from './theme-switcher';
import {
  UI_COPY,
  localePath,
  switchLocalePathname,
  type Locale,
} from '~/lib/i18n';

function GitHubIcon({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className} aria-hidden="true">
      <path d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0 1 12 6.844a9.59 9.59 0 0 1 2.504.337c1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0 0 22 12.017C22 6.484 17.522 2 12 2Z" />
    </svg>
  );
}

export function SiteHeader({
  locale,
  fullWidth = false,
}: {
  locale: Locale;
  fullWidth?: boolean;
}) {
  const { setOpenSearch } = useSearchContext();
  const location = useLocation();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);
  const t = UI_COPY[locale].nav;

  const navItems = [
    { label: t.components, to: localePath(locale, '/components') },
    { label: t.docs, to: localePath(locale, '/docs') },
    { label: t.playground, to: localePath(locale, '/playground') },
  ];

  const isActive = (target: string) => {
    const cur = location.pathname;
    return cur === target || cur.startsWith(`${target}/`);
  };

  const nextLocale: Locale = locale === 'en' ? 'zh' : 'en';
  const handleSwitchLocale = () => {
    const dest = switchLocalePathname(location.pathname, nextLocale);
    navigate(dest);
  };

  return (
    <header className="sticky top-0 z-40 h-[52px] w-full border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)]">
      <div
        className={`flex h-full items-center justify-between gap-4 px-4 sm:px-6 ${
          fullWidth ? 'w-full' : 'mx-auto max-w-[1360px]'
        }`}
      >
        <div className="flex items-center gap-6">
          <Link
            to={localePath(locale, '/')}
            className="font-display text-[16px] font-bold tracking-tight text-[var(--yurui-text-primary)]"
          >
            Yurui
          </Link>

          <nav className="hidden items-center gap-1 md:flex" aria-label="Main">
            {navItems.map((item) => {
              const active = isActive(item.to);
              return (
                <Link
                  key={item.to}
                  to={item.to}
                  className={`yurui-control px-2.5 py-1.5 text-[13px] font-medium transition-colors ${
                    active
                      ? 'bg-[var(--yurui-bg-muted)] text-[var(--yurui-text-primary)]'
                      : 'text-[var(--yurui-text-secondary)] hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)]'
                  }`}
                >
                  {item.label}
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setOpenSearch(true)}
            className="yurui-control inline-flex h-8 items-center gap-2 border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] px-2.5 text-xs text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
          >
            <Search className="h-3.5 w-3.5" />
            <span className="hidden lg:inline">{t.search}</span>
            <kbd className="hidden rounded border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-1.5 py-0.5 font-mono text-[10px] text-[var(--yurui-text-secondary)] sm:inline">
              Ctrl K
            </kbd>
          </button>

          <ThemeSwitcher locale={locale} />

          <button
            type="button"
            onClick={handleSwitchLocale}
            title={locale === 'en' ? '切换为中文' : 'Switch to English'}
            className="yurui-control inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] px-2.5 text-xs font-medium text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
          >
            <Languages className="h-3.5 w-3.5" />
            <span>{locale === 'en' ? '中文' : 'EN'}</span>
          </button>

          <a
            href="https://github.com/ScaredCube/Yurui"
            target="_blank"
            rel="noreferrer"
            aria-label="Yurui on GitHub"
            className="yurui-control hidden h-8 w-8 items-center justify-center border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] sm:inline-flex"
          >
            <GitHubIcon className="h-4 w-4" />
          </a>

          <button
            type="button"
            onClick={() => setMobileOpen((v) => !v)}
            aria-label="Toggle navigation"
            className="yurui-control inline-flex h-8 w-8 items-center justify-center border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-muted)] text-[var(--yurui-text-primary)] md:hidden cursor-pointer"
          >
            {mobileOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <div className="border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-4 py-3 md:hidden">
          <nav className="flex flex-col gap-1">
            {navItems.map((item) => (
              <Link
                key={item.to}
                to={item.to}
                onClick={() => setMobileOpen(false)}
                className={`yurui-control px-3 py-2 text-sm font-medium ${
                  isActive(item.to)
                    ? 'bg-[var(--yurui-bg-muted)] text-[var(--yurui-text-primary)]'
                    : 'text-[var(--yurui-text-secondary)] hover:bg-[var(--yurui-bg-hover)]'
                }`}
              >
                {item.label}
              </Link>
            ))}
          </nav>
        </div>
      )}
    </header>
  );
}
