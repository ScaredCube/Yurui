import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const rootDir = path.resolve(__dirname, '..', 'build', 'client');
const port = Number(process.env.PORT || 4173);

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.mjs': 'application/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.md': 'text/markdown; charset=utf-8',
  '.wasm': 'application/wasm',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
  '.woff': 'font/woff',
  '.txt': 'text/plain; charset=utf-8',
};

function resolveFile(urlPath) {
  const clean = decodeURIComponent(urlPath.split('?')[0]);
  const safePath = path.normalize(clean).replace(/^(\.\.[/\\])+/, '');
  const full = path.join(rootDir, safePath);
  if (fs.existsSync(full) && fs.statSync(full).isFile()) return full;
  if (fs.existsSync(path.join(full, 'index.html'))) return path.join(full, 'index.html');
  if (fs.existsSync(`${full}.html`)) return `${full}.html`;
  if (clean === '/api/search' && fs.existsSync(path.join(rootDir, 'api', 'search'))) {
    return path.join(rootDir, 'api', 'search');
  }
  const fallback = path.join(rootDir, 'index.html');
  return fs.existsSync(fallback) ? fallback : null;
}

const server = http.createServer((req, res) => {
  const file = resolveFile(req.url || '/');
  if (!file) {
    res.writeHead(404);
    res.end('Not Found');
    return;
  }
  const ext = path.extname(file).toLowerCase();
  let contentType = MIME[ext];
  if (!contentType) {
    // Check if JSON (e.g. /api/search)
    const base = path.basename(file);
    contentType = base === 'search' ? 'application/json; charset=utf-8' : 'application/octet-stream';
  }
  res.writeHead(200, { 'Content-Type': contentType, 'Cache-Control': 'no-cache' });
  fs.createReadStream(file).pipe(res);
});

server.listen(port, '127.0.0.1', () => {
  console.log(`Static preview serving ${rootDir} at http://127.0.0.1:${port}/`);
});
