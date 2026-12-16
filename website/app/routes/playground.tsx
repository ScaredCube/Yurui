import { useParams } from 'react-router';
import { SiteHeader } from '~/components/site-header';
import { WasmCanvas } from '~/components/wasm-canvas';
import { UI_COPY, resolveLocale } from '~/lib/i18n';

export function meta() {
  return [{ title: 'Live Playground — Yurui' }];
}

export default function PlaygroundPage() {
  const { lang } = useParams();
  const locale = resolveLocale(lang);
  const t = UI_COPY[locale].playgroundPage;

  return (
    <div className="flex h-dvh flex-col overflow-hidden bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} fullWidth />
      <main className="flex-1 p-3 sm:p-4">
        <WasmCanvas
          story="full-lab"
          title={t.title}
          locale={locale}
          height="100%"
          keepAlive
          className="h-full"
        />
      </main>
    </div>
  );
}
