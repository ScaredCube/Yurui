import { serveComponentMarkdown } from '~/lib/llms-components';
import { docsLlms } from '~/lib/source';

export async function loader({ request }: { request: Request }) {
  const url = new URL(request.url);
  const base = (import.meta.env.BASE_URL ?? '/').replace(/\/$/, '');
  const pathname =
    base && url.pathname.startsWith(base)
      ? url.pathname.slice(base.length) || '/'
      : url.pathname;
  const compRes = serveComponentMarkdown(pathname);
  if (compRes) return compRes;

  const docRes = await docsLlms.serve(pathname);
  return docRes ?? new Response('Not Found', { status: 404 });
}
