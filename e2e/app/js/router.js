// Hash router: routes like "#/products/:id" map to async render(params, query) functions.
const routes = [];
let notFound = null;
let beforeEach = () => true;
let current = 0;

export function route(pattern, render) {
  const keys = [];
  const regex = new RegExp(
    '^' + pattern.replace(/\/:([a-zA-Z_]+)/g, (_, key) => {
      keys.push(key);
      return '/([^/]+)';
    }) + '/?$',
  );
  routes.push({ pattern, regex, keys, render });
}

export function fallback(render) {
  notFound = render;
}

export function guard(fn) {
  beforeEach = fn;
}

export function navigate(path, { replace = false } = {}) {
  const hash = '#' + path;
  if (replace) {
    history.replaceState(null, '', hash);
    resolve();
  } else if (location.hash === hash) {
    resolve();
  } else {
    location.hash = hash;
  }
}

export function currentPath() {
  return (location.hash.slice(1) || '/').split('?')[0];
}

export function currentQuery() {
  const raw = location.hash.slice(1);
  const i = raw.indexOf('?');
  return new URLSearchParams(i >= 0 ? raw.slice(i + 1) : '');
}

// Replace the query part of the current route without adding a history entry for every keystroke.
export function setQuery(values) {
  const params = currentQuery();
  for (const [key, value] of Object.entries(values)) {
    if (value === undefined || value === null || value === '') params.delete(key);
    else params.set(key, String(value));
  }
  const qs = params.toString();
  navigate(currentPath() + (qs ? '?' + qs : ''));
}

export async function resolve() {
  const path = currentPath();
  const run = ++current;
  if (!beforeEach(path)) return;
  for (const r of routes) {
    const match = r.regex.exec(path);
    if (!match) continue;
    const params = Object.fromEntries(r.keys.map((key, i) => [key, decodeURIComponent(match[i + 1])]));
    await r.render(params, currentQuery(), () => run === current);
    return;
  }
  if (notFound) await notFound();
}

export function start() {
  window.addEventListener('hashchange', resolve);
  resolve();
}
