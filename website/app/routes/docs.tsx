import { use, type ReactNode } from 'react';
import { Link, useParams } from 'react-router';
import { useFumadocsLoader } from 'fumadocs-core/source/client';
import { DocsLayout } from 'fumadocs-ui/layouts/docs';
import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
} from 'fumadocs-ui/layouts/docs/page';
import defaultMdxComponents from 'fumadocs-ui/mdx';
import { SiteHeader } from '~/components/site-header';
import { resolveLocale, type Locale } from '~/lib/i18n';
import { docs, source } from '~/lib/source';

const clientCollection = docs.client();

export async function loader({
  params,
}: {
  params: { lang?: string; '*': string };
}) {
  const locale = resolveLocale(params.lang);
  const slugs = (params['*'] ?? '').split('/').filter(Boolean);
  const page = source.getPage(slugs, locale) ?? source.getPage(slugs);
  if (!page) {
    throw new Response('Not Found', { status: 404 });
  }
  return {
    locale,
    path: page.path,
    title: page.data.title,
    description: page.data.description ?? '',
    tree: await source.serializePageTree(source.getPageTree(locale)),
  };
}

export async function clientLoader({
  params,
  serverLoader,
}: {
  params: { lang?: string; '*': string };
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
  return [{ title: data ? `${data.title} — Yurui Docs` : 'Docs — Yurui' }];
}

function DocsLink({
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

export default function DocsRoute({
  loaderData,
}: {
  loaderData: Awaited<ReturnType<typeof loader>>;
}) {
  const params = useParams();
  const locale: Locale = loaderData?.locale ?? resolveLocale(params.lang);
  const { tree, path, title, description } = useFumadocsLoader(loaderData);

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
          a: DocsLink,
        }}
      />
    );
  }

  return (
    <div className="flex min-h-screen flex-col bg-[var(--yurui-bg-canvas)] text-[var(--yurui-text-primary)]">
      <SiteHeader locale={locale} />
      <div className="flex-1">
        <DocsLayout
          tree={tree}
          nav={{
            enabled: false,
          }}
          searchToggle={{
            enabled: false,
          }}
          themeSwitch={{
            enabled: false,
          }}
        >
          <DocsPage toc={tocItems}>
            <DocsTitle>{title}</DocsTitle>
            {description && <DocsDescription>{description}</DocsDescription>}
            <DocsBody>{bodyContent}</DocsBody>
          </DocsPage>
        </DocsLayout>
      </div>
    </div>
  );
}
