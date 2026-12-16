export function getBaseUrl(): string {
  const raw = import.meta.env.BASE_URL || '/';
  return raw.endsWith('/') ? raw : `${raw}/`;
}

export function withBase(path: string): string {
  const base = getBaseUrl();
  const clean = path.startsWith('/') ? path.slice(1) : path;
  return `${base}${clean}`;
}
