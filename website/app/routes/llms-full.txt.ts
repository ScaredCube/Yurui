import { componentsLlms, docsLlms } from '~/lib/source';

export async function loader() {
  const [docsRes, compRes] = await Promise.all([
    docsLlms.serve('/llms-full.txt', 'en'),
    componentsLlms.serve('/llms-full.txt', 'en'),
  ]);
  const docsPart = docsRes ? await docsRes.text() : '';
  const compPart = compRes ? await compRes.text() : '';
  const body = [docsPart, compPart].filter(Boolean).join('\n\n');
  return new Response(body, {
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
}
