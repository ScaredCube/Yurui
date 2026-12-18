import { use, type ReactNode } from 'react';
import { Link, useParams } from 'react-router';
import { useFumadocsLoader } from 'fumadocs-core/source/client';
import { DocsLayout } from 'fumadocs-ui/layouts/docs';
import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
  MarkdownCopyButton,
  ViewOptionsPopover,
} from 'fumadocs-ui/layouts/docs/page';
import defaultMdxComponents from 'fumadocs-ui/mdx';
import { ExternalLink, FileCode2 } from 'lucide-react';
import { SiteHeader } from '~/components/site-header';
import { WasmCanvas } from '~/components/wasm-canvas';
import { getChapterMeta } from '~/lib/chapters';
import { UI_COPY, localePath, resolveLocale, type Locale } from '~/lib/i18n';
import { componentsDocs, componentsSource } from '~/lib/source';

const clientCollection = componentsDocs.client();

export async function loader({
  params,
}: {
  params: { lang?: string; chapter?: string; story?: string };
}) {
  const locale = resolveLocale(params.lang);
  const slugs = [params.chapter, params.story].filter((s): s is string => Boolean(s));
  const page =
    componentsSource.getPage(slugs, locale) ?? componentsSource.getPage(slugs);
  if (!page) {
    throw new Response('Not Found', { status: 404 });
  }
  return {
    locale,
    path: page.path,
    url: page.url,
    title: page.data.title,
    description: page.data.description ?? '',
    chapter: page.data.chapter,
    story: page.data.story,
    pkg: page.data.pkg,
    sourceFile: page.data.sourceFile,
    pkgSymbol: page.data.pkgSymbol,
    canvasHeight: page.data.canvasHeight,
    tree: await componentsSource.serializePageTree(componentsSource.getPageTree(locale)),
  };
}

export async function clientLoader({
  serverLoader,
}: {
  params: { lang?: string; chapter?: string; story?: string };
  serverLoader: () => Promise<Awaited<ReturnType<typeof loader>>>;
}) {
  const data = await serverLoader();
  const entry = clientCollection.getPage(data.path);
  if (entry) {
    await entry.preload();
  }
  return data;
}
clientLoader.hydrate = true;

export function meta({ data }: { data?: Awaited<ReturnType<typeof loader>> }) {
  return [
    {
      title: data ? `${data.title} — Yurui Components` : 'Components — Yurui',
    },
  ];
}

function ComponentLink({
  href = '',
  children,
  ...props
}: React.AnchorHTMLAttributes<HTMLAnchorElement>) {
  if (href.startsWith('http://') || href.startsWith('https://')) {
    return (
      <a href={href} target="_blank" rel="noreferrer" {...props}>
        {children}
      </a>
    );
  }
  return (
    <Link to={href} {...(props as Record<string, unknown>)}>
      {children}
    </Link>
  );
}

export default function ComponentStoryPage({
  loaderData,
}: {
  loaderData: Awaited<ReturnType<typeof loader>>;
}) {
  const params = useParams();
  const locale: Locale = loaderData?.locale ?? resolveLocale(params.lang);
  const t = UI_COPY[locale].componentsPage;
  const {
    tree,
    path,
    url,
    title,
    description,
    chapter,
    story,
    pkg,
    sourceFile,
    pkgSymbol,
    canvasHeight,
  } = useFumadocsLoader(loaderData);

  const chapterMeta = getChapterMeta(chapter);

  const clientPage = clientCollection.getPage(path);
  let bodyContent: ReactNode = null;
  let tocItems: import('fumadocs-core/toc').TOCItemType[] = [];

  if (clientPage) {
    const loaded = use(clientPage.load());
    const MDX = loaded.body;
    tocItems = loaded.toc;
    bodyContent = (
      <MDX
        components={{
          ...defaultMdxComponents,
          a: ComponentLink,
          WasmCanvas,
        }}
      />
    );
  }

  return (
    <div className="min-h-dvh bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} fullWidth />
      <DocsLayout
        tree={tree}
        i18n={false}
        nav={{ enabled: false }}
        searchToggle={{ enabled: false }}
        themeSwitch={{ enabled: false }}
      >
        <DocsPage toc={tocItems}>
          <div className="mb-2 flex flex-wrap items-center gap-1.5 text-xs text-[var(--yurui-text-secondary)]">
            <Link
              to={localePath(locale, '/components')}
              className="hover:text-[var(--yurui-text-primary)]"
            >
              {t.title}
            </Link>
            <span>/</span>
            <span>
              {chapterMeta ? `${chapterMeta.number} ${chapterMeta.title[locale]}` : chapter}
            </span>
          </div>

          <DocsTitle className="font-display font-bold">{title}</DocsTitle>
          {description && <DocsDescription className="mb-4">{description}</DocsDescription>}

          <div className="mb-6 flex flex-wrap items-center gap-2 border-b border-[var(--yurui-border-subtle)] pb-6">
            <MarkdownCopyButton markdownUrl={`${url}.md`} />
            <ViewOptionsPopover
              markdownUrl={`${url}.md`}
              githubUrl={`https://github.com/ScaredCube/Yurui/blob/main/website/content/components/${path}`}
            />
            <a
              href={`https://github.com/ScaredCube/Yurui/blob/main/${sourceFile}`}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-2.5 py-1.5 font-mono text-xs text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)]"
            >
              <FileCode2 className="h-3.5 w-3.5" />
              <span>{sourceFile}</span>
            </a>
            <a
              href={`https://pkg.go.dev/github.com/ScaredCube/Yurui/${pkg}#${pkgSymbol}`}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-2.5 py-1.5 font-mono text-xs text-[var(--yurui-text-secondary)] transition-colors hover:border-[var(--yurui-border-strong)] hover:text-[var(--yurui-text-primary)]"
            >
              <span>pkg.go.dev</span>
              <ExternalLink className="h-3 w-3" />
            </a>
          </div>

          <div className="mb-8">
            <WasmCanvas
              key={story}
              story={story}
              title={title}
              locale={locale}
              height={canvasHeight}
              keepAlive
            />
          </div>

          <DocsBody>{bodyContent}</DocsBody>
        </DocsPage>
      </DocsLayout>
    </div>
  );
}
