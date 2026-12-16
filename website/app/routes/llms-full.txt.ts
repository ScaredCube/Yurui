import { renderComponentsLlmsFull } from '~/lib/llms-components';
import { docsLlms } from '~/lib/source';

export async function loader() {
  const res = await docsLlms.serve('/llms-full.txt');
  const docsPart = res ? await res.text() : '';
  const body = [docsPart, renderComponentsLlmsFull()].filter(Boolean).join('\n\n');
  return new Response(body, {
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
}
