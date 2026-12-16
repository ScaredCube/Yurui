import { UI_COPY, type Locale } from '~/lib/i18n';

export function SiteFooter({ locale }: { locale: Locale }) {
  const f = UI_COPY[locale].footer;
  return (
    <footer className="border-t border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)]">
      <div className="mx-auto flex max-w-[1360px] flex-wrap items-center justify-between gap-4 px-4 py-5 text-xs text-[var(--yurui-text-secondary)] sm:px-6">
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
          <span className="font-mono text-[var(--yurui-text-primary)]">Yurui {f.version}</span>
          <span>·</span>
          <a
            href="https://github.com/ScaredCube/Yurui/blob/main/LICENSE"
            target="_blank"
            rel="noreferrer"
            className="hover:text-[var(--yurui-text-primary)]"
          >
            {f.license}
          </a>
          <span>·</span>
          <a
            href="https://github.com/ScaredCube/Yurui"
            target="_blank"
            rel="noreferrer"
            className="hover:text-[var(--yurui-text-primary)]"
          >
            {f.source}
          </a>
          <span>·</span>
          <a
            href="https://github.com/egoist/mygo"
            target="_blank"
            rel="noreferrer"
            className="hover:text-[var(--yurui-text-primary)]"
          >
            {f.builtOn}
          </a>
        </div>
        <div>{f.icons}</div>
      </div>
    </footer>
  );
}
