interface R2ObjectBody {
  readonly key: string;
  readonly size: number;
  readonly httpEtag: string;
  readonly body: ReadableStream<Uint8Array>;
}

interface R2Bucket {
  get(key: string): Promise<R2ObjectBody | null>;
}

interface Env {
  WASM_BUCKET?: R2Bucket;
  CF_PAGES_BRANCH?: string;
}

interface PagesContext {
  request: Request;
  env: Env;
  params: { path?: string | string[] };
  next: () => Promise<Response>;
  waitUntil: (promise: Promise<unknown>) => void;
}

interface CacheStorageWithDefault {
  default: Cache;
}

type Encoding = 'br' | 'gzip' | null;

interface Candidate {
  filename: string;
  encoding: Encoding;
}

const ALLOWED_FILES = new Set(['yurui-demo.wasm', 'wasm_exec.js']);

export function slugifyBranch(branch: string): string {
  return (
    branch
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9._-]+/g, '-')
      .replace(/^-+|-+$/g, '') || 'default'
  );
}

function getWasmCandidates(acceptEncoding: string): Candidate[] {
  const candidates: Candidate[] = [];
  if (/\bbr\b/i.test(acceptEncoding)) {
    candidates.push({ filename: 'yurui-demo.wasm.br', encoding: 'br' });
  }
  if (/\bgzip\b/i.test(acceptEncoding)) {
    candidates.push({ filename: 'yurui-demo.wasm.gz', encoding: 'gzip' });
  }
  candidates.push({ filename: 'yurui-demo.wasm', encoding: null });
  return candidates;
}

async function getFromPrefix(
  bucket: R2Bucket,
  prefix: string,
  candidates: Candidate[],
): Promise<{ object: R2ObjectBody; candidate: Candidate } | null> {
  for (const candidate of candidates) {
    const object = await bucket.get(`${prefix}${candidate.filename}`);
    if (object) {
      return { object, candidate };
    }
  }
  return null;
}

function getDefaultCache(): Cache | null {
  if (typeof caches !== 'undefined' && 'default' in caches) {
    return (caches as unknown as CacheStorageWithDefault).default;
  }
  return null;
}

export async function onRequest(context: PagesContext): Promise<Response> {
  const { request, env, params } = context;
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    return context.next();
  }

  const segments = Array.isArray(params.path)
    ? params.path
    : params.path
      ? [params.path]
      : [];

  if (segments.length !== 1 || !ALLOWED_FILES.has(segments[0])) {
    return context.next();
  }

  if (!env.WASM_BUCKET) {
    return context.next();
  }

  const target = segments[0];
  const isWasm = target === 'yurui-demo.wasm';
  const branch = (env.CF_PAGES_BRANCH || 'main').trim();
  const isProd = branch === 'main';
  const acceptEncoding = request.headers.get('Accept-Encoding') || '';

  const candidates: Candidate[] = isWasm
    ? getWasmCandidates(acceptEncoding)
    : [{ filename: 'wasm_exec.js', encoding: null }];

  const cache = isProd ? getDefaultCache() : null;
  const preferredEnc = candidates[0]?.encoding ?? 'raw';
  const cacheUrl = new URL(request.url);
  cacheUrl.searchParams.set('__enc', preferredEnc ?? 'raw');
  cacheUrl.searchParams.set('__v', '2');
  const cacheKey = new Request(cacheUrl.toString(), { method: 'GET' });

  if (cache && request.method === 'GET') {
    const cached = await cache.match(cacheKey);
    if (cached) {
      return cached;
    }
  }

  let source = 'main';
  let resolved = isProd
    ? await getFromPrefix(env.WASM_BUCKET, 'main/', candidates)
    : null;

  if (!isProd) {
    const slug = slugifyBranch(branch);
    resolved = await getFromPrefix(env.WASM_BUCKET, `branches/${slug}/`, candidates);
    if (resolved) {
      source = `branch:${slug}`;
    } else {
      resolved = await getFromPrefix(env.WASM_BUCKET, 'main/', candidates);
      source = 'main-fallback';
    }
  }

  if (!resolved) {
    return new Response(`Missing WASM artifact: ${target}`, {
      status: 404,
      headers: {
        'Cache-Control': 'no-store',
        'X-Wasm-Source': source,
      },
    });
  }

  const { object, candidate } = resolved;
  const headers = new Headers();
  headers.set(
    'Content-Type',
    isWasm ? 'application/wasm' : 'application/javascript; charset=utf-8',
  );
  if (candidate.encoding) {
    headers.set('Content-Encoding', candidate.encoding);
  }
  if (isWasm) {
    headers.set('Vary', 'Accept-Encoding');
  }
  if (object.httpEtag) {
    headers.set('ETag', object.httpEtag);
  }
  headers.set('X-Wasm-Source', source);
  headers.set(
    'Cache-Control',
    isProd ? 'public, max-age=300, s-maxage=600' : 'no-store',
  );

  if (request.method === 'HEAD') {
    return new Response(null, { status: 200, headers });
  }

  const responseInit: ResponseInit & { encodeBody?: 'manual' | 'automatic' } = {
    status: 200,
    headers,
    ...(candidate.encoding ? { encodeBody: 'manual' as const } : {}),
  };
  const response = new Response(object.body, responseInit);
  if (cache) {
    context.waitUntil(cache.put(cacheKey, response.clone()));
  }
  return response;
}
