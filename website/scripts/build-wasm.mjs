import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import zlib from 'node:zlib';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const websiteDir = path.resolve(__dirname, '..');
const repoRoot = path.resolve(websiteDir, '..');
const outDir = path.join(websiteDir, 'public', 'wasm');
const outWasm = path.join(outDir, 'yurui-demo.wasm');
const outLoader = path.join(outDir, 'wasm_exec.js');

fs.mkdirSync(outDir, { recursive: true });

console.log('[build:wasm] Compiling ./cmd/webdemo -> public/wasm/yurui-demo.wasm ...');
execFileSync(
  'go',
  [
    'build',
    '-trimpath',
    '-tags',
    'mygo_noinspector',
    '-ldflags',
    '-s -w -X github.com/egoist/mygo.production=1',
    '-o',
    outWasm,
    './cmd/webdemo',
  ],
  {
    cwd: repoRoot,
    env: {
      ...process.env,
      GOOS: 'js',
      GOARCH: 'wasm',
      CGO_ENABLED: '0',
    },
    stdio: 'inherit',
  },
);

const goroot = execFileSync('go', ['env', 'GOROOT'], { cwd: repoRoot, encoding: 'utf8' }).trim();
const candidateLoaders = [
  path.join(goroot, 'lib', 'wasm', 'wasm_exec.js'),
  path.join(goroot, 'misc', 'wasm', 'wasm_exec.js'),
];
const loaderSrc = candidateLoaders.find((p) => fs.existsSync(p));
if (!loaderSrc) {
  throw new Error(`Could not locate wasm_exec.js under GOROOT (${goroot})`);
}
fs.copyFileSync(loaderSrc, outLoader);

const outfitPkgDir = path.join(websiteDir, 'node_modules', '@fontsource-variable', 'outfit');
const outfitDestDir = path.join(outDir, 'fonts', 'outfit');
const outfitFilesDest = path.join(outfitDestDir, 'files');
if (fs.existsSync(path.join(outfitPkgDir, 'index.css'))) {
  fs.mkdirSync(outfitFilesDest, { recursive: true });
  fs.copyFileSync(path.join(outfitPkgDir, 'index.css'), path.join(outfitDestDir, 'index.css'));
  const filesSrc = path.join(outfitPkgDir, 'files');
  if (fs.existsSync(filesSrc)) {
    for (const entry of fs.readdirSync(filesSrc)) {
      if (entry.endsWith('.woff2')) {
        fs.copyFileSync(path.join(filesSrc, entry), path.join(outfitFilesDest, entry));
      }
    }
  }
}

const rawBytes = fs.readFileSync(outWasm);
const gzBytes = zlib.gzipSync(rawBytes, { level: 9 });
const toMB = (n) => (n / (1024 * 1024)).toFixed(2);

if (process.argv.includes('--compress')) {
  const brBytes = zlib.brotliCompressSync(rawBytes, {
    params: {
      [zlib.constants.BROTLI_PARAM_QUALITY]: 9,
      [zlib.constants.BROTLI_PARAM_SIZE_HINT]: rawBytes.length,
    },
  });
  fs.writeFileSync(`${outWasm}.br`, brBytes);
  fs.writeFileSync(`${outWasm}.gz`, gzBytes);
  console.log(
    `[build:wasm] Done: yurui-demo.wasm (${toMB(rawBytes.length)} MB raw, ${toMB(brBytes.length)} MB br, ${toMB(gzBytes.length)} MB gz) + wasm_exec.js`,
  );
} else {
  console.log(
    `[build:wasm] Done: yurui-demo.wasm (${toMB(rawBytes.length)} MB raw, ${toMB(gzBytes.length)} MB gzipped) + wasm_exec.js`,
  );
}
