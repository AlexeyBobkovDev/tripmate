import { createHash } from 'node:crypto';
import { readFileSync, statSync } from 'node:fs';
import { extname, join, normalize } from 'node:path';
import {
  brotliCompressSync,
  constants as zlibConstants,
  gzipSync,
} from 'node:zlib';

const WEB_DIR = 'apps/mobile/build/web';

const TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.wasm': 'application/wasm',
  '.css': 'text/css; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.ttf': 'font/ttf',
  '.otf': 'font/otf',
  '.ico': 'image/x-icon',
};

// Text and wasm compress by 3-5x, which is the whole cold-start budget here:
// main.dart.js and canvaskit.wasm are 11 MB raw and ~3 MB over the wire.
const COMPRESSIBLE = new Set([
  '.html',
  '.js',
  '.json',
  '.wasm',
  '.css',
  '.svg',
  '.ttf',
  '.otf',
]);

// Never keep a cached boot script: a deploy must reach the phone on the next
// visit. Everything else is revalidated with an ETag instead of `no-store`, so
// a repeat visit costs one conditional request and no body.
const NO_STORE = new Set(['index.html', 'flutter_bootstrap.js']);

const cache = new Map();

function resolveFile(urlPath) {
  const clean = normalize(decodeURIComponent(urlPath.split('?')[0])).replace(
    /^(\.\.[/\\])+/,
    '',
  );
  const candidate = join(WEB_DIR, clean === '/' ? 'index.html' : clean);
  try {
    if (statSync(candidate).isFile()) return candidate;
  } catch {
    // a client route: hand back the app entry point
  }
  return join(WEB_DIR, 'index.html');
}

function encode(body, enc, quality = 5) {
  if (enc === 'br') {
    return brotliCompressSync(body, {
      params: {
        [zlibConstants.BROTLI_PARAM_QUALITY]: quality,
        [zlibConstants.BROTLI_PARAM_SIZE_HINT]: body.length,
      },
    });
  }
  return gzipSync(body, { level: 9 });
}

// The files a cold visit needs before anything is visible. They are worth a
// slow, high-quality pass: quality 11 shaves ~580 KB (15 %) off the boot
// payload, so the pass runs once in the background while the server is idle
// and every later visitor gets the smaller bytes.
const BOOT_FILES = [
  'index.html',
  'flutter_bootstrap.js',
  'main.dart.js',
  'canvaskit/canvaskit.js',
  'canvaskit/canvaskit.wasm',
  'assets/assets/fonts/Inter.ttf',
];

function warmBootFiles() {
  const pending = [...BOOT_FILES];
  const next = () => {
    const name = pending.shift();
    if (!name) return;
    try {
      const file = resolveFile(`/${name}`);
      const entry = load(file);
      if (entry.encoded) {
        entry.encodedHigh = { br: encode(entry.body, 'br', 11) };
      }
    } catch {
      // a missing optional file is not a problem
    }
    setImmediate(next);
  };
  setImmediate(next);
}

function load(file) {
  const { mtimeMs, size } = statSync(file);
  const hit = cache.get(file);
  if (hit && hit.mtimeMs === mtimeMs && hit.size === size) return hit;

  const raw = readFileSync(file);
  const ext = extname(file);
  const entry = {
    mtimeMs,
    size,
    etag: `"${createHash('sha1').update(raw).digest('base64url')}"`,
    type: TYPES[ext] ?? 'application/octet-stream',
    body: raw,
    encoded: null,
    encodedHigh: null,
  };
  if (COMPRESSIBLE.has(ext)) {
    entry.encoded = { br: encode(raw, 'br'), gzip: encode(raw, 'gzip') };
  }
  cache.set(file, entry);
  return entry;
}

// Vite's dev server rewrites every script it serves into an ES module, which
// breaks Flutter's classic bootstrap scripts. This middleware answers first and
// returns the build's files byte for byte, compressed; Vite is left with the
// API proxy.
function serveFlutterBuild() {
  return {
    name: 'serve-flutter-build',
    configureServer(server) {
      server.httpServer?.once('listening', () => {
        setTimeout(warmBootFiles, 1000);
      });
      server.middlewares.use((req, res, next) => {
        if (req.url?.startsWith('/api/')) return next();
        let file;
        let entry;
        try {
          file = resolveFile(req.url ?? '/');
          entry = load(file);
        } catch {
          res.writeHead(503, { 'content-type': 'text/plain; charset=utf-8' });
          res.end(
            `Not built yet (${WEB_DIR}/index.html): run \`npm run web\` first.`,
          );
          return;
        }

        const headers = {
          'content-type': entry.type,
          'cache-control': NO_STORE.has(file.split('/').pop())
            ? 'no-store'
            : 'public, max-age=0, must-revalidate',
          vary: 'accept-encoding',
          etag: entry.etag,
        };

        if (req.headers['if-none-match'] === entry.etag) {
          res.writeHead(304, headers);
          res.end();
          return;
        }

        let body = entry.body;
        const accepts = String(req.headers['accept-encoding'] ?? '');
        const enc = accepts.includes('br')
          ? 'br'
          : accepts.includes('gzip')
            ? 'gzip'
            : null;
        if (enc && entry.encoded) {
          body =
            enc === 'br'
              ? (entry.encodedHigh?.br ?? entry.encoded.br)
              : entry.encoded.gzip;
          headers['content-encoding'] = enc;
        }
        headers['content-length'] = body.length;

        res.writeHead(200, headers);
        res.end(req.method === 'HEAD' ? undefined : body);
      });
    },
  };
}

export default {
  root: WEB_DIR,
  publicDir: false,
  plugins: [serveFlutterBuild()],
  server: {
    host: true,
    port: 3000,
    strictPort: true,
    allowedHosts: true,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false },
    },
  },
};
