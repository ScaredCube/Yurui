import { Links, Meta, Outlet, Scripts, ScrollRestoration, useLocation } from 'react-router';
import { defineI18nUI } from 'fumadocs-ui/i18n';
import { RootProvider } from 'fumadocs-ui/provider/react-router';
import StaticSearchDialog from '~/components/search-dialog';
import { i18n } from '~/lib/i18n';
import { YuruiThemeProvider } from '~/lib/theme-context';
import './app.css';

const i18nUI = defineI18nUI(i18n, {
  en: {
    displayName: 'English',
  },
  zh: {
    displayName: '中文',
    search: '搜索',
    searchNoResult: '未找到相关内容',
    toc: '本页目录',
    tocNoHeadings: '无目录',
    lastUpdate: '最近更新',
    chooseLanguage: '选择语言',
    nextPage: '下一页',
    previousPage: '上一页',
    chooseTheme: '外观主题',
    editOnGithub: '在 GitHub 上编辑',
  },
});

const THEME_INIT_SCRIPT = `
(function(){
  try {
    var raw = localStorage.getItem('yurui-website-theme');
    var t = raw ? JSON.parse(raw) : {};
    var mode = t.mode === 'light' ? 'light' : 'dark';
    var preset = (t.preset === 'sakura' || t.preset === 'ink' || t.preset === 'lavender') ? t.preset : 'lavender';
    var contrast = (t.contrast === 'medium' || t.contrast === 'high' || t.contrast === 'standard') ? t.contrast : 'standard';
    var r = document.documentElement;
    r.classList.remove('dark', 'light');
    r.classList.add(mode);
    r.setAttribute('data-yurui-preset', preset);
    r.setAttribute('data-yurui-contrast', contrast);
    r.style.colorScheme = mode;
  } catch (e) {
    document.documentElement.classList.add('dark');
    document.documentElement.setAttribute('data-yurui-preset', 'lavender');
    document.documentElement.setAttribute('data-yurui-contrast', 'standard');
  }
})();
`;

export function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      className="dark"
      data-yurui-preset="lavender"
      data-yurui-contrast="standard"
      suppressHydrationWarning
    >
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
        <Meta />
        <Links />
      </head>
      <body className="flex min-h-screen flex-col bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
        {children}
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function App() {
  const location = useLocation();
  const locale = location.pathname === '/zh' || location.pathname.startsWith('/zh/') ? 'zh' : 'en';

  return (
    <YuruiThemeProvider>
      <RootProvider
        theme={{ enabled: false }}
        i18n={i18nUI.provider(locale)}
        search={{ SearchDialog: StaticSearchDialog }}
      >
        <Outlet />
      </RootProvider>
    </YuruiThemeProvider>
  );
}
