import { useMemo } from 'react';
import { useLocation } from 'react-router';
import DefaultSearchDialog from 'fumadocs-ui/components/dialog/search-default';
import type { SearchLink, SharedProps } from 'fumadocs-ui/contexts/search';
import { withBase } from '~/lib/base-path';
import { UI_COPY, localePath, type Locale } from '~/lib/i18n';

export default function StaticSearchDialog(props: SharedProps) {
  const location = useLocation();
  const locale: Locale =
    location.pathname === '/zh' || location.pathname.startsWith('/zh/') ? 'zh' : 'en';

  const links = useMemo<SearchLink[]>(() => {
    const t = UI_COPY[locale].nav;
    return [
      [t.components, localePath(locale, '/components')],
      [t.docs, localePath(locale, '/docs')],
      [t.playground, localePath(locale, '/playground')],
    ];
  }, [locale]);

  return (
    <DefaultSearchDialog
      {...props}
      type="static"
      api={withBase('/api/search')}
      links={links}
    />
  );
}
