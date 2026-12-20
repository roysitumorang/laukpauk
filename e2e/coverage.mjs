// Coverage of the last E2E run: the backend operations (docs/swagger.json) no step called, and the seller app pages
// (route() in its js/app.js) no step opened. Reads requests.txt and screens.txt written by test.mjs.
//   node coverage.mjs [path/to/laukpauk-seller]
import { readFileSync, existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const here = (f) => fileURLToPath(new URL(f, import.meta.url));
const lines = (f) => (existsSync(f) ? readFileSync(f, 'utf8').split('\n').filter(Boolean) : []);
const requested = lines(here('requests.txt'));
const screens = new Set(lines(here('screens.txt')));

const swagger = JSON.parse(readFileSync(here('../docs/swagger.json'), 'utf8'));
const operations = [];
for (const [path, methods] of Object.entries(swagger.paths)) {
  const regex = new RegExp('^' + path.replace(/\{[^}]+\}/g, '[^/]+') + '$');
  for (const method of Object.keys(methods)) operations.push({ name: `${method.toUpperCase()} ${path}`, method: method.toUpperCase(), regex });
}
const missedOperations = operations.filter((o) => !requested.some((r) => {
  const [method, path] = r.split(' ');
  return method === o.method && o.regex.test(path);
}));

const sellerDir = process.argv[2] ?? process.env.SELLER_APP_DIR;
const pages = sellerDir ? [...readFileSync(`${sellerDir}/js/app.js`, 'utf8').matchAll(/route\('([^']+)'/g)].map((m) => m[1]) : [];
const missedPages = pages.filter((p) => {
  const regex = new RegExp('^#' + p.replace(/:[a-zA-Z_]+/g, '[^/]+') + '$');
  return ![...screens].some((s) => regex.test(s));
});

const out = [
  `## E2E coverage`,
  '',
  `Backend operations: ${operations.length - missedOperations.length} of ${operations.length} called.`,
  ...(missedOperations.length ? ['', 'Not called:', ...missedOperations.map((o) => `- \`${o.name}\``)] : []),
  '',
  sellerDir ? `Seller app pages: ${pages.length - missedPages.length} of ${pages.length} opened.` : 'Seller app pages: not checked (no seller app folder).',
  ...(missedPages.length ? ['', 'Not opened:', ...missedPages.map((p) => `- \`#${p}\``)] : []),
];
console.log(out.join('\n'));
