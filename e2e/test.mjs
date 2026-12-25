// End-to-end test of the backend and the seller app: drives every seller page in headless Chromium and calls the
// buyer API. See README.md in this folder.
import { readFileSync as readPhoto } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import { execFileSync } from 'node:child_process';

// an event stream (server-sent events): next() answers its next event ({event, data}), null once it ended
async function openEventStream(path) {
  const controller = new AbortController();
  let r;
  try {
    r = await fetch('http://localhost:19000' + path, { headers: { Accept: 'text/event-stream' }, signal: controller.signal });
  } catch (e) {
    throw new Error(`event stream ${path.slice(0, 30)}: ${e.message} ${e.cause?.code ?? ''} ${e.cause?.message ?? ''}`);
  }
  const reader = r.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  const next = async () => {
    const deadline = setTimeout(() => controller.abort(), 10000);
    try {
      for (;;) {
        const at = buffer.indexOf('\n\n');
        if (at >= 0) {
          const block = buffer.slice(0, at);
          buffer = buffer.slice(at + 2);
          const lines = block.split('\n');
          const event = lines.find((l) => l.startsWith('event:'))?.slice(6).trim();
          const data = lines.filter((l) => l.startsWith('data:')).map((l) => l.slice(5).trim()).join('\n');
          if (event) return { event, data };
          continue; // a comment (heartbeat) or retry
        }
        let chunk;
        try {
          chunk = await reader.read();
        } catch (e) {
          if (e.name === 'AbortError') throw e;
          throw new Error(`event stream read: ${e.message} ${e.cause?.code ?? ''} ${e.cause?.message ?? ''} after ${JSON.stringify(buffer)}`);
        }
        const { value, done } = chunk;
        if (done) return null;
        buffer += decoder.decode(value, { stream: true });
      }
    } catch (e) {
      if (e.name === 'AbortError') throw new Error('event stream: nothing in 10s');
      throw e;
    } finally {
      clearTimeout(deadline);
    }
  };
  return { status: r.status, type: r.headers.get('content-type'), next, close: () => controller.abort() };
}
import { writeFileSync, mkdirSync } from 'node:fs';

// the backend checkout (built as ./laukpauk, run with its .env): this folder's parent unless BACKEND_DIR says otherwise
const BACKEND_DIR = process.env.BACKEND_DIR ?? fileURLToPath(new URL('..', import.meta.url));

const APP = 'http://localhost:8080/';

// a fake self-hosted embedding model (OpenAI-compatible /v1/embeddings): a text's words hashed into 768 dimensions,
// so texts sharing words are near
const { createServer: createEmbeddingServer } = await import('node:http');
const embeddingCalls = [];
const fakeEmbedding = (text) => {
  const v = new Array(768).fill(0);
  for (const word of text.toLowerCase().match(/[a-z]+/g) ?? []) {
    let h = 0;
    for (const ch of word) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
    v[h % 768] += 1;
  }
  return v;
};
const embeddingServer = createEmbeddingServer((req, res) => {
  let body = '';
  req.on('data', (chunk) => { body += chunk; });
  req.on('end', () => {
    const { model, input } = JSON.parse(body || '{}');
    embeddingCalls.push({ model, input });
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ object: 'list', model, data: input.map((text, index) => ({ object: 'embedding', index, embedding: fakeEmbedding(text) })) }));
  });
});
await new Promise((resolve) => embeddingServer.listen(18995, resolve));

// message codes are stored as helper.Encrypt(code): base64 of nonce | AES-GCM ciphertext | tag, keyed by ENCRYPTION_SECRET_KEY
const { createDecipheriv } = await import('node:crypto');
const decryptCode = (b64) => {
  if (!b64) return '';
  const raw = Buffer.from(b64, 'base64');
  const d = createDecipheriv('aes-256-gcm', Buffer.from('0123456789abcdef0123456789abcdef'), raw.subarray(0, 12));
  d.setAuthTag(raw.subarray(raw.length - 16));
  return Buffer.concat([d.update(raw.subarray(12, raw.length - 16)), d.final()]).toString();
};

// what the backend sees when a phone sends a WhatsApp text to the business number: a webhook signed with the app
// secret (x here), from the number without +
const whatsappSays = async (mobilePhone, text, secret = 'x') => {
  const { createHmac } = await import('node:crypto');
  const body = JSON.stringify({ object: 'whatsapp_business_account', entry: [{ id: '1', changes: [{ field: 'messages', value: { messaging_product: 'whatsapp', messages: [{ from: mobilePhone.replace(/^\+/, ''), id: 'wamid.IN' + Date.now() + Math.random(), timestamp: '1', type: 'text', text: { body: text } }] } }] }] });
  const r = await fetch('http://localhost:19000/whatsapp/v1/webhook', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Hub-Signature-256': 'sha256=' + createHmac('sha256', secret).update(body).digest('hex') }, body });
  return r.status;
};
// the prefilled message of a wa.me link
const whatsappText = (link) => new URL(link).searchParams.get('text');

const LOGIN = 'bigben';
const PASSWORD = 'secret-password';
const PHOTO = process.env.PHOTO_FILE;
mkdirSync('shots', { recursive: true });

const problems = [];
let failures = 0;
const pushLogs = [];
// coverage: every backend request (from the browser or from here) and every seller app page shown, written to
// requests.txt and screens.txt for coverage.mjs
const requested = new Set();
const screens = new Set();
const record = (method, url) => {
  if (url.startsWith('http://localhost:19000/')) requested.add(`${method} ${new URL(url).pathname}`);
};
const nodeFetch = globalThis.fetch;
globalThis.fetch = (input, init) => {
  record((init?.method ?? 'GET').toUpperCase(), String(input?.url ?? input));
  return nodeFetch(input, init);
};
const watch = (ctx) => {
  ctx.on('request', (r) => record(r.method(), r.url()));
  ctx.on('page', (p) => p.on('framenavigated', (f) => {
    if (f === p.mainFrame() && f.url().startsWith(APP)) screens.add(new URL(f.url()).hash.replace(/\?.*$/, ''));
  }));
};
const browser = await chromium.launch({ channel: 'chromium' });
const newContext = browser.newContext.bind(browser);
browser.newContext = async (...args) => {
  const ctx = await newContext(...args);
  watch(ctx);
  return ctx;
};
const context = await browser.newContext({ viewport: { width: 1280, height: 900 }, timezoneId: 'Asia/Jakarta', locale: 'id-ID', permissions: ['notifications'] });
const page = await context.newPage();
page.setDefaultTimeout(10000);
page.on('console', (m) => { if (m.type() === 'error' || m.type() === 'warning') problems.push(`console.${m.type()}: ${m.text()}`); if (/push|firebase|messaging/i.test(m.text())) pushLogs.push(m.text()); });
page.on('pageerror', (e) => problems.push(`pageerror: ${e.message}`));
page.on('requestfailed', (r) => problems.push(`requestfailed: ${r.method()} ${r.url()} ${r.failure()?.errorText}`));
page.on('response', async (r) => {
  if (r.url().startsWith('http://localhost:19000') && r.status() >= 400) {
    let body = '';
    try { body = (await r.text()).slice(0, 300); } catch {}
    problems.push(`api ${r.status()}: ${r.request().method()} ${r.url()} ${body}`);
  }
});

// steps are registered in order, then run. E2E_ONLY (a regular expression on step names) runs only the matching steps,
// with the setup steps and the steps they name in needs; without it every step runs.
const steps = [];
function step(name, fn, { setup = false, needs = [] } = {}) {
  steps.push({ name, fn, setup, needs });
}

// polls check() until it answers truthy or the deadline passes (background jobs, webhooks); throws message then, or
// just returns when message is null
async function until(check, message, { deadline = 15000, every = 250 } = {}) {
  const end = Date.now() + deadline;
  for (;;) {
    if (await check()) return true;
    if (Date.now() > end) {
      if (message) throw new Error(`${message} within ${deadline / 1000}s`);
      return false;
    }
    await new Promise((r) => setTimeout(r, every));
  }
}

async function runStep({ name, fn }) {
  const before = problems.length;
  try {
    await fn();
    console.log(`PASS ${name}`);
  } catch (error) {
    failures++;
    console.log(`FAIL ${name}: ${error.message.split('\n')[0]}`);
    console.log(`   url: ${page.url()}`);
    for (const text of await page.locator('.alert:visible, .toast:visible, .modal.show .invalid-feedback:visible').allInnerTexts().catch(() => [])) {
      console.log(`   on screen: ${text.replace(/\s+/g, ' ').slice(0, 300)}`);
    }
    await page.screenshot({ path: `shots/FAIL-${name.replace(/\W+/g, '_')}.png`, fullPage: true }).catch(() => {});
    // don't let a modal left open by this step break the next ones
    for (let i = 0; i < 2 && await page.locator('.modal.show').count(); i++) await page.keyboard.press('Escape').then(() => page.waitForTimeout(400));
  }
  for (const p of problems.slice(before)) console.log(`   ${p}`);
}

const shot = (name) => page.screenshot({ path: `shots/${name}.png`, fullPage: true, type: "png", scale: "css" });
const toast = (text) => page.locator('.toast', { hasText: text }).first().waitFor();
const modal = () => page.locator('.modal.show');
const closeToasts = () => page.evaluate(() => document.querySelectorAll('.toast').forEach((t) => t.remove()));
const catalog = async (item) => {
  await page.locator('#topbar').getByRole('button', { name: 'Katalog' }).click();
  await page.locator('#topbar .dropdown-menu.show').getByRole('link', { name: item, exact: true }).click();
};

step('redirects to login when signed out', async () => {
  await page.goto(APP + '#/products');
  await page.waitForURL(/#\/login\?next=%2Fproducts/);
  await page.getByRole('heading', { name: 'Laukpauk Seller' }).waitFor();
  await shot('01-login');
}, { setup: true });

step('rejects a wrong password', async () => {
  await page.getByLabel('Username atau nomor HP').fill(LOGIN);
  await page.getByLabel('Password', { exact: true }).fill('wrong');
  await page.getByRole('button', { name: 'Masuk' }).click();
  await page.locator('#loginError .alert').waitFor();
}, { setup: true });

step('signs in and returns to the page asked for', async () => {
  await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
  await page.getByRole('button', { name: 'Masuk' }).click();
  await page.waitForURL(/#\/products$/);
  await page.getByRole('heading', { name: 'Produk' }).waitFor();
  await page.locator('#currentUser', { hasText: 'Ben' }).waitFor();
}, { setup: true });

const apiAs = (token, method, path, body) => page.evaluate(async ({ token, method, path, body }) => {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  const r = await fetch(`http://localhost:19000${path}`, { method, headers, body: body ? JSON.stringify(body) : undefined });
  return { status: r.status, json: await r.json().catch(() => null) };
}, { token, method, path, body });

step('sign-up refuses an invalid mobile phone (API)', async () => {
  const r = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Budi', username: 'budi12', mobile_phone: '12', password: Buffer.from('rahasia123').toString('base64') });
  console.log(`   sign-up with "12": ${r.status} ${r.json?.message}`);
  if (r.status !== 400 || r.json?.message !== 'mobile_phone: is invalid') throw new Error(`invalid number accepted: ${r.status} ${r.json?.message}`);
});

step('photo entity: remaining checks (API)', async () => {
  const r = await page.evaluate(async (photoB64) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body, type = 'application/json') => {
      const res = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': type }, body });
      return { status: res.status, json: await res.json().catch(() => null) };
    };
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const upload = async () => (await call('POST', '/v1/seller/photos/product_categories', png, 'image/png')).json?.data?.filename;
    const def = (await call('GET', '/v1/seller/setting')).json?.data?.product_category_default_photo;
    const out = { defaultPhoto: def };
    const f1 = await upload();
    const a = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe A', photo: f1 }));
    out.createA = a.status;
    const b = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe B', photo: f1 }));
    out.reuseOthersPhoto = [b.status, b.json?.message];
    const f2 = await upload();
    const e = await call('PUT', `/v1/seller/product_categories/${a.json?.data?.id}`, JSON.stringify({ name: 'Probe A', photo: f2 }));
    out.replacePhoto = [e.status, e.json?.message];
    const c = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe C', photo: f1 }));
    out.reuseDeletedPhoto = [c.status, c.json?.message];
    const d = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe D', photo: def }));
    out.createDefault = d.status;
    const g = await call('PUT', `/v1/seller/product_categories/${d.json?.data?.id}`, JSON.stringify({ name: 'Probe D', photo: 'never-uploaded.webp' }));
    out.defaultToUnknownFilename = [g.status, g.json?.message, g.json?.data?.photo];
    // 7: the same category switching back to its own replaced (deleted) photo
    const back = await call('PUT', `/v1/seller/product_categories/${a.json?.data?.id}`, JSON.stringify({ name: 'Probe A', photo: f1 }));
    out.backToOwnDeletedPhoto = [back.status, back.json?.message];
    // 6, with a real upload: the category on the default photo gets it, and it is linked (no one else can take it)
    const f3 = await upload();
    const h = await call('PUT', `/v1/seller/product_categories/${d.json?.data?.id}`, JSON.stringify({ name: 'Probe D', photo: f3 }));
    out.defaultToUpload = [h.status, h.json?.data?.photo === f3];
    const steal = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe E', photo: f3 }));
    out.takeLinkedUpload = [steal.status, steal.json?.message];
    // 8: back to the default photo; f2 (A's current photo) should be marked deleted
    const toDefault = await call('PUT', `/v1/seller/product_categories/${a.json?.data?.id}`, JSON.stringify({ name: 'Probe A', photo: def }));
    out.toDefault = toDefault.status;
    out.f2 = f2;
    for (const n of ['Probe A', 'Probe B', 'Probe C', 'Probe D', 'Probe E']) {
      const list = await call('GET', `/v1/seller/product_categories?q=${encodeURIComponent(n)}`);
      for (const row of list.json?.data?.rows ?? []) await call('DELETE', `/v1/seller/product_categories/${row.id}`);
    }
    return out;
  }, readPhoto(PHOTO).toString('base64'));
  console.log(`   photo checks: ${JSON.stringify(r)}`);
  const want = { reuseOthersPhoto: 422, reuseDeletedPhoto: 422, defaultToUnknownFilename: 422, backToOwnDeletedPhoto: 422, takeLinkedUpload: 422 };
  for (const [k, v] of Object.entries(want)) if (r[k]?.[0] !== v) throw new Error(`${k}: ${JSON.stringify(r[k])}`);
  const { execFileSync: run } = await import('node:child_process');
  const row = run('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT record_status, deleted_by IS NOT NULL, deleted_at IS NOT NULL FROM photos WHERE filename = '${r.f2}'`]).toString().trim();
  console.log(`   after switching to the default, the old photo is: ${row}`);
  if (r.toDefault !== 200 || row !== '1|t|t') throw new Error(`old photo not marked deleted: ${r.toDefault} ${row}`);
  if (JSON.stringify(r.defaultToUpload) !== '[200,true]') throw new Error(`defaultToUpload: ${JSON.stringify(r.defaultToUpload)}`);
  const { readFileSync: rf, existsSync } = await import('node:fs');
  const file = `${BACKEND_DIR}/images/${r.f2}`;
  if (existsSync(file)) console.log(`   stored upload is ${rf(file).subarray(8, 12).toString('latin1') === 'WEBP' ? 'webp' : 'NOT webp'}`);
});

step('creates a category with a photo', async () => {
  await catalog('Kategori');
  await page.getByRole('heading', { name: 'Kategori Produk' }).waitFor();
  await page.getByRole('button', { name: 'Tambah kategori' }).click();
  await modal().getByLabel('Nama').fill('Sayur');
  await modal().getByLabel('Deskripsi').fill('Sayuran segar');
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori ditambahkan.');
  await page.locator('td', { hasText: 'Sayur' }).first().waitFor();
  const src = await page.locator('tr', { hasText: 'Sayur' }).locator('img').getAttribute('src');
  console.log(`   category photo: ${src}`);
  const img = page.locator('tr', { hasText: 'Sayur' }).locator('img');
  await page.waitForFunction((el) => el.complete && el.naturalWidth > 0, await img.elementHandle(), { timeout: 5000 });
}, { setup: true });

step('creates a category without a photo', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah kategori' }).click();
  await modal().getByLabel('Nama').fill('Buah');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori ditambahkan.');
  await page.locator('td', { hasText: 'Buah' }).waitFor();
}, { setup: true });

step('validates a category name', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah kategori' }).click();
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Nama wajib diisi.' }).waitFor({ state: 'visible' });
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
});

step('edits a category', async () => {
  await page.getByRole('button', { name: 'Ubah Buah' }).click();
  await modal().getByLabel('Deskripsi').fill('Buah lokal');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori diperbarui.');
  await page.locator('td', { hasText: 'Buah lokal' }).waitFor();
});

step('rejects a category photo that is not an image', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Buah' }).click();
  await modal().locator('input[type=file]').setInputFiles({ name: 'notes.png', mimeType: 'image/png', buffer: Buffer.from('not an image') });
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'photo: invalid JPG/PNG/WEBP file' }).waitFor();
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
});

step('replaces a category photo', async () => {
  await closeToasts();
  const img = page.locator('tr', { hasText: 'Sayur' }).locator('img');
  const before = await img.getAttribute('src');
  await page.getByRole('button', { name: 'Ubah Sayur' }).click();
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori diperbarui.');
  await page.waitForFunction((old) => {
    const el = [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Sayur'))?.querySelector('img');
    return el && el.getAttribute('src') !== old && el.complete && el.naturalWidth > 0;
  }, before, { timeout: 5000 });
  // photos are soft-deleted: the old file stays on disk
});

step('searches categories', async () => {
  await page.getByLabel('Cari kategori').fill('Say');
  await page.waitForURL(/q=Say/);
  await page.locator('tbody tr').first().waitFor();
  const rows = await page.locator('tbody tr').count();
  if (rows !== 1) throw new Error(`expected 1 row, got ${rows}`);
  await shot('02-categories');
});

let productUrl;
step('creates a product with a photo and opens it', async () => {
  await catalog('Produk');
  await page.getByRole('button', { name: 'Tambah produk' }).click();
  await modal().getByLabel('Kategori').selectOption({ label: 'Sayur' });
  await modal().getByLabel('Nama').fill('Bayam');
  await modal().getByLabel('Deskripsi').fill('Bayam hijau segar');
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await page.waitForURL(/#\/products\/[0-9a-f-]+$/);
  productUrl = page.url();
  await page.getByRole('heading', { name: 'Bayam' }).waitFor();
}, { setup: true });

step('adds variants', async () => {
  await page.getByRole('button', { name: 'Tambah varian' }).click();
  await modal().getByLabel('Satuan').fill('ikat');
  await modal().getByLabel('Berat (gram)').fill('250');
  await modal().getByLabel('Harga modal (Rp)').fill('3000');
  await modal().getByLabel('Harga jual (Rp)').fill('5000');
  await modal().getByLabel('Besar diskon').fill('500');
  await modal().getByLabel('Min. jumlah beli').fill('2');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Varian ditambahkan.');
  await page.locator('td', { hasText: 'ikat' }).waitFor();
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah varian' }).click();
  await modal().getByLabel('Satuan').fill('kg');
  await modal().getByLabel('Berat (gram)').fill('1000');
  await modal().getByLabel('Harga modal (Rp)').fill('12000');
  await modal().getByLabel('Harga jual (Rp)').fill('15000');
  await modal().getByLabel('Jenis diskon').selectOption({ label: 'Persen (%)' });
  await modal().getByLabel('Besar diskon').fill('10');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Varian ditambahkan.');
  await page.locator('td', { hasText: '10%' }).waitFor();
  await shot('03-product');
}, { setup: true });

step('rejects a selling price below the cost price', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah varian kg' }).click();
  await modal().getByLabel('Harga jual (Rp)').fill('1000');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'tidak kurang dari harga modal' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Harga jual (Rp)').fill('16000');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Varian diperbarui.');
});

step('deletes a variant', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus varian kg' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Varian dihapus.');
  await page.locator('td', { hasText: '10%' }).waitFor({ state: 'detached' });
}, { setup: true });

step('edits the product without a new photo', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah' }).first().click();
  await modal().getByLabel('Sematkan di beranda').check();
  // ready stock once it has a variant (a new product's switch is off and disabled)
  await modal().getByLabel('Stok tersedia').check();
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Produk diperbarui.');
  await page.locator('h1 .fa-thumbtack').waitFor();
  const src = await page.locator('.card img.thumb-lg').getAttribute('src').catch(() => null);
  console.log(`   product photo after edit: ${src}`);
}, { setup: true });

step('keeps the last variant of a ready product', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus varian ikat' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await page.locator('.toast', { hasText: 'set the product not ready first' }).waitFor();
  await closeToasts();
  await page.keyboard.press('Escape').catch(() => {});
  const left = sql(`SELECT count(*) FROM product_variants v JOIN products p ON p.id = v.product_id WHERE p.name = 'Bayam' AND p.record_status = 0 AND v.record_status = 0`);
  console.log(`   active variants left: ${left}`);
  if (left !== '1') throw new Error('the last variant of a ready product was deleted');
}, { needs: ["photo entity: remaining checks (API)", "deletes a variant"] });

step('ready stock and limit rules (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const categoryId = sql(`SELECT id FROM product_categories WHERE record_status = 0 LIMIT 1`);
  const photo = sql(`SELECT product_default_photo FROM setting LIMIT 1`);
  const created = await apiAs(sellerToken, 'POST', '/v1/seller/products', { category_id: categoryId, name: 'Siap E2E', description: '', photo, ready_stock: true });
  const limits = {};
  for (const limit of ['0', '101', 'abc', '100', '']) {
    const r = await apiAs(null, 'GET', `/v1/buyer/products${limit === '' ? '' : `?limit=${limit}`}`);
    limits[limit || 'missing'] = `${r.status}${r.json?.data?.limit !== undefined ? `/${r.json.data.limit}` : ''}`;
    if (r.status === 400 && r.json?.message !== 'limit: must be a whole number from 1 to 100') limits[limit] = `400 ${r.json?.message}`;
  }
  console.log(`   new ready product: ${created.status} ${created.json?.message}; limits ${JSON.stringify(limits)}`);
  if (created.status !== 422) throw new Error('a new product was created ready stock');
  if (limits['0'] !== '400' || limits['101'] !== '400' || limits.abc !== '400' || limits['100'] !== '200/100' || limits.missing !== '200/10') throw new Error('limit rules are wrong');
});

step('lists products with prices', async () => {
  await catalog('Produk');
  const row = page.locator('tr', { hasText: 'Bayam' });
  await row.waitFor();
  console.log(`   row: ${(await row.innerText()).replace(/\s+/g, ' ')}`);
  if (!/Rp/.test(await row.innerText())) throw new Error('no starting price shown');
  await shot('04-products');
});

step('buyer product detail lists other_products of its category (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const [id, categoryId] = sql(`SELECT id, product_category_id FROM products WHERE record_status = 0 LIMIT 1`).split('|');
  // a ready sibling in the same category, and an out-of-stock one that must not be listed
  // the generated search columns can't be inserted: copy the others
  const cols = sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = 'products' AND is_generated = 'NEVER'`);
  sql(`INSERT INTO products (${cols}) SELECT ${cols} FROM (SELECT (jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'name', t.name || ' kembar ' || s, 'ready_stock', s = 1))).* FROM products t, generate_series(1, 2) s WHERE t.id = '${id}') x`);
  const want = Number(sql(`SELECT least(10, count(*)) FROM products WHERE record_status = 0 AND ready_stock AND product_category_id = '${categoryId}' AND id <> '${id}'`));
  for (let i = 0; i < 2; i++) { // the second answer comes from the product cache
    const r = await apiAs(null, 'GET', `/v1/buyer/products/${id}`);
    const others = r.json?.data?.other_products ?? [];
    console.log(`   product ${id}: ${r.status}, ${others.length} other products (want ${want})`);
    if (r.status !== 200 || others.length !== want || want < 1) throw new Error('other_products count');
    if (others.some((p) => p.id === id || p.category_id !== categoryId || !p.ready_stock || p.photo.includes('/') || p.photo_url !== `http://localhost:19000/images/${p.photo}`)) throw new Error('other_products content');
  }
});

step('buyer product search ranks by relevance, tolerates typos and sorts (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const cols = sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = 'products' AND is_generated = 'NEVER'`);
  const add = (name, description, price) => sql(`INSERT INTO products (${cols}) SELECT ${cols} FROM (SELECT (jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'name', '${name}', 'description', '${description}', 'ready_stock', true, 'lowest_selling_price', ${price}))).* FROM products t WHERE t.record_status = 0 AND t.name = 'Bayam') x`);
  add('Bayam Merah', 'Bayam merah segar', 5000);
  add('Kangkung Cabut', 'Sayur hijau, teman tumis bayam', 3000);
  const names = async (q, extra = '') => {
    const r = await apiAs(null, 'GET', `/v1/buyer/products?q=${encodeURIComponent(q)}&limit=100${extra}`);
    if (r.status !== 200) throw new Error(`q=${q}: ${r.status} ${r.json?.message}`);
    return r.json?.data?.rows ?? [];
  };
  const bayam = (await names('bayam')).map((p) => p.name);
  console.log(`   q=bayam: ${bayam.join(', ')}`);
  // the exact name first, then names starting with it, then a match in the description only
  if (bayam[0] !== 'Bayam' || !bayam.includes('Bayam Merah') || !bayam.includes('Bayam kembar 1') || bayam.includes('Bayam kembar 2')) throw new Error('q=bayam matches');
  if (bayam.indexOf('Kangkung Cabut') < Math.max(bayam.indexOf('Bayam Merah'), bayam.indexOf('Bayam kembar 1'))) throw new Error('a description match ranked above name matches');
  const typo = (await names('bayem')).map((p) => p.name);
  console.log(`   q=bayem: ${typo.join(', ')}`);
  if (!typo.includes('Bayam')) throw new Error('typo not tolerated');
  // a word inside another, or one letter more at its start, is another word: "bayam" isn't "ayam"
  add('Ayam Goreng', 'Ayam goreng bumbu', 20000);
  const [byBayam, byAyam, byAyem] = [(await names('bayam')).map((p) => p.name), (await names('ayam')).map((p) => p.name), (await names('ayem')).map((p) => p.name)];
  sql(`UPDATE products SET record_status = 1 WHERE name = 'Ayam Goreng'`);
  console.log(`   q=bayam: ${byBayam.includes('Ayam Goreng') ? 'with' : 'without'} Ayam Goreng; q=ayam: ${byAyam.join(', ')}; q=ayem: ${byAyem.join(', ')}`);
  if (byBayam.includes('Ayam Goreng') || byAyam[0] !== 'Ayam Goreng' || byAyam.some((n) => /bayam/i.test(n)) || !byAyem.includes('Ayam Goreng') || byAyem.some((n) => /bayam/i.test(n))) throw new Error('bayam and ayam mixed up');
  const loud = (await names('  BAYAM  ')).map((p) => p.name);
  if (loud[0] !== 'Bayam') throw new Error('keyword not normalized');
  if ((await names('%')).length !== 0 || (await names('_')).length !== 0) throw new Error('LIKE wildcards not escaped');
  const cheap = (await names('bayam', '&sort_by=lowest_selling_price:asc')).map((p) => Number(p.lowest_selling_price));
  console.log(`   q=bayam cheapest first: ${cheap.join(', ')}`);
  if (cheap.some((v, i) => i > 0 && v < cheap[i - 1])) throw new Error('sort_by=lowest_selling_price');
  const none = await names('zzzqqq');
  if (none.length !== 0) throw new Error('unrelated keyword matched');
}, { needs: ["photo entity: remaining checks (API)", "buyer product detail lists other_products of its category (API)"] });

step('product detail lists similar products, embedded by the self-hosted model (API)', async () => {
  const childProcess = await import('node:child_process');
  const run = childProcess.execFileSync;
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  // async: the fake model answers from this process, so a blocking call would never get its answer
  const embed = () => new Promise((resolve, reject) => {
    childProcess.execFile('./laukpauk', ['product', 'embed'], { cwd: BACKEND_DIR }, (error, stdout, stderr) => {
      const out = `${stdout}${stderr}`;
      for (const line of out.split('\n').filter((l) => /embedded|rror/i.test(l)).slice(-4)) console.log(`   cli: ${line.slice(0, 300)}`);
      if (error) reject(new Error(`product embed: ${error.code}`));
      else resolve(out);
    });
  });
  const cols = sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = 'products' AND is_generated = 'NEVER'`);
  const add = (name, description, ready) => sql(`INSERT INTO products (${cols}) SELECT ${cols} FROM (SELECT (jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'name', '${name}', 'description', '${description}', 'ready_stock', ${ready}, 'pinned', false, 'embedded_text_hash', ''))).* FROM products t WHERE t.record_status = 0 AND t.name = 'Bayam') x RETURNING id`).split('\n')[0];
  const target = add('Tomat Gondol', 'Tomat gondol', true);
  add('Tomat Ceri', 'Tomat ceri', true);
  add('Tomat Sayur', 'Tomat sayur', false);
  await embed();
  const stale = sql(`SELECT count(*) FROM products WHERE record_status = 0 AND embedded_text_hash <> embedding_text_hash`);
  const embeddings = sql(`SELECT count(*) || ' ' || min(model) FROM product_embeddings`);
  console.log(`   after embed: ${stale} stale, embeddings: ${embeddings}, model calls: ${embeddingCalls.length}`);
  if (stale !== '0' || !embeddings.endsWith(' fake-embedding')) throw new Error('products not embedded');
  if (!embeddingCalls.some((c) => c.input.includes('title: Tomat Gondol | text: Sayuran. Tomat gondol') || c.input.some((t) => t.startsWith('title: Tomat Gondol | text: ')))) throw new Error('embedding text');
  const detail = async () => {
    const r = await apiAs(null, 'GET', `/v1/buyer/products/${target}`);
    if (r.status !== 200) throw new Error(`detail: ${r.status} ${r.json?.message}`);
    return (r.json?.data?.other_products ?? []).map((p) => p.name);
  };
  let similar = await detail();
  console.log(`   Produk Serupa of Tomat Gondol: ${similar.join(', ')}`);
  if (similar[0] !== 'Tomat Ceri' || similar.includes('Tomat Sayur') || similar.includes('Tomat Gondol') || similar.length > 10) throw new Error('similar products');
  // an edit is embedded again and moves the product out of the top
  sql(`UPDATE products SET name = 'Kol Ungu', description = 'Kol ungu' WHERE name = 'Tomat Ceri'`);
  if (sql(`SELECT count(*) FROM products WHERE embedded_text_hash <> embedding_text_hash AND name = 'Kol Ungu'`) !== '1') throw new Error('edit not marked to embed');
  const calls = embeddingCalls.length;
  await embed();
  if (embeddingCalls.length === calls) throw new Error('edit not embedded');
  similar = await detail();
  console.log(`   after the edit: ${similar.join(', ')}`);
  if (similar[0] === 'Kol Ungu') throw new Error('edited product still the most similar');
  sql(`UPDATE products SET record_status = 1 WHERE name IN ('Tomat Gondol', 'Kol Ungu', 'Tomat Sayur')`);
}, { needs: ["photo entity: remaining checks (API)", "buyer product search ranks by relevance, tolerates typos and sorts (API)"] });

step('SIMILAR_PRODUCTS_SOURCE: postgres (words, category, bought together) and category, without a model (API)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const cols = sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = 'products' AND is_generated = 'NEVER'`);
  // copies of Bayam with another name (and maybe another category); embedded_text_hash left as it is, so the model
  // isn't asked
  const add = (name, description, categoryId) => sql(`INSERT INTO products (${cols}) SELECT ${cols} FROM (SELECT (jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'name', '${name}', 'description', '${description}', 'ready_stock', true, 'pinned', false${categoryId ? `, 'product_category_id', '${categoryId}', 'product_category_name', 'Bumbu E2E'` : ''}))).* FROM products t WHERE t.record_status = 0 AND t.name = 'Bayam') x RETURNING id`).split('\n')[0];
  // another category: an existing one, or a copy of Bayam's
  const categoryCols = sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = 'product_categories' AND is_generated = 'NEVER'`);
  const otherCategory = sql(`SELECT c.id FROM product_categories c JOIN products b ON b.name = 'Bayam' AND b.record_status = 0 WHERE c.id <> b.product_category_id ORDER BY c.id LIMIT 1`)
    || sql(`INSERT INTO product_categories (${categoryCols}) SELECT ${categoryCols} FROM (SELECT (jsonb_populate_record(c, jsonb_build_object('id', uuidv7(), 'name', 'Bumbu E2E'))).* FROM product_categories c JOIN products b ON b.product_category_id = c.id AND b.name = 'Bayam' AND b.record_status = 0) x RETURNING id`).split('\n')[0];
  const target = add('Cabai Rawit Merah', 'Cabai rawit merah pedas');
  add('Cabai Rawit Hijau', 'Cabai rawit hijau');
  add('Cabai Merah Keriting', 'Cabai merah keriting');
  const paired = add('Garam Dapur Halus', 'Garam halus', otherCategory);
  add('Sabun Cuci Piring', 'Sabun', otherCategory);
  sql(`INSERT INTO product_pairs (product_id, paired_product_id, rank, orders, score) VALUES ('${target}', '${paired}', 1, 5, 1)`);
  const start = (port, source) => new Promise((resolve, reject) => {
    const proc = childProcess.spawn('./laukpauk', ['run'], { cwd: BACKEND_DIR, env: { ...process.env, PORT: String(port), SIMILAR_PRODUCTS_SOURCE: source }, stdio: ['ignore', 'pipe', 'pipe'] });
    let log = '';
    proc.stdout.on('data', (d) => { log += d; });
    proc.stderr.on('data', (d) => { log += d; });
    const deadline = Date.now() + 60000;
    const poll = async () => {
      try {
        if ((await fetch(`http://localhost:${port}/ping`)).ok) return resolve(proc);
      } catch {}
      if (proc.exitCode !== null || Date.now() > deadline) return reject(new Error(`${source} backend: ${log.slice(-600)}`));
      setTimeout(poll, 1000);
    };
    poll();
  });
  const similarOn = async (port) => {
    const r = await fetch(`http://localhost:${port}/v1/buyer/products/${target}`);
    const json = await r.json();
    return (json?.data?.other_products ?? []).map((p) => p.name);
  };
  const postgres = await start(19001, 'postgres');
  const category = await start(19002, 'category');
  try {
    const byPostgres = await similarOn(19001);
    const byCategory = await similarOn(19002);
    console.log(`   postgres: ${byPostgres.join(', ')}`);
    console.log(`   category: ${byCategory.join(', ')}`);
    if (byPostgres[0] !== 'Cabai Rawit Hijau' || byPostgres[1] !== 'Cabai Merah Keriting' || !byPostgres.includes('Garam Dapur Halus')
      || byPostgres.includes('Sabun Cuci Piring') || byPostgres.includes('Cabai Rawit Merah') || byPostgres.length > 10) throw new Error('the postgres source is wrong');
    if (byCategory.includes('Garam Dapur Halus') || byCategory.includes('Sabun Cuci Piring') || byCategory.length < 2 || byCategory.length > 10) throw new Error('the category source is wrong');
    const bad = await new Promise((resolve) => {
      const proc = childProcess.spawn('./laukpauk', ['run'], { cwd: BACKEND_DIR, env: { ...process.env, PORT: '19003', SIMILAR_PRODUCTS_SOURCE: 'ollama' } });
      let log = '';
      proc.stdout.on('data', (d) => { log += d; });
      proc.stderr.on('data', (d) => { log += d; });
      const timer = setTimeout(() => { proc.kill(); resolve('still running'); }, 30000);
      proc.on('exit', (code) => { clearTimeout(timer); resolve(`exit ${code}: ${/SIMILAR_PRODUCTS_SOURCE must be/.test(log)}`); });
    });
    console.log(`   unknown source: ${bad}`);
    if (bad !== 'exit 1: true') throw new Error('an unknown source started, or exited 0');
  } finally {
    postgres.kill();
    category.kill();
    sql(`DELETE FROM product_pairs WHERE product_id = '${target}'`);
    sql(`UPDATE products SET record_status = 1 WHERE name IN ('Cabai Rawit Merah', 'Cabai Rawit Hijau', 'Cabai Merah Keriting', 'Garam Dapur Halus', 'Sabun Cuci Piring')`);
  }
});

step('search misses become synonyms in the seller app', async () => {
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const buyerSearch = async (q, extra = '') => {
    const r = await apiAs(null, 'GET', `/v1/buyer/products?q=${encodeURIComponent(q)}&limit=100${extra}`);
    if (r.status !== 200) throw new Error(`q=${q}: ${r.status}`);
    return (r.json?.data?.rows ?? []).map((p) => p.name);
  };
  if ((await buyerSearch('Lombok')).length !== 0 || (await buyerSearch('lombok')).length !== 0) throw new Error('lombok matched before a synonym');
  await buyerSearch('lombok', '&next_row_no=5'); // a later page isn't counted
  const misses = await apiAs(sellerToken, 'GET', '/v1/seller/search_misses?q=lombok');
  const miss = misses.json?.data?.rows?.[0];
  console.log(`   miss: ${miss?.keyword} ×${miss?.searches}`);
  if (misses.status !== 200 || miss?.keyword !== 'lombok' || miss?.searches !== 2) throw new Error('search miss not counted');
  const unauth = await apiAs(null, 'GET', '/v1/seller/search_misses');
  if (unauth.status !== 401) throw new Error(`search misses without a token: ${unauth.status}`);

  await catalog('Pencarian');
  await page.getByRole('link', { name: 'Pencarian tanpa hasil' }).click();
  await page.locator('tr', { hasText: 'lombok' }).getByText('2×').waitFor();
  await shot('search-misses');
  await closeToasts();
  await page.getByRole('button', { name: 'Jadikan sinonim lombok' }).click();
  await modal().getByLabel('Kata').fill('lombok, bayam');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Sinonim ditambahkan.');
  await page.locator('tr', { hasText: 'lombok' }).waitFor({ state: 'detached' });

  const found = await buyerSearch('lombok');
  console.log(`   q=lombok after the synonym: ${found.join(', ')}`);
  if (!found.includes('Bayam')) throw new Error('synonym not applied');
  if ((await buyerSearch('lombok merah')).indexOf('Bayam Merah') !== 0) throw new Error('synonym phrase not ranked');

  const taken = await apiAs(sellerToken, 'POST', '/v1/seller/search_synonyms', { words: ['Bayam', 'kangkung'] });
  console.log(`   word in another group: ${taken.status} ${taken.json?.message}`);
  if (taken.status !== 422 || taken.json?.message !== 'words: "bayam" is already in another group') throw new Error('word in two groups');
  const single = await apiAs(sellerToken, 'POST', '/v1/seller/search_synonyms', { words: ['solo', ' SOLO '] });
  if (single.status !== 400) throw new Error(`one word accepted: ${single.status}`);

  await page.getByRole('link', { name: 'Sinonim' }).click();
  await page.locator('tr', { hasText: 'lombok' }).waitFor();
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah lombok, bayam' }).click();
  await modal().getByLabel('Kata').fill('lombok, bayam, cabe');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Sinonim diperbarui.');
  await page.locator('tr', { hasText: 'cabe' }).waitFor();
  if (!(await buyerSearch('cabe')).includes('Bayam')) throw new Error('edited synonym not applied');
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus lombok, bayam, cabe' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Sinonim dihapus.');
  if ((await buyerSearch('lombok')).length !== 0) throw new Error('deleted synonym still applied');

  await page.getByRole('link', { name: 'Pencarian tanpa hasil' }).click();
  await page.locator('tr', { hasText: 'lombok' }).waitFor();
  await closeToasts();
  await page.getByRole('button', { name: 'Abaikan lombok' }).click();
  await modal().getByRole('button', { name: 'Abaikan' }).click();
  await toast('Pencarian diabaikan.');
  await page.locator('tr', { hasText: 'lombok' }).waitFor({ state: 'detached' });
}, { needs: ["deletes a variant", "buyer product search ranks by relevance, tolerates typos and sorts (API)"] });

step('search cleanup: misses not repeated for 90 days go, recent ones stay (CLI)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const day = 864e5 * 1e6;
  const now = Date.now() * 1e6;
  sql(`INSERT INTO search_misses (keyword, searches, first_searched_at, last_searched_at) VALUES
    ('lama sekali', 3, ${now - 120 * day}, ${now - 91 * day}), ('baru saja', 1, ${now - 89 * day}, ${now - 89 * day})`);
  const out = await new Promise((resolve, reject) => childProcess.execFile('./laukpauk', ['search', 'cleanup'], { cwd: BACKEND_DIR },
    (error, stdout, stderr) => (error ? reject(new Error(`search cleanup: ${error.code} ${stderr}`)) : resolve(`${stdout}${stderr}`))));
  const left = sql(`SELECT string_agg(keyword, ',' ORDER BY keyword) FROM search_misses WHERE keyword IN ('lama sekali', 'baru saja')`);
  console.log(`   ${out.match(/search cleanup: [^"]+/)?.[0]}; left: ${left}`);
  if (left !== 'baru saja') throw new Error('search misses cleanup');
  sql(`DELETE FROM search_misses WHERE keyword = 'baru saja'`);
});

step('buyer products filtered by product_category_id (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const rows = sql(`SELECT product_category_id, count(*) FROM products WHERE record_status = 0 AND ready_stock GROUP BY 1 ORDER BY 2 DESC LIMIT 1`);
  if (!rows) throw new Error('no buyer-visible product to filter');
  const [categoryId, count] = rows.split('|');
  const r = await apiAs(null, 'GET', `/v1/buyer/products?product_category_id=${categoryId}&limit=100`);
  const got = r.json?.data?.rows ?? [];
  console.log(`   category ${categoryId}: ${r.status}, ${got.length} rows (want ${count})`);
  if (r.status !== 200 || got.length !== Number(count) || got.some((p) => p.category_id !== categoryId)) throw new Error('filter by product_category_id failed');
  const other = await apiAs(null, 'GET', `/v1/buyer/products?product_category_id=00000000-0000-7000-8000-000000000000`);
  if (other.status !== 200 || (other.json?.data?.rows ?? []).length !== 0) throw new Error(`unknown category: ${other.status}`);
  const bad = await apiAs(null, 'GET', '/v1/buyer/products?product_category_id=abc');
  console.log(`   invalid product_category_id: ${bad.status} ${bad.json?.message}`);
  if (bad.status !== 400 || bad.json?.message !== 'product_category_id: is invalid') throw new Error('invalid product_category_id accepted');
}, { needs: ["photo entity: remaining checks (API)"] });

step('saves settings', async () => {
  await page.locator('#topbar').getByRole('link', { name: 'Pengaturan', exact: true }).click();
  await page.getByRole('heading', { name: 'Pengaturan' }).waitFor();
  await shot('05-settings');
  await page.getByLabel('Ongkos kirim per km').fill('2750');
  // a new store has no bank account or privacy policy yet: they are required
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await page.locator('#bank_account_number:invalid').waitFor();
  await page.getByLabel('Nomor rekening').fill('1234567890');
  await page.getByLabel('Atas nama rekening').fill('PT Laukpauk Sejahtera');
  await page.getByLabel('URL kebijakan privasi').fill('https://laukpauk.id/kebijakan-privasi');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  const buyerSetting = (await apiAs(null, 'GET', '/v1/buyer/setting')).json?.data;
  console.log(`   buyer setting: ${buyerSetting?.bank_account_number} / ${buyerSetting?.bank_account_holder} / ${buyerSetting?.privacy_policy_url}`);
  if (buyerSetting?.bank_account_number !== '1234567890' || buyerSetting?.bank_account_holder !== 'PT Laukpauk Sejahtera'
    || buyerSetting?.privacy_policy_url !== 'https://laukpauk.id/kebijakan-privasi') throw new Error('buyer setting lacks the bank account or privacy policy');
  const token = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const sellerSetting = (await apiAs(token, 'GET', '/v1/seller/setting')).json?.data;
  const badUrl = await apiAs(token, 'POST', '/v1/seller/setting', { ...sellerSetting, privacy_policy_url: 'ftp://laukpauk.id/privasi' });
  console.log(`   privacy_policy_url ftp: ${badUrl.status} ${badUrl.json?.message}`);
  if (badUrl.status !== 400 || badUrl.json?.message !== 'privacy_policy_url: is invalid') throw new Error('a non-http privacy policy URL was accepted');
  await page.reload();
  await page.getByLabel('Ongkos kirim per km').waitFor();
  const value = await page.getByLabel('Ongkos kirim per km').inputValue();
  if (value !== '2750') throw new Error(`delivery cost per km is ${value} after reload`);
}, { setup: true });

step('settings: referral slots must add up', async () => {
  await closeToasts();
  const enabled = page.getByLabel('Poin referal aktif');
  if (!(await enabled.isChecked())) await enabled.check();
  await page.getByLabel('Jumlah poin referal').fill('10000');
  await page.getByLabel('Pembagian poin per transaksi').fill('5000, 3000');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await page.locator('#slotsFeedback', { hasText: 'Totalnya harus sama' }).waitFor({ state: 'visible' });
  await page.getByLabel('Pembagian poin per transaksi').fill('5000, 3000, 2000');
  await page.getByLabel('Poin untuk pengguna kode referal').fill('7500');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  const s = (await apiAs(null, 'GET', '/v1/buyer/setting')).json?.data;
  console.log(`   referral: referrer ${s?.referrer_points_amount} ${JSON.stringify(s?.referrer_points_slots)}, referee ${s?.referee_points}, expense ${s?.referral_points_expense}`);
  if (s?.referrer_points_amount !== 10000 || JSON.stringify(s?.referrer_points_slots) !== '[5000,3000,2000]' || s?.referee_points !== 7500
    || 'referral_points_expense' in s) throw new Error('referral settings were not saved under their new names');
});

step('settings: changes a default photo', async () => {
  const before = await page.evaluate(async () => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body) => {
      const res = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body });
      return { status: res.status, json: await res.json().catch(() => null) };
    };
    const def = (await call('GET', '/v1/seller/setting')).json?.data?.product_category_default_photo;
    const created = await call('POST', '/v1/seller/product_categories', JSON.stringify({ name: 'Probe Default', photo: def }));
    return { def, status: created.status, id: created.json?.data?.id };
  });
  console.log(`   before: ${JSON.stringify(before)}`);
  await closeToasts();
  await page.reload();
  await page.getByLabel('Kategori produk', { exact: true }).waitFor();
  await page.getByLabel('Kategori produk', { exact: true }).setInputFiles(PHOTO);
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  await page.getByLabel('Kategori produk', { exact: true }).waitFor();
  await shot('05b-settings-default-photos');
  const after = await page.evaluate(async (id) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body) => {
      const res = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body });
      return { status: res.status, json: await res.json().catch(() => null) };
    };
    const def = (await call('GET', '/v1/seller/setting')).json?.data?.product_category_default_photo;
    const row = (await call('GET', `/v1/seller/product_categories/${id}`)).json?.data;
    const edit = await call('PUT', `/v1/seller/product_categories/${id}`, JSON.stringify({ name: 'Probe Default 2', photo: row?.photo }));
    return { def, rowPhoto: row?.photo, editOldDefault: [edit.status, edit.json?.message] };
  }, before.id);
  console.log(`   after: ${JSON.stringify(after)}`);
  const img = await page.locator('img[alt="Kategori produk"]').getAttribute('src');
  console.log(`   thumbnail: ${img}`);
  const rec = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT table_name, record_status, table_id IS NULL FROM photos WHERE filename = '${after.def}'`]).toString().trim();
  console.log(`   photo record: ${rec}`);
  if (!after.def || after.def === before.def) throw new Error('default photo not changed');
  if (after.rowPhoto !== after.def) throw new Error(`record on the old default kept ${after.rowPhoto}`);
  if (after.editOldDefault[0] !== 200) throw new Error(`editing a record on the old default: ${after.editOldDefault}`);
  const more = await page.evaluate(async ({ photoB64, first }) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body, type = 'application/json') => {
      const res = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': type }, body });
      return { status: res.status, json: await res.json().catch(() => null) };
    };
    const setting = (await call('GET', '/v1/seller/setting')).json?.data;
    const bogus = await call('POST', '/v1/seller/setting', JSON.stringify({ ...setting, product_category_default_photo: 'nope.webp' }));
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const wrongTable = (await call('POST', '/v1/seller/photos/banners', png, 'image/png')).json?.data?.filename;
    const misfiled = await call('POST', '/v1/seller/setting', JSON.stringify({ ...setting, product_category_default_photo: wrongTable }));
    const second = (await call('POST', '/v1/seller/photos/setting', png, 'image/png')).json?.data?.filename;
    const changed = await call('POST', '/v1/seller/setting', JSON.stringify({ ...setting, product_category_default_photo: second }));
    return { bogus: [bogus.status, bogus.json?.message], misfiled: [misfiled.status, misfiled.json?.message], changed: changed.status, second, first };
  }, { photoB64: readPhoto(PHOTO).toString('base64'), first: after.def });
  console.log(`   more: ${JSON.stringify(more)}`);
  const states = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT filename = '${more.first}', record_status, deleted_by IS NOT NULL FROM photos WHERE filename IN ('${more.first}', '${more.second}') ORDER BY created_at`]).toString().trim().replace(/\n/g, ' ; ');
  const rowNow = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT photo = '${more.second}' FROM product_categories WHERE id = '${before.id}'`]).toString().trim();
  console.log(`   default photo records (first?, status, deleted_by?): ${states}; category on new default: ${rowNow}`);
  if (more.bogus[0] !== 422 || more.misfiled[0] !== 422 || more.changed !== 200) throw new Error('setting default photo checks failed');
  if (states !== 't|1|t ; f|0|f' || rowNow !== 't') throw new Error('previous default photo not retired or record not moved');
  if (!img?.endsWith(encodeURIComponent(after.def))) throw new Error('thumbnail not the new default');
});

step('seeds transactions', async () => {
  execFileSync('psql', [process.env.DB_WRITE_URL, '-q', '-f', fileURLToPath(new URL('seed.sql', import.meta.url))], { stdio: 'inherit' });
}, { setup: true });

step('lists transactions and filters by status', async () => {
  await page.locator('#topbar').getByRole('link', { name: 'Transaksi', exact: true }).click();
  await page.locator('tr', { hasText: 'LP26334001E2E1' }).waitFor();
  await page.getByRole('link', { name: 'Perlu diproses' }).click();
  await page.waitForURL(/status=1/);
  await page.locator('tr', { hasText: 'LP26334002E2E2' }).locator('.badge', { hasText: 'Pembatalan diajukan' }).waitFor();
  await page.getByRole('link', { name: 'Selesai', exact: true }).click();
  await page.locator('text=Tidak ada transaksi yang cocok.').waitFor();
  await page.getByRole('link', { name: 'Semua', exact: true }).click();
  await shot('06-transactions');
});

step('processes a transaction with a revision', async () => {
  await page.getByRole('link', { name: 'LP26334001E2E1' }).click();
  await page.getByRole('heading', { name: 'LP26334001E2E1' }).waitFor();
  await shot('07-transaction-paid');
  await page.getByRole('button', { name: 'Proses pesanan' }).click();
  await modal().getByLabel(/^Jumlah /).fill('2');
  await modal().getByRole('button', { name: 'Proses' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Wajib diisi jika jumlah dikurangi.' }).waitFor({ state: 'visible' });
  await modal().getByLabel(/^Catatan revisi /).fill('Stok tinggal 2');
  await modal().getByRole('button', { name: 'Proses' }).click();
  await toast('Pesanan diproses.');
  await page.locator('.badge', { hasText: 'Diproses' }).waitFor();
  await page.locator('text=Stok tinggal 2').waitFor();
  const total = await page.locator('dt', { hasText: 'Total setelah revisi' }).locator('xpath=following-sibling::dd[1]').innerText();
  const refund = await page.locator('dt', { hasText: 'Selisih revisi ke dompet pembeli' }).locator('xpath=following-sibling::dd[1]').innerText();
  console.log(`   revised total ${total}, refund ${refund}`);
  if (!/16\.000/.test(total) || !/5\.000/.test(refund)) throw new Error(`expected revised total Rp16.000 and refund Rp5.000, got ${total} / ${refund}`);
}, { needs: ["validates a category name", "search misses become synonyms in the seller app", "lists transactions and filters by status"] });

step('ships a transaction', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Kirim pesanan' }).click();
  await modal().getByLabel('Ongkos kirim aktual (Rp)').fill('7000');
  await modal().getByRole('button', { name: 'Kirim' }).click();
  await toast('Pesanan dikirim.');
  await page.locator('.badge', { hasText: 'Dikirim' }).waitFor();
}, { needs: ["processes a transaction with a revision"] });

step('completes a transaction', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tandai selesai' }).click();
  await modal().getByRole('button', { name: 'Tandai selesai' }).click();
  await toast('Pesanan selesai.');
  await page.locator('.badge', { hasText: 'Selesai' }).waitFor();
  await shot('08-transaction-completed');
}, { needs: ["lists transactions and filters by status", "ships a transaction"] });

step('approves a cancellation', async () => {
  await page.goto(APP + '#/transactions');
  await page.getByRole('link', { name: 'LP26334002E2E2' }).click();
  await page.locator('text=Salah pesan').waitFor();
  await page.getByRole('button', { name: 'Setujui pembatalan' }).click();
  await modal().getByRole('button', { name: 'Setujui pembatalan' }).click();
  await toast('Pembatalan disetujui.');
  await page.locator('.badge', { hasText: 'Dibatalkan' }).waitFor();
  const cancelled = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', "SELECT status, sub_status, cancelled_by IS NOT NULL, cancelled_at IS NOT NULL FROM transactions WHERE reference_number = 'LP26334002E2E2'"]).toString().trim();
  if (cancelled !== '8|8|t|t') throw new Error(`cancelled: ${cancelled}`);
});

step('deletes a category', async () => {
  await closeToasts();
  await page.goto(APP + '#/categories');
  await page.getByRole('button', { name: 'Hapus Buah' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Kategori dihapus.');
  await page.locator('td', { hasText: 'Buah' }).waitFor({ state: 'detached' });
});


const promo = async (item) => {
  await closeToasts();
  await page.locator('#topbar').getByRole('button', { name: 'Promosi' }).click();
  await page.locator('#topbar .dropdown-menu').getByRole('link', { name: item, exact: true }).click();
};
const isoDay = (offset) => {
  const d = new Date(Date.now() + offset * 86400000);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
const buyerApi = (path) => page.evaluate((p) => fetch(`http://localhost:19000${p}`).then((r) => r.json()), path);

step('banners: needs a photo, adds, hides, edits, replaces the photo', async () => {
  await promo('Banner');
  await page.getByRole('heading', { name: 'Banner' }).waitFor();
  await page.getByRole('button', { name: 'Tambah banner' }).click();
  await modal().getByLabel('Nama').fill('Panen Raya');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Foto wajib dipilih.' }).waitFor({ state: 'visible' });
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByLabel('Deskripsi').fill('Sayur segar setiap pagi');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Banner ditambahkan.');
  const row = page.locator('tr', { hasText: 'Panen Raya' });
  await row.locator('.badge', { hasText: 'Tampil' }).waitFor();
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Panen Raya'))?.querySelector('img')?.naturalWidth > 0, null, { timeout: 5000 });
  let buyer = await buyerApi('/v1/buyer/banners');
  if (!JSON.stringify(buyer.data).includes('Panen Raya')) throw new Error('visible banner missing from the buyer list');
  await row.getByRole('button', { name: 'Sembunyikan Panen Raya' }).click();
  await toast('Banner disembunyikan.');
  await page.locator('tr', { hasText: 'Panen Raya' }).locator('.badge', { hasText: 'Disembunyikan' }).waitFor();
  buyer = await buyerApi('/v1/buyer/banners');
  if (JSON.stringify(buyer.data).includes('Panen Raya')) throw new Error('hidden banner still in the buyer list');
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Panen Raya' }).click();
  await modal().getByLabel('Nama').fill('Panen Raya Desember');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Banner diperbarui.');
  await closeToasts();
  const before = await page.locator('tr', { hasText: 'Panen Raya Desember' }).locator('img').getAttribute('src');
  await page.getByRole('button', { name: 'Ubah Panen Raya Desember' }).click();
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Banner diperbarui.');
  await page.waitForFunction((old) => {
    const img = [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Panen Raya Desember'))?.querySelector('img');
    return img && img.getAttribute('src') !== old && img.naturalWidth > 0;
  }, before, { timeout: 5000 });
  await shot('10-banners');
});

step('banners: deletes', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus Panen Raya Desember' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Banner dihapus.');
  await page.locator('tr', { hasText: 'Panen Raya Desember' }).waitFor({ state: 'detached' });
}, { needs: ["deletes a variant", "banners: needs a photo, adds, hides, edits, replaces the photo"] });

step('vouchers: validates, adds with a photo, rejects a duplicate code, edits, deletes', async () => {
  await promo('Voucher');
  await page.getByRole('heading', { name: 'Voucher' }).waitFor();
  await page.getByRole('button', { name: 'Tambah voucher' }).click();
  await modal().getByLabel('Kode').fill('hemat10');
  await modal().getByLabel('Nama').fill('Hemat Sepuluh Ribu');
  await modal().getByLabel('Potongan untuk').selectOption({ label: 'Belanja' });
  await modal().getByLabel('Untuk pembeli').selectOption({ label: 'Pembeli baru' });
  await modal().getByLabel('Potongan', { exact: true }).fill('10000');
  await modal().getByLabel('Minimal belanja').fill('50000');
  await modal().getByLabel('Kuota per pembeli').fill('2');
  await modal().getByLabel('Mulai tanggal').fill(isoDay(0));
  await modal().getByLabel('Sampai tanggal').fill(isoDay(-1));
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'tidak sebelum tanggal mulai' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Sampai tanggal').fill(isoDay(30));
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  // an excluded product, picked from the search; Enter in the search doesn't submit
  await modal().getByLabel('Produk yang dikecualikan').fill('bayam');
  await modal().getByLabel('Produk yang dikecualikan').press('Enter');
  const pick = modal().locator('[data-add-excluded]').first();
  await pick.waitFor();
  const excludedName = (await pick.innerText()).trim();
  await pick.click();
  await modal().locator('[data-excluded-chips]', { hasText: excludedName }).waitFor();
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Voucher ditambahkan.');
  const row = page.locator('tr', { hasText: 'HEMAT10' });
  await row.waitFor();
  if (!(await row.innerText()).includes('1 produk dikecualikan')) throw new Error('the excluded product count is not shown');
  console.log(`   row: ${(await row.innerText()).replace(/\s+/g, ' ')}`);
  for (const text of ['Rp 10.000', 'Belanja', 'Pembeli baru', '00.00', '23.59']) {
    if (!(await row.innerText()).replace(/\u00a0/g, ' ').includes(text)) throw new Error(`row lacks ${text}`);
  }
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('HEMAT10'))?.querySelector('img')?.naturalWidth > 0, null, { timeout: 5000 });
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah voucher' }).click();
  await modal().getByLabel('Kode').fill('HEMAT10');
  await modal().getByLabel('Nama').fill('Duplikat');
  await modal().getByLabel('Potongan', { exact: true }).fill('5000');
  await modal().getByLabel('Minimal belanja').fill('20000');
  await modal().getByLabel('Mulai tanggal').fill(isoDay(0));
  await modal().getByLabel('Sampai tanggal').fill(isoDay(7));
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'code: already exists' }).waitFor();
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
  await page.getByRole('button', { name: 'Ubah HEMAT10' }).click();
  // the detail's excluded product comes back as a chip, and is removed
  const chip = modal().getByRole('button', { name: `Hapus ${excludedName}` });
  await chip.waitFor();
  console.log(`   excluded product: ${excludedName}, shown again when editing`);
  await chip.click();
  await modal().getByLabel('Potongan', { exact: true }).fill('15000');
  await modal().getByLabel('Setiap hari mulai pukul').fill('06:00');
  await modal().getByLabel('Sampai pukul').fill('20:00');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Voucher diperbarui.');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('HEMAT10'))?.textContent.includes('15.000'), null, { timeout: 5000 }).catch(() => {});
  const edited = (await page.locator('tr', { hasText: 'HEMAT10' }).innerText()).replace(/\u00a0/g, ' ');
  if (!edited.includes('Rp 15.000') || !edited.includes('06.00') || !edited.includes('20.00') || edited.includes('dikecualikan')) throw new Error(`edit not shown: ${edited.replace(/\s+/g, ' ')}`);
  await shot('11-vouchers');
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus HEMAT10' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Voucher dihapus.');
  await page.locator('tr', { hasText: 'HEMAT10' }).waitFor({ state: 'detached' });
});

step('gifts (seller app): the switch in Pengaturan, adds with a photo, edits, deletes', async () => {
  await page.goto(APP + '#/settings');
  const giftSwitch = page.getByLabel('Hadiah aktif');
  await giftSwitch.waitFor();
  await giftSwitch.check();
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  const on = (await apiAs(null, 'GET', '/v1/buyer/setting')).json?.data?.gift_enabled;
  await closeToasts();
  await promo('Hadiah');
  await page.getByRole('heading', { name: 'Hadiah' }).waitFor();
  await page.getByRole('button', { name: 'Tambah hadiah' }).click();
  await modal().getByLabel('Nama').fill('Payung Lipat');
  await modal().getByLabel('Minimal belanja').fill('150000');
  await modal().getByLabel('Kuota').fill('25');
  await modal().getByLabel('Berlaku mulai').fill(`${isoDay(0)}T08:00`);
  await modal().getByLabel('Berlaku sampai').fill(`${isoDay(0)}T07:00`);
  await modal().getByLabel('Deskripsi').fill('Payung lipat untuk belanja di musim hujan');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'setelah waktu mulai' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Berlaku sampai').fill(`${isoDay(30)}T20:00`);
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Hadiah ditambahkan.');
  const row = page.locator('tr', { hasText: 'Payung Lipat' });
  await row.waitFor();
  const text = (await row.innerText()).replace(/ /g, ' ').replace(/\s+/g, ' ');
  console.log(`   switch saved: ${on}; row: ${text}`);
  if (on !== true || !text.includes('Rp 150.000') || !text.includes('25')) throw new Error('the gift row or the switch is wrong');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Payung Lipat'))?.querySelector('img')?.naturalWidth > 0, null, { timeout: 5000 });
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Payung Lipat' }).click();
  await modal().getByLabel('Kuota').fill('30');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Hadiah diperbarui.');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Payung Lipat'))?.textContent.includes('30'), null, { timeout: 5000 });
  await shot('11b-gifts');
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus Payung Lipat' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Hadiah dihapus.');
  await page.locator('tr', { hasText: 'Payung Lipat' }).waitFor({ state: 'detached' });
  // off again, for the steps after
  await page.goto(APP + '#/settings');
  await page.getByLabel('Hadiah aktif').uncheck();
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  await closeToasts();
});

step('promotions: adds, edits, deletes', async () => {
  await promo('Promo');
  await page.getByRole('heading', { name: 'Promo' }).waitFor();
  await page.getByRole('button', { name: 'Tambah promo' }).click();
  await modal().getByLabel('Kode').fill('akhir tahun');
  await modal().getByLabel('Nama').fill('Promo Akhir Tahun');
  await modal().getByLabel('Potongan belanja').fill('7500');
  await modal().getByLabel('Mulai tanggal').fill(isoDay(0));
  await modal().getByLabel('Sampai tanggal').fill(isoDay(31));
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'hanya huruf, angka, dan tanda hubung' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Kode').fill('akhirtahun');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Promo ditambahkan.');
  const row = page.locator('tr', { hasText: 'AKHIRTAHUN' });
  await row.waitFor();
  console.log(`   row: ${(await row.innerText()).replace(/\s+/g, ' ')}`);
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah AKHIRTAHUN' }).click();
  await modal().getByLabel('Kuota per pembeli').fill('3');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Promo diperbarui.');
  await page.locator('tr', { hasText: 'AKHIRTAHUN' }).locator('td', { hasText: /^3$/ }).waitFor();
  await shot('12-promotions');
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus AKHIRTAHUN' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Promo dihapus.');
  await page.locator('tr', { hasText: 'AKHIRTAHUN' }).waitFor({ state: 'detached' });
});

for (const [menu, heading, noun, pointsLabel] of [
  ['Poin didapat', 'Poin Didapat', 'aturan poin', 'Poin didapat'],
  ['Poin dipakai', 'Poin Dipakai', 'batas poin', 'Poin maksimal dipakai'],
]) {
  step(`${menu}: validates the range, adds, edits, deletes`, async () => {
    await promo(menu);
    await page.getByRole('heading', { name: heading }).waitFor();
    const before = await page.locator('tbody tr').count();
    console.log(`   seeded rows: ${before}`);
    await page.getByRole('button', { name: `Tambah ${noun}` }).click();
    await modal().getByLabel('Belanja dari').fill('900000000');
    await modal().getByLabel('Sampai').fill('800000000');
    await modal().getByLabel(pointsLabel).fill('40');
    await modal().getByRole('button', { name: 'Simpan' }).click();
    await modal().locator('.invalid-feedback', { hasText: 'Harus lebih dari batas bawah.' }).waitFor({ state: 'visible' });
    await modal().getByLabel('Sampai').fill('950000000');
    await modal().getByRole('button', { name: 'Simpan' }).click();
    const outcome = await Promise.race([
      page.locator('.toast', { hasText: `${noun.charAt(0).toUpperCase()}${noun.slice(1)} ditambahkan.` }).waitFor().then(() => 'ok'),
      modal().locator('.alert').waitFor().then(async () => `error: ${await modal().locator('.alert').innerText()}`),
    ]);
    if (outcome !== 'ok') throw new Error(outcome);
    const row = page.locator('tr', { hasText: 'Rp 900.000.000' });
    await row.waitFor();
    await closeToasts();
    await row.getByRole('button', { name: /^Ubah / }).click();
    await modal().getByLabel(pointsLabel).fill('45');
    await modal().getByRole('button', { name: 'Simpan' }).click();
    await toast('diperbarui.');
    await page.locator('tr', { hasText: 'Rp 900.000.000' }).locator('td', { hasText: '45 poin' }).waitFor();
    await shot(`13-${menu.replace(/\W+/g, '-')}`);
    await closeToasts();
    await page.locator('tr', { hasText: 'Rp 900.000.000' }).getByRole('button', { name: /^Hapus / }).click();
    await modal().getByRole('button', { name: 'Hapus' }).click();
    await toast('dihapus.');
    await page.locator('tr', { hasText: 'Rp 900.000.000' }).waitFor({ state: 'detached' });
  });
}

step('delivery plans: rejects an overlap, needs a delivery day, replaces a plan, edits it', async () => {
  await closeToasts();
  await page.locator('#topbar').getByRole('link', { name: 'Jadwal Kirim', exact: true }).click();
  await page.getByRole('heading', { name: 'Jadwal Pengiriman' }).waitFor();
  console.log(`   seeded rows: ${await page.locator('tbody tr').count()}`);
  await shot('14-delivery-plans');
  // the Sunday plan for orders from 22:00
  const sunday = page.locator('tr', { hasText: 'Minggu' }).filter({ hasText: 'mulai jam 22:00' });
  const name = (await sunday.locator('td').first().innerText()).trim();
  await page.getByRole('button', { name: 'Tambah jadwal' }).click();
  await modal().getByLabel('Nama').fill('Minggu malam');
  await modal().getByLabel('Untuk pesanan hari').selectOption({ label: 'Minggu' });
  await modal().getByLabel('Pesanan masuk dari pukul').fill('22:00');
  await modal().getByLabel('Sampai pukul').first().fill('23:59');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Pilih minimal satu hari pengantaran.' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Antar besok').check();
  await modal().locator('[data-when="next_day"]').getByLabel('Antar dari pukul').fill('08:00');
  await modal().locator('[data-when="next_day"]').getByLabel('Sampai pukul').fill('12:00');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert').waitFor();
  console.log(`   overlap: ${(await modal().locator('.alert').innerText()).trim()}`);
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
  await sunday.getByRole('button', { name: /^Hapus / }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Jadwal dihapus.');
  await page.locator('tr', { hasText: 'Minggu' }).filter({ hasText: 'mulai jam 22:00' }).waitFor({ state: 'detached' });
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah jadwal' }).click();
  await modal().getByLabel('Nama').fill('Minggu malam');
  await modal().getByLabel('Untuk pesanan hari').selectOption({ label: 'Minggu' });
  await modal().getByLabel('Pesanan masuk dari pukul').fill('22:00');
  await modal().getByLabel('Sampai pukul').first().fill('23:59');
  await modal().getByLabel('Pilihan jam antar tiap').fill('120');
  await modal().getByLabel('Antar besok').check();
  await modal().locator('[data-when="next_day"]').getByLabel('Antar dari pukul').fill('08:00');
  await modal().locator('[data-when="next_day"]').getByLabel('Sampai pukul').fill('12:00');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Jadwal ditambahkan.');
  const row = page.locator('tr', { hasText: 'Minggu malam' });
  await row.waitFor();
  console.log(`   row: ${(await row.innerText()).replace(/\s+/g, ' ')} (replaced "${name}")`);
  if (!(await row.innerText()).includes('Besok: 08.00 – 12.00')) throw new Error('delivery window not shown');
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Minggu malam' }).click();
  await modal().getByLabel('Pilihan jam antar tiap').fill('60');
  await modal().getByLabel('Antar lusa').check();
  await modal().locator('[data-when="next_two_day"]').getByLabel('Antar dari pukul').fill('09:00');
  await modal().locator('[data-when="next_two_day"]').getByLabel('Sampai pukul').fill('11:00');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Jadwal diperbarui.');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Minggu malam'))?.textContent.includes('tiap 60 menit'), null, { timeout: 5000 }).catch(() => {});
  const edited = await page.locator('tr', { hasText: 'Minggu malam' }).innerText();
  if (!edited.includes('tiap 60 menit') || !edited.includes('Lusa: 09.00 – 11.00')) throw new Error(`edit not shown: ${edited.replace(/\s+/g, ' ')}`);
});

step('recipes API: upload, then create and replace with the filename', async () => {
  const r = await page.evaluate(async (photoB64) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body, type = 'application/json') => {
      const res = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': type }, body });
      return { status: res.status, json: await res.json().catch(() => null) };
    };
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const upload = async (table) => (await call('POST', `/v1/seller/photos/${table}`, png, 'image/png')).json?.data?.filename;
    const def = (await call('GET', '/v1/seller/setting')).json?.data?.recipe_default_photo;
    const base = { name: 'Sayur Asem', description: 'Segar', instagram_link: 'https://instagram.com/p/x', facebook_link: 'https://facebook.com/x' };
    const out = { defaultPhoto: def };
    out.noPhoto = (await call('POST', '/v1/seller/recipes', JSON.stringify(base))).status;
    out.otherTablesPhoto = (await call('POST', '/v1/seller/recipes', JSON.stringify({ ...base, photo: await upload('banners') }))).status;
    const f1 = await upload('recipes');
    const created = await call('POST', '/v1/seller/recipes', JSON.stringify({ ...base, photo: f1 }));
    out.create = [created.status, created.json?.data?.photo === f1];
    const id = created.json?.data?.id;
    out.oldPhotoEndpoint = (await call('PUT', `/v1/seller/recipes/${id}/photo`, png, 'image/png')).status;
    const f2 = await upload('recipes');
    const replaced = await call('PUT', `/v1/seller/recipes/${id}`, JSON.stringify({ ...base, photo: f2 }));
    out.replace = [replaced.status, replaced.json?.data?.photo === f2];
    out.backToReplaced = (await call('PUT', `/v1/seller/recipes/${id}`, JSON.stringify({ ...base, photo: f1 }))).status;
    const toDefault = await call('PUT', `/v1/seller/recipes/${id}`, JSON.stringify({ ...base, photo: def }));
    out.toDefault = [toDefault.status, toDefault.json?.data?.photo === def];
    out.f1 = f1; out.f2 = f2;
    out.multipart = (await call('PUT', `/v1/seller/recipes/${id}`, (() => { const f = new FormData(); f.set('name', 'x'); return f; })(), undefined)).status;
    return out;
  }, readPhoto(PHOTO).toString('base64'));
  console.log(`   recipes: ${JSON.stringify(r)}`);
  const { execFileSync: run } = await import('node:child_process');
  const states = run('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT filename, record_status, table_id IS NOT NULL FROM photos WHERE filename IN ('${r.f1}', '${r.f2}') ORDER BY created_at`]).toString().trim().replace(/\n/g, ' ; ');
  console.log(`   photo records: ${states}`);
  const want = { noPhoto: 400, otherTablesPhoto: 422, oldPhotoEndpoint: 404, backToReplaced: 422, multipart: 400 };
  for (const [k, v] of Object.entries(want)) if (r[k] !== v) throw new Error(`${k}: ${r[k]} (want ${v})`);
  for (const k of ['create', 'replace', 'toDefault']) if (JSON.stringify(r[k]) !== '[200,true]' && JSON.stringify(r[k]) !== '[201,true]') throw new Error(`${k}: ${JSON.stringify(r[k])}`);
  if (states !== `${r.f1}|1|t ; ${r.f2}|1|t`) throw new Error(`photo records: ${states}`);
});

step('notifications API: drafts, photo, send', async () => {
  const result = await page.evaluate(async (photoB64) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const api = 'http://localhost:19000';
    const call = async (method, path, body, type = 'application/json', auth = true) => {
      const headers = { 'Content-Type': type };
      if (auth) headers.Authorization = `Bearer ${token}`;
      const r = await fetch(api + path, { method, headers, body });
      return { status: r.status, json: r.status === 204 ? null : await r.json().catch(() => null) };
    };
    const out = {};
    const signUp = await call('POST', '/v1/buyer/users', JSON.stringify({ name: 'Rina Pembeli', username: 'rina', mobile_phone: '081299990001', password: btoa('rahasia123') }), 'application/json', false);
    out.signUp = signUp.status;
    const buyerId = signUp.json?.data?.id ?? signUp.json?.data?.user?.id;
    const base = '/v1/seller/notifications';
    const body = (subject) => JSON.stringify({ user_id: buyerId, subject, body: 'Ada diskon sayur hari ini' });
    out.noRecipient = (await call('POST', base, JSON.stringify({ subject: 'x' }))).status;
    out.sellerRecipient = (await call('POST', base, JSON.stringify({ user_id: JSON.parse(localStorage.getItem('laukpauk.seller.session')).user.id, subject: 'x' }))).status;
    out.multipart = (await call('POST', base, (() => { const f = new FormData(); f.set('subject', 'x'); return f; })(), undefined)).status;
    const draft = await call('POST', base, body('Promo pagi'));
    out.create = draft.status;
    out.draftQueued = draft.json?.data?.queued_at;
    out.recipient = draft.json?.data?.recipient?.name;
    const id = draft.json?.data?.id;
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const upload = await call('POST', '/v1/seller/photos/notifications', png, 'image/png');
    const withPhoto = (subject, photo) => JSON.stringify({ user_id: buyerId, subject, body: 'Ada diskon sayur hari ini', photo });
    const photo = await call('PUT', `${base}/${id}`, withPhoto('Promo pagi', upload.json?.data?.filename));
    out.photo = photo.status;
    out.photoName = photo.json?.data?.photo;
    out.edit = (await call('PUT', `${base}/${id}`, withPhoto('Promo pagi ini', out.photoName))).status;
    const drafts = await call('GET', `${base}/outbox?status=draft`);
    out.draftsListed = drafts.json?.data?.rows?.map((n) => n.subject);
    const sent = await call('PUT', `${base}/${id}/send`);
    out.send = sent.status;
    out.queued = Boolean(sent.json?.data?.queued_at);
    out.editAfterSend = (await call('PUT', `${base}/${id}`, body('late'))).status;
    out.sendAgain = (await call('PUT', `${base}/${id}/send`)).status;
    out.deleteSent = (await call('DELETE', `${base}/${id}`)).status;
    out.queuedListed = (await call('GET', `${base}/outbox?status=queued`)).json?.data?.rows?.map((n) => n.subject);
    const otherUpload = await call('POST', '/v1/seller/photos/notifications', png, 'image/png');
    const other = await call('POST', base, withPhoto('Hapus saya', otherUpload.json?.data?.filename));
    out.otherPhoto = other.json?.data?.photo === otherUpload.json?.data?.filename;
    out.otherPhotoName = other.json?.data?.photo;
    out.deleteDraft = (await call('DELETE', `${base}/${other.json?.data?.id}`)).status;
    out.deletedShow = (await call('GET', `${base}/${other.json?.data?.id}`)).status;
    out.inbox = (await call('GET', base)).status;
    out.buyerId = buyerId;
    return out;
  }, readPhoto(PHOTO).toString('base64'));
  console.log(`   notifications: ${JSON.stringify(result)}`);
  const expect = { signUp: 201, noRecipient: 400, sellerRecipient: 422, multipart: 400, create: 201, draftQueued: null, recipient: 'Rina Pembeli', photo: 200, edit: 200, send: 200, queued: true, editAfterSend: 409, sendAgain: 409, deleteSent: 409, deleteDraft: 204, deletedShow: 404, inbox: 200 };
  for (const [k, v] of Object.entries(expect)) if (result[k] !== v) throw new Error(`${k}: ${result[k]} (want ${v})`);
  if (!result.otherPhoto) throw new Error('a new draft did not take its photo');
  const { execFileSync: run } = await import('node:child_process');
  const deletedDraftPhoto = run('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT record_status FROM photos WHERE filename = '${result.otherPhotoName}'`]).toString().trim();
  console.log(`   deleted draft's photo record_status: ${deletedDraftPhoto}`);
  if (deletedDraftPhoto !== '1') throw new Error('deleting a draft left its photo active');
  if (JSON.stringify(result.draftsListed) !== '["Promo pagi ini"]') throw new Error(`drafts: ${result.draftsListed}`);
  if (!result.queuedListed?.includes('Promo pagi ini')) throw new Error(`queued: ${result.queuedListed}`);
});

const nav = async (name) => {
  await closeToasts();
  await page.locator('#topbar').getByRole('link', { name, exact: true }).click();
};

step('users: deactivates and reactivates a buyer', async () => {
  await nav('Pengguna');
  await page.getByRole('heading', { name: 'Pengguna' }).waitFor();
  const row = page.locator('tr', { hasText: 'Rina Pembeli' });
  await row.waitFor();
  await row.getByRole('button', { name: 'Nonaktifkan Rina Pembeli' }).click();
  await modal().getByRole('button', { name: 'Nonaktifkan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Alasan wajib diisi.' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Alasan').fill('Pesanan fiktif');
  await modal().getByRole('button', { name: 'Nonaktifkan' }).click();
  await toast('Pengguna dinonaktifkan.');
  await page.locator('tr', { hasText: 'Rina Pembeli' }).locator('.badge', { hasText: 'Nonaktif' }).waitFor();
  const signIn = await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'rina', password: Buffer.from('rahasia123').toString('base64') });
  console.log(`   deactivated buyer sign-in: ${signIn.status}`);
  if (signIn.status < 300) throw new Error('a deactivated buyer could sign in');
  await shot('20-users-buyers');
  await closeToasts();
  await page.locator('tr', { hasText: 'Rina Pembeli' }).getByRole('button', { name: 'Aktifkan Rina Pembeli' }).click();
  await modal().getByRole('button', { name: 'Aktifkan' }).click();
  await toast('Pengguna diaktifkan.');
  await page.locator('tr', { hasText: 'Rina Pembeli' }).locator('.badge', { hasText: 'Aktif' }).waitFor();
  const again = await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'rina', password: Buffer.from('rahasia123').toString('base64') });
  if (again.status >= 300) throw new Error(`reactivated buyer can't sign in: ${again.status}`);
}, { needs: ["validates a category name", "notifications API: drafts, photo, send"] });

step('users: an owner adds, edits and deactivates a staff seller', async () => {
  await closeToasts();
  await page.getByRole('link', { name: 'Penjual', exact: true }).click();
  await page.getByRole('button', { name: 'Tambah penjual' }).click();
  await modal().getByLabel('Nama').fill('Sari Staf');
  await modal().getByLabel('Username').fill('bigben');
  await modal().getByLabel('Nomor HP').fill('081299990002');
  await modal().getByLabel('Kata sandi', { exact: true }).fill('rahasia123');
  await modal().getByLabel('Ulangi kata sandi').fill('rahasia124');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Kata sandi tidak sama.' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Ulangi kata sandi').fill('rahasia123');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'username: already exists' }).waitFor();
  await modal().getByLabel('Username').fill('sari');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Penjual ditambahkan.');
  await page.locator('tr', { hasText: 'Sari Staf' }).locator('td', { hasText: 'Staf' }).first().waitFor();
  const signIn = await apiAs(null, 'POST', '/v1/seller/users/sign_in', { login: 'sari', password: Buffer.from('rahasia123').toString('base64') });
  if (signIn.status >= 300) throw new Error(`new seller can't sign in: ${signIn.status}`);
  const staffToken = signIn.json.data.id_token;
  // a new staff member confirms their mobile phone before anything else
  const unconfirmed = await apiAs(staffToken, 'GET', '/v1/seller/products');
  const meUnconfirmed = await apiAs(staffToken, 'GET', '/v1/seller/users/me');
  console.log(`   unconfirmed staff: products ${unconfirmed.status} ${unconfirmed.json?.message}, me ${meUnconfirmed.status}`);
  if (unconfirmed.status !== 403 || unconfirmed.json?.message !== 'mobile phone not confirmed' || meUnconfirmed.status !== 200) throw new Error('an unconfirmed staff member is not held to confirming');
  const confirmation = (await apiAs(staffToken, 'POST', '/v1/seller/users/mobile_phone/confirmation')).json.data;
  await whatsappSays('+6281299990002', whatsappText(confirmation.whatsapp));
  const confirmed = await apiAs(staffToken, 'POST', '/v1/seller/users/mobile_phone/confirm', { challenge: confirmation.challenge });
  if (confirmed.status !== 200 || !confirmed.json.data?.mobile_phone_confirmed_at) throw new Error(`staff confirmation: ${confirmed.status} ${confirmed.json?.message}`);
  const staffAdds = await apiAs(staffToken, 'POST', '/v1/seller/users', { name: 'X', username: 'x', mobile_phone: '081299990003', user_level: 'staff', password: Buffer.from('rahasia123').toString('base64') });
  console.log(`   staff adding a seller: ${staffAdds.status} ${staffAdds.json?.message}`);
  if (staffAdds.status !== 403 || staffAdds.json?.message !== 'access denied') throw new Error(`staff could add a seller: ${staffAdds.status}`);
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Sari Staf' }).click();
  await modal().getByLabel('Nama').fill('Sari Kasir');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Penjual diperbarui.');
  await page.locator('tr', { hasText: 'Sari Kasir' }).waitFor();
  await closeToasts();
  await page.getByRole('button', { name: 'Ganti kata sandi Sari Kasir' }).click();
  await modal().getByLabel('Kata sandi baru', { exact: true }).fill('baru12345');
  await modal().getByLabel('Ulangi kata sandi').fill('baru12345');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kata sandi diganti.');
  const newPassword = await apiAs(null, 'POST', '/v1/seller/users/sign_in', { login: 'sari', password: Buffer.from('baru12345').toString('base64') });
  if (newPassword.status >= 300) throw new Error(`new password doesn't work: ${newPassword.status}`);
  const token2 = newPassword.json.data.id_token;
  // the second password sign-in moved the first one to last_sign_in_* and counted both
  {
    const { execFileSync: run } = await import('node:child_process');
    const info = run('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT sign_in_count, last_sign_in_at IS NOT NULL AND last_sign_in_at < current_sign_in_at, current_sign_in_ip IS NOT NULL AND last_sign_in_ip = current_sign_in_ip, failed_attempts, locked_at IS NULL FROM users WHERE username = 'sari'`]).toString().trim();
    console.log(`   sari's sign-in info: ${info}`);
    if (info !== '2|t|t|0|t') throw new Error(`sign-in info: ${info}`);
    const user = newPassword.json.data.user;
    if (user.sign_in_count !== 2 || !user.last_sign_in_at) throw new Error(`sign-in response user: ${user.sign_in_count} ${user.last_sign_in_at}`);
  }
  await shot('21-users-sellers');
  await closeToasts();
  await page.getByRole('button', { name: 'Nonaktifkan Sari Kasir' }).click();
  await modal().getByLabel('Alasan').fill('Berhenti bekerja');
  await modal().getByRole('button', { name: 'Nonaktifkan' }).click();
  await toast('Pengguna dinonaktifkan.');
  const me = await apiAs(token2, 'GET', '/v1/seller/users/me');
  console.log(`   deactivated seller's token: ${me.status}`);
  if (me.status !== 401) throw new Error(`a deactivated seller's token still works: ${me.status}`);
  if (await page.getByRole('button', { name: /^Nonaktifkan Ben/ }).count()) throw new Error('the signed-in owner can deactivate themselves');
}, { needs: ["photo entity: remaining checks (API)", "validates a category name", "search misses become synonyms in the seller app", "users: deactivates and reactivates a buyer"] });

step('changes the signed-in seller\'s own password and signs in again', async () => {
  await closeToasts();
  const oldToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  await page.locator('#changePassword').click();
  await modal().getByLabel('Kata sandi sekarang').fill('wrong-password');
  await modal().getByLabel('Kata sandi baru', { exact: true }).fill('ganti12345');
  await modal().getByLabel('Ulangi kata sandi').fill('ganti12345');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'Kata sandi sekarang salah.' }).waitFor();
  await modal().getByLabel('Kata sandi sekarang').fill(PASSWORD);
  await modal().getByLabel('Kata sandi baru', { exact: true }).fill(PASSWORD);
  await modal().getByLabel('Ulangi kata sandi').fill(PASSWORD);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'Kata sandi baru harus berbeda' }).waitFor();
  await shot('21b-own-password-reuse');
  await modal().getByLabel('Kata sandi baru', { exact: true }).fill('ganti12345');
  await modal().getByLabel('Ulangi kata sandi').fill('ganti12345');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await page.waitForURL(/#\/login/);
  await toast('Silakan masuk lagi dengan kata sandi baru.');
  await shot('21c-own-password-signed-out');
  if (await page.evaluate(() => localStorage.getItem('laukpauk.seller.session'))) throw new Error('the session was kept');
  const me = await apiAs(oldToken, 'GET', '/v1/seller/users/me');
  if (me.status !== 401) throw new Error(`the old JWT still works: ${me.status}`);
  const old = await apiAs(null, 'POST', '/v1/seller/users/sign_in', { login: LOGIN, password: Buffer.from(PASSWORD).toString('base64') });
  if (old.status < 300) throw new Error('the old password still works');
  await page.locator('#login').fill(LOGIN);
  await page.locator('#password').fill('ganti12345');
  await page.getByRole('button', { name: /Masuk/ }).click();
  await page.locator('#topbar').waitFor({ state: 'visible' });
  const token = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const back = await apiAs(token, 'PUT', '/v1/seller/users/password', { current_password: Buffer.from('ganti12345').toString('base64'), new_password: Buffer.from(PASSWORD).toString('base64') });
  if (back.status !== 204) throw new Error(`restoring the password: ${back.status}`);
  await page.reload();
  await page.waitForURL(/#\/login/);
  await page.locator('#login').fill(LOGIN);
  await page.locator('#password').fill(PASSWORD);
  await page.getByRole('button', { name: /Masuk/ }).click();
  await page.locator('#topbar').waitFor({ state: 'visible' });
});

step('recipes: adds a recipe with a photo, ingredients and steps', async () => {
  await catalog('Resep');
  await page.getByRole('heading', { name: 'Resep' }).waitFor();
  await page.getByRole('button', { name: 'Tambah resep' }).click();
  await modal().getByLabel('Nama').fill('Tumis Bayam');
  await modal().getByLabel('Deskripsi').fill('Cepat dan sehat');
  await modal().getByLabel('Tautan Instagram').fill('instagram.com/p/tumis');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'alamat lengkap' }).first().waitFor({ state: 'visible' });
  await modal().getByLabel('Tautan Instagram').fill('https://instagram.com/p/tumis');
  await modal().getByLabel('Tautan Facebook').fill('https://facebook.com/tumis');
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Resep ditambahkan.');
  await page.getByRole('link', { name: 'Tumis Bayam', exact: true }).click();
  await page.getByRole('heading', { name: 'Tumis Bayam' }).waitFor();
  await page.waitForFunction(() => document.querySelector('.card img')?.naturalWidth > 0, null, { timeout: 5000 });
  await page.getByRole('button', { name: 'Tambah bahan' }).click();
  const productSelect = modal().getByLabel('Produk');
  await page.waitForFunction(() => document.querySelectorAll('#itemProduct option').length > 1, null, { timeout: 5000 });
  const productLabel = await productSelect.locator('option').nth(1).innerText();
  await productSelect.selectOption({ index: 1 });
  await page.waitForFunction(() => document.querySelector('#itemVariant option')?.value, null, { timeout: 5000 });
  await modal().getByLabel('Jumlah').fill('2');
  await modal().getByLabel('Catatan').fill('petik daunnya');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Bahan ditambahkan.');
  await page.locator('tr', { hasText: productLabel }).locator('td', { hasText: /^2 / }).waitFor();
  for (const step of ['Tumis bawang putih sampai harum.', 'Masukkan bayam, aduk sebentar.']) {
    await closeToasts();
    await page.getByRole('button', { name: 'Tambah langkah' }).click();
    await modal().getByLabel('Langkah').fill(step);
    await modal().getByRole('button', { name: 'Simpan' }).click();
    await toast('Langkah ditambahkan.');
  }
  await page.locator('.list-group-item', { hasText: 'Masukkan bayam' }).waitFor();
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah langkah 2' }).click();
  await modal().getByLabel('Langkah').fill('Masukkan bayam dan garam, aduk sebentar.');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Langkah diperbarui.');
  await page.locator('.list-group-item', { hasText: 'bayam dan garam' }).waitFor();
  const order = await page.locator('.guide-text').allInnerTexts();
  console.log(`   steps: ${JSON.stringify(order)}`);
  if (!order[0].startsWith('Tumis bawang')) throw new Error('steps out of order');
  await shot('22-recipe');
  await closeToasts();
  await page.getByRole('button', { name: `Hapus bahan ${productLabel}` }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Bahan dihapus.');
  await page.getByText('Belum ada bahan.').waitFor();
});

step('notifications: writes a draft with a photo and sends it', async () => {
  await promo('Notifikasi');
  await page.getByRole('heading', { name: 'Notifikasi' }).waitFor();
  await page.getByRole('button', { name: 'Tulis notifikasi' }).click();
  await modal().getByLabel('Judul').fill('Sayur segar datang');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Pilih pembeli.' }).waitFor({ state: 'visible' });
  await modal().getByPlaceholder('Cari nama, username, atau nomor HP').fill('rina');
  await page.waitForFunction(() => document.querySelector('#buyerSelect')?.value, null, { timeout: 5000 });
  await modal().getByLabel('Isi').fill('Bayam dan kangkung baru dipetik pagi ini.');
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Notifikasi ditambahkan.');
  const row = page.locator('tr', { hasText: 'Sayur segar datang' });
  await row.locator('.badge', { hasText: 'Draf' }).waitFor();
  if (!(await row.innerText()).includes('Rina Pembeli')) throw new Error('recipient not shown');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('Sayur segar datang'))?.querySelector('img')?.naturalWidth > 0, null, { timeout: 5000 });
  await shot('23-notifications');
  await closeToasts();
  await row.getByRole('button', { name: 'Kirim Sayur segar datang' }).click();
  await modal().getByRole('button', { name: 'Kirim' }).click();
  await toast('Notifikasi dikirim.');
  await page.locator('tr', { hasText: 'Sayur segar datang' }).waitFor({ state: 'detached' });
  await page.getByRole('link', { name: 'Sudah dikirim' }).click();
  const sent = page.locator('tr', { hasText: 'Sayur segar datang' });
  await sent.waitFor();
  console.log(`   sent row: ${(await sent.innerText()).replace(/\s+/g, ' ')}`);
  if (await sent.getByRole('button', { name: /^Ubah / }).count()) throw new Error('a sent notification can still be edited');
}, { needs: ["validates a category name", "search misses become synonyms in the seller app", "ships a transaction", "notifications API: drafts, photo, send"] });

step('points: the history is read-only', async () => {
  await promo('Riwayat poin');
  await page.getByRole('heading', { name: 'Riwayat Poin' }).waitFor();
  await page.getByText('Belum ada poin.').waitFor();
  if (await page.getByRole('button', { name: /Tambah|Beri poin/ }).count()) throw new Error('points can still be added');
  const create = await apiAs(JSON.parse(await page.evaluate(() => localStorage.getItem('laukpauk.seller.session'))).token,
    'POST', '/v1/seller/points', { point_type: 1, user_id: '00000000-0000-4000-8000-000000000000', amount: 5, description: 'x' });
  console.log(`   POST /v1/seller/points: ${create.status}`);
  if (create.status < 400) throw new Error('the API still accepts points from sellers');
});

step('works on a phone-sized screen', async () => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(APP + '#/transactions');
  await page.getByRole('button', { name: 'Menu' }).click();
  await catalog('Produk');
  await page.getByRole('heading', { name: 'Produk' }).waitFor();
  await page.locator('#mainNav.show').waitFor({ state: 'detached' }).catch(() => {});
  await shot('09-mobile-products');
  await page.setViewportSize({ width: 1280, height: 900 });
});

step('shows not found for unknown pages', async () => {
  await page.goto(APP + '#/nope');
  await page.getByRole('heading', { name: 'Halaman tidak ditemukan' }).waitFor();
});

step('settings: buyer and seller defaults move the right users', async () => {
  const q = (sql) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', sql]).toString().trim();
  const before = q(`SELECT role, photo = (SELECT CASE WHEN u.role = 'buyer' THEN buyer_default_photo ELSE seller_default_photo END FROM setting), count(*) FROM users u GROUP BY 1, 2 ORDER BY 1, 2`).replace(/\n/g, ' ; ');
  console.log(`   before (role|on default|count): ${before}`);
  const res = await page.evaluate(async (photoB64) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body, type = 'application/json') => {
      const r = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': type }, body });
      return { status: r.status, json: await r.json().catch(() => null) };
    };
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const setting = (await call('GET', '/v1/seller/setting')).json?.data;
    const buyer = (await call('POST', '/v1/seller/photos/setting', png, 'image/png')).json?.data?.filename;
    const r1 = await call('POST', '/v1/seller/setting', JSON.stringify({ ...setting, buyer_default_photo: buyer }));
    const s2 = (await call('GET', '/v1/seller/setting')).json?.data;
    const seller = (await call('POST', '/v1/seller/photos/setting', png, 'image/png')).json?.data?.filename;
    const r2 = await call('POST', '/v1/seller/setting', JSON.stringify({ ...s2, seller_default_photo: seller }));
    return { buyer, seller, r1: r1.status, r2: r2.status };
  }, readPhoto(PHOTO).toString('base64'));
  console.log(`   changes: ${JSON.stringify(res)}`);
  const after = q(`SELECT role, photo, count(*) FROM users WHERE photo IN ('${res.buyer}', '${res.seller}') GROUP BY 1, 2 ORDER BY 1`).replace(/\n/g, ' ; ').replaceAll(res.buyer, 'NEW_BUYER').replaceAll(res.seller, 'NEW_SELLER');
  console.log(`   after (role|photo|count): ${after}`);
  if (res.r1 !== 200 || res.r2 !== 200) throw new Error('setting update failed');
  if (/buyer\|NEW_SELLER|seller\|NEW_BUYER/.test(after)) throw new Error(`users moved to the wrong default: ${after}`);
});


step('settings: product default moves variants and recipe items', async () => {
  const q = (sql) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', sql]).toString().trim();
  const old = q(`SELECT product_default_photo FROM setting`);
  q(`WITH p AS (SELECT id FROM products WHERE id IN (SELECT product_id FROM recipe_items) LIMIT 1) UPDATE products SET photo = '${old}' WHERE id IN (SELECT id FROM p)`);
  q(`UPDATE product_variants SET product_photo = '${old}' WHERE product_id IN (SELECT id FROM products WHERE photo = '${old}')`);
  q(`UPDATE recipe_items SET product_photo = '${old}' WHERE product_id IN (SELECT id FROM products WHERE photo = '${old}')`);
  const before = q(`SELECT (SELECT count(*) FROM products WHERE photo = '${old}') || '|' || (SELECT count(*) FROM product_variants WHERE product_photo = '${old}') || '|' || (SELECT count(*) FROM recipe_items WHERE product_photo = '${old}')`);
  const res = await page.evaluate(async (photoB64) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const call = async (method, path, body, type = 'application/json') => {
      const r = await fetch('http://localhost:19000' + path, { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': type }, body });
      return { status: r.status, json: await r.json().catch(() => null) };
    };
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const setting = (await call('GET', '/v1/seller/setting')).json?.data;
    const photo = (await call('POST', '/v1/seller/photos/setting', png, 'image/png')).json?.data?.filename;
    const r = await call('POST', '/v1/seller/setting', JSON.stringify({ ...setting, product_default_photo: photo }));
    return { photo, status: r.status };
  }, readPhoto(PHOTO).toString('base64'));
  const leftOld = q(`SELECT (SELECT count(*) FROM products WHERE photo = '${old}') || '|' || (SELECT count(*) FROM product_variants WHERE product_photo = '${old}') || '|' || (SELECT count(*) FROM recipe_items WHERE product_photo = '${old}')`);
  const onNew = q(`SELECT (SELECT count(*) FROM products WHERE photo = '${res.photo}') || '|' || (SELECT count(*) FROM product_variants WHERE product_photo = '${res.photo}') || '|' || (SELECT count(*) FROM recipe_items WHERE product_photo = '${res.photo}')`);
  console.log(`   products|variants|recipe items on old default before: ${before}, after: ${leftOld}; on new: ${onNew}; status ${res.status}`);
  if (res.status !== 200 || leftOld !== '0|0|0' || onNew !== before || before.startsWith('0|')) throw new Error('product default not fully moved');
}, { needs: ["photo entity: remaining checks (API)", "recipes: adds a recipe with a photo, ingredients and steps"] });

step('photos: a broken JPG gets a 400', async () => {
  const res = await page.evaluate(async () => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const body = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01]);
    const r = await fetch('http://localhost:19000/v1/seller/photos/products', { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/jpeg' }, body });
    return [r.status, (await r.json().catch(() => null))?.message];
  });
  console.log(`   broken jpg: ${JSON.stringify(res)}`);
  const tmps = execFileSync('sh', ['-c', `find "${BACKEND_DIR}/images" -name "*.tmp" | wc -l`]).toString().trim();
  console.log(`   leftover .tmp files: ${tmps}`);
  if (res[0] !== 400 || res[1] !== "photo: invalid JPG/PNG/WEBP file") throw new Error(`broken jpg: ${res}`);
});

step('loads no assets from outside', async () => {
  await page.reload();
  await page.waitForLoadState('networkidle');
  const res = await page.evaluate(() => {
    // files only: the Firebase API calls push makes (fetch) are not assets
    const entries = performance.getEntriesByType('resource').filter((e) => !['fetch', 'xmlhttprequest', 'beacon'].includes(e.initiatorType)).map((e) => e.name);
    const external = entries.filter((u) => !/^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?\//.test(u));
    const fonts = [...document.fonts].filter((f) => f.status === 'loaded').map((f) => f.family);
    const icon = document.querySelector('.fa-solid, .fas, [class*="fa-"]');
    return { total: entries.length, external, fonts: [...new Set(fonts)], iconFont: icon ? getComputedStyle(icon, '::before').fontFamily : null, bootstrap: typeof window.bootstrap };
  });
  console.log(`   assets: ${JSON.stringify(res)}`);
  if (res.external.length || res.bootstrap !== 'object' || !res.fonts.some((f) => /Font Awesome/.test(f))) throw new Error('external assets or missing vendor files');
});

step('push: registers the service worker and sends the FID', async () => {
  await page.reload();
  // the app asks Firebase (a real Google service) for the installation id, then saves it as a push target
  const sellerTargets = () => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT count(*) FROM notification_targets t JOIN users u ON u.id = t.user_id WHERE u.role = 'seller'`]).toString().trim();
  await until(() => sellerTargets() !== '0', null, { deadline: 30000, every: 1000 });
  const res = await page.evaluate(async () => {
    const regs = await navigator.serviceWorker.getRegistrations();
    return { permission: Notification.permission, workers: regs.map((r) => (r.active || r.installing || r.waiting)?.scriptURL?.split('?')[0]), fid: localStorage.getItem('laukpauk.seller.fid') };
  });
  const targets = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT u.role, count(*) FROM notification_targets t JOIN users u ON u.id = t.user_id GROUP BY 1`]).toString().trim().replace(/\n/g, ' ; ');
  console.log(`   push: ${JSON.stringify(res)}; targets: ${targets}; logs: ${JSON.stringify(pushLogs.slice(-3))}`);
  if (!/seller\|[1-9]/.test(targets)) throw new Error('FID from getId not saved');
  if (!res.workers.some((u) => u?.endsWith('/firebase-messaging-sw.js'))) throw new Error('service worker not registered');
  const session = await page.evaluate(() => localStorage.getItem('laukpauk.seller.session'));
  const base = new URL(page.url()).origin + '/';
  const persistent = await chromium.launchPersistentContext('/tmp/pw-push-profile', { channel: 'chromium', permissions: ['notifications'] });
  watch(persistent);
  const logs = [];
  try {
    const p2 = await persistent.newPage();
    p2.on('console', (m) => logs.push(m.type() + ': ' + m.text()));
    p2.on('requestfailed', (r) => logs.push('failed ' + r.url().slice(0, 100)));
    p2.on('response', (r) => { if (/googleapis|firebase|fcm/.test(r.url()) || r.status() >= 400) logs.push(r.status() + ' ' + r.url().slice(0, 100)); });
    await p2.goto(base);
    await p2.evaluate((v) => localStorage.setItem('laukpauk.seller.session', v), session);
    await p2.goto(base + '#/transactions');
    await p2.reload();
    const posted = [];
    p2.on('request', (r) => { if (r.url().endsWith('/v1/seller/notification_targets') && r.method() === 'POST') posted.push(JSON.parse(r.postData() || '{}').fid); });
    for (let i = 0; i < 30 && !logs.some((l) => /fcmregistrations/.test(l)); i++) await p2.waitForTimeout(1000);
    await p2.waitForTimeout(3000);
    const fid = posted[0] ?? null;
    console.log(`   posted FIDs: ${JSON.stringify(posted)}`);
    const dbg = await p2.evaluate(async (vapid) => {
      const out = { permission: Notification.permission };
      const regs = await navigator.serviceWorker.getRegistrations();
      out.workers = regs.map((r) => [(r.active || r.installing || r.waiting)?.scriptURL?.split('?')[0], r.active ? 'active' : r.installing ? 'installing' : 'waiting']);
      const reg = regs[0];
      if (reg) {
        out.sub = !!(await reg.pushManager.getSubscription());
        const key = Uint8Array.from(atob(vapid.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0));
        out.subscribe = await Promise.race([
          reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key }).then((x) => 'ok ' + x.endpoint.slice(0, 40), (e) => 'err ' + e.name + ': ' + e.message),
          new Promise((r) => setTimeout(() => r('timeout'), 10000)),
        ]);
      }
      try {
        const dbs = await indexedDB.databases(); out.idb = dbs.map((d) => d.name);
      } catch (e) { out.idb = String(e); }
      return out;
    }, 'BMNjy4x4XOVtSplXSxg4Xq8ZAlc-6pTZRI-tAMDcYn5in5jrOd5yAEuOMn6I92QEDsrZYicsXNklWjwAFjl5CLk');
    console.log(`   debug: ${JSON.stringify(dbg)}`);
    const rows = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT u.role || '|' || (t.firebase_installation_id = '${fid}') FROM notification_targets t JOIN users u ON u.id = t.user_id`]).toString().trim().replace(/\n/g, ' ; ');
    console.log(`   persistent profile: fid=${fid}; targets: ${rows}; logs: ${JSON.stringify(logs.slice(-12))}`);
    // FCM's own registration is Google's side (it can be slow there): logged, not required
    if (!logs.some((l) => /200 .*fcmregistrations/.test(l))) console.log('   note: no FCM registration answer seen');
    if (!fid || posted.some((f) => f !== fid) || !rows.includes('seller|t')) throw new Error('FID not saved');
    const deleted = [];
    p2.on('response', (r) => { if (r.request().method() === 'DELETE') deleted.push(r.status() + ' ' + r.url().split('/').pop()); });
    await p2.locator('#signOut').click();
    await p2.waitForURL(/#\/login/);
    const left = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT count(*) FROM notification_targets WHERE firebase_installation_id = '${fid}'`]).toString().trim();
    console.log(`   sign-out: deleted ${JSON.stringify(deleted)}; targets left for the FID: ${left}`);
    if (left !== '0' || !deleted.some((d) => d.startsWith('204 ') && d.endsWith(fid))) throw new Error('target not removed on sign-out');
    const oldToken = JSON.parse(session).token;
    const me = await p2.evaluate(async (t) => (await fetch('http://localhost:19000/v1/seller/users/me', { headers: { Authorization: `Bearer ${t}` } })).status, oldToken);
    console.log(`   after sign-out: GET /v1/seller/users/me with the old JWT -> ${me}`);
    if (!deleted.includes('204 sign_out') || deleted.indexOf('204 sign_out') < deleted.findIndex((d) => d.endsWith(fid)) || me !== 401) throw new Error('JWT not deleted on sign-out');
  } finally {
    await persistent.close();
  }
});


step('account locking after too many failed sign-ins', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => { try { return run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q], { stdio: ['ignore', 'pipe', 'pipe'] }).toString().trim(); } catch (e) { return 'SQL ERROR ' + String(e.stderr ?? e.message).slice(0, 200); } };
  const api = async (method, path, body, token) => {
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers.Authorization = `Bearer ${token}`;
    const r = await fetch('http://localhost:19000' + path, { method, headers, body: body && JSON.stringify(body) });
    const text = await r.text();
    let json = null; try { json = JSON.parse(text); } catch {}
    return { status: r.status, message: json?.message ?? ('UNPARSED ' + text.length + ' ' + text.slice(-260)), json };
  };
  const b64 = (s) => Buffer.from(s).toString('base64');
  const ownerIn = await api('POST', '/v1/seller/users/sign_in', { login: LOGIN, password: b64(PASSWORD) });
  console.log(`   ownerSignIn: ${ownerIn.status} ${ownerIn.message}`);
  const owner = ownerIn.json?.data?.id_token;
  const out = {};
  const staffId = sql(`SELECT id FROM users WHERE username = 'sari'`);
  out.reactivateSari = (await api('PUT', `/v1/seller/users/${staffId}/activate`, null, owner)).status;
  out.sellerAttempts = [];
  for (let i = 1; i <= 6; i++) {
    const r = await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('salah-' + i) });
    out.sellerAttempts.push(`${i}: ${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`);
  }
  out.sellerRow = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'sari'`);
  out.sellerMessages = sql(`SELECT string_agg(message_type, ',') FROM messages WHERE user_id = '${staffId}'`);
  const right = await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerRightWhileLocked = `${right.status} ${right.message}`;
  const activate = await api('PUT', `/v1/seller/users/${staffId}/activate`, null, owner);
  out.ownerActivate = `${activate.status} ${activate.message}`;
  const afterActivate = await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerAfterActivate = `${afterActivate.status} ${afterActivate.message}`;

  const signUp = await api('POST', '/v1/buyer/users', { name: 'Kunci Pembeli', username: 'kuncibeli', mobile_phone: '081299990078', password: b64('rahasia123') });
  out.buyerSignUp = `${signUp.status} ${signUp.message} -> ${sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli')`)} messages`;
  const buyerIn = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.buyerSignIn = `${buyerIn.status} ${buyerIn.message}`;
  const sellerViaBuyer = await api('POST', '/v1/buyer/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerViaBuyerEndpoint = `${sellerViaBuyer.status} ${sellerViaBuyer.message}`;
  out.buyerAttempts = [];
  for (let i = 1; i <= 6; i++) {
    const r = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('salah-' + i) });
    out.buyerAttempts.push(`${i}: ${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`);
  }
  out.buyerRow = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const buyerRight = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.buyerRightWhileLocked = `${buyerRight.status} ${buyerRight.message}`;
  sql(`UPDATE users SET locked_at = 1 WHERE username = 'kuncibeli'`);
  out.expiredLockWrongPasswords = [];
  for (let i = 7; i <= 14; i++) {
    const r = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('salah-' + i) });
    out.expiredLockWrongPasswords.push(`${i}: ${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`);
  }
  out.afterExpiredWrong = sql(`SELECT failed_attempts, locked_at > 1 FROM users WHERE username = 'kuncibeli'`);
  out.warningsAfterExpiry = sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'account_locked'`);
  sql(`UPDATE users SET locked_at = 1 WHERE username = 'kuncibeli'`);
  const expiredRight = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.expiredLockRightPassword = `${expiredRight.status} ${expiredRight.message}${expiredRight.json?.data?.id_token ? ' [GOT A JWT]' : ''}`;
  out.afterExpiredRight = sql(`SELECT failed_attempts, locked_at IS NULL FROM users WHERE username = 'kuncibeli'`);
  for (let i = 1; i <= 4; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('serial-' + i) });
  out.beforeBurst = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const burst = await Promise.all(Array.from({ length: 16 }, (_, i) => api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64(i % 4 === 3 ? 'rahasia123' : 'burst-' + i) })));
  const tally = {};
  for (const r of burst) { const k = `${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`; tally[k] = (tally[k] ?? 0) + 1; }
  out.burstResults = Object.entries(tally).map(([k, n]) => `${n}x ${k}`);
  out.afterBurst = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const lockedList = await api('GET', '/v1/seller/users?status=locked&role=buyer', null, owner);
  out.lockedFilter = `${lockedList.status} ${(lockedList.json?.data?.rows ?? []).map((u) => u.username).join(',')}`;
  // the lock warning goes out with its template; WhatsApp is unreachable here, so it ends failed, not retried
  const warningId = sql(`SELECT id FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'account_locked' ORDER BY created_at DESC LIMIT 1`);
  await until(() => sql(`SELECT coalesce(delivery_status, '') FROM messages WHERE id = '${warningId}'`) !== '', 'the lock warning was not sent');
  out.warningFailed = sql(`SELECT delivery_status, provider_message_id IS NULL, sent_at IS NULL FROM messages WHERE id = '${warningId}'`);
  // webhook statuses only move forward: delivered then a late sent stays delivered, failed always applies
  const { createHmac } = await import('node:crypto');
  sql(`UPDATE messages SET delivery_status = 'accepted', provider_message_id = 'wamid.E2E' WHERE id = '${warningId}'`);
  const hook = async (status, secret = 'x') => {
    const body = JSON.stringify({ object: 'whatsapp_business_account', entry: [{ id: '1', changes: [{ field: 'messages', value: { messaging_product: 'whatsapp', statuses: [{ id: 'wamid.E2E', status, timestamp: '1', recipient_id: '6281' }] } }] }] });
    const r = await fetch('http://localhost:19000/whatsapp/v1/webhook', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Hub-Signature-256': 'sha256=' + createHmac('sha256', secret).update(body).digest('hex') }, body });
    return `${r.status}:` + sql(`SELECT delivery_status FROM messages WHERE id = '${warningId}'`);
  };
  out.webhookStatuses = [await hook('delivered'), await hook('sent'), await hook('read', 'wrong-secret'), await hook('read'), await hook('failed'), await hook('delivered')].join(' ');
  const buyerId = sql(`SELECT id FROM users WHERE username = 'kuncibeli'`);
  const ownerUnlocksBuyer = await api('PUT', `/v1/seller/users/${buyerId}/activate`, null, owner);
  out.ownerActivatesLockedBuyer = `${ownerUnlocksBuyer.status} ${ownerUnlocksBuyer.message}`;
  const activateAgain = await api('PUT', `/v1/seller/users/${buyerId}/activate`, null, owner);
  out.activateUnlockedBuyer = `${activateAgain.status} ${activateAgain.message}`;
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${Array.isArray(v) ? '\n      ' + v.join('\n      ') : v}`);
});

step('codes sent from the account\'s WhatsApp', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => { try { return run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q], { stdio: ['ignore', 'pipe', 'pipe'] }).toString().trim(); } catch (e) { return 'SQL ERROR ' + String(e.stderr ?? e.message).slice(0, 200); } };
  const api = async (method, path, body, token) => {
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers.Authorization = `Bearer ${token}`;
    const r = await fetch('http://localhost:19000' + path, { method, headers, body: body && JSON.stringify(body) });
    const text = await r.text();
    let json = null; try { json = JSON.parse(text); } catch {}
    return { status: r.status, message: json?.message ?? ('UNPARSED ' + text.length + ' ' + text.slice(-260)), json, data: json?.data };
  };
  const b64 = (s) => Buffer.from(s).toString('base64');
  const said = (r) => `${r.status} ${r.message}${r.data?.id_token ? ' +jwt' : ''}`;
  const phone = (name) => sql(`SELECT mobile_phone FROM users WHERE username = '${name}'`);
  const openEvents = openEventStream;
  const row = (name) => sql(`SELECT coalesce(otp_purpose, '-'), otp_secret IS NOT NULL, otp_challenge IS NOT NULL, otp_confirmed_at IS NOT NULL FROM users WHERE username = '${name}'`);
  const out = {};
  const buyerPhone = phone('kuncibeli');
  const sariPhone = phone('sari');

  // mobile phone confirmation of a signed-in buyer
  sql(`UPDATE users SET mobile_phone_confirmed_at = NULL WHERE username = 'kuncibeli'`);
  const buyer = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).data?.id_token;
  const confirmation = await api('POST', '/v1/buyer/users/mobile_phone/confirmation', null, buyer);
  const c = confirmation.data;
  out.confirmationRequest = `${said(confirmation)} | code ${/^\d{6}$/.test(c?.code)} | challenge ${c?.challenge?.length} | text ${whatsappText(c?.whatsapp)} | to ${new URL(c?.whatsapp).pathname} | ${row('kuncibeli')}`;
  out.confirmBeforeMessage = said(await api('POST', '/v1/buyer/users/mobile_phone/confirm', { challenge: c.challenge }, buyer));
  out.confirmWrongChallenge = said(await api('POST', '/v1/buyer/users/mobile_phone/confirm', { challenge: 'x' + c.challenge.slice(1) }, buyer));
  out.otherNumberSendsCode = `${await whatsappSays(sariPhone, `Halo Laukpauk, ini kode saya: ${c.code}`)} -> ${row('kuncibeli')}`;
  out.twoCodesInOneMessage = `${await whatsappSays(buyerPhone, `kode ${c.code} atau 123456`)} -> ${row('kuncibeli')}`;
  out.wrongCodeFromOwner = `${await whatsappSays(buyerPhone, `Halo Laukpauk, ini kode saya: ${c.code === '000000' ? '111111' : '000000'}`)} -> ${row('kuncibeli')}`;
  out.badSignature = `${await whatsappSays(buyerPhone, whatsappText(c.whatsapp), 'wrong-secret')} -> ${row('kuncibeli')}`;
  out.rightCodeFromOwner = `${await whatsappSays(buyerPhone, whatsappText(c.whatsapp))} -> ${row('kuncibeli')}`;
  const confirmed = await api('POST', '/v1/buyer/users/mobile_phone/confirm', { challenge: c.challenge }, buyer);
  out.confirmAfterMessage = `${said(confirmed)} | phone confirmed ${!!confirmed.data?.mobile_phone_confirmed_at} | ${row('kuncibeli')}`;
  out.confirmAgain = said(await api('POST', '/v1/buyer/users/mobile_phone/confirm', { challenge: c.challenge }, buyer));
  out.requestWhenConfirmed = said(await api('POST', '/v1/buyer/users/mobile_phone/confirmation', null, buyer));

  // unlock
  for (let i = 1; i <= 5; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('kunci-' + i) });
  out.locked = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const unlockRequest = await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' });
  const u = unlockRequest.data;
  out.unlockRequest = `${said(unlockRequest)} | ${row('kuncibeli')}`;
  out.unlockBeforeMessage = said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: u.challenge }));
  out.unlockStaleChallenge = said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: c.challenge }));
  out.unlockCodeMessage = `${await whatsappSays(buyerPhone, whatsappText(u.whatsapp))} -> ${row('kuncibeli')}`;
  out.signInWhileLockedConfirmed = said(await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') }));
  out.unlockOtherRole = said(await api('POST', '/v1/seller/users/unlock', { login: 'kuncibeli', challenge: u.challenge }));
  out.unlock = `${said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: u.challenge }))} | ${sql(`SELECT failed_attempts, locked_at IS NULL FROM users WHERE username = 'kuncibeli'`)} | ${row('kuncibeli')}`;
  out.unlockAgain = said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: u.challenge }));
  out.signInAfterUnlock = said(await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') }));
  const notLocked = await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' });
  out.unlockRequestNotLocked = `${said(notLocked)} | lookalike ${!!notLocked.data?.challenge} | ${row('kuncibeli')} | poll ${said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: notLocked.data?.challenge }))}`;
  const unknown = await api('POST', '/v1/buyer/users/unlock/request', { login: 'nobody-here' });
  out.unlockRequestUnknown = `${said(unknown)} | lookalike ${!!unknown.data?.challenge} | poll ${said(await api('POST', '/v1/buyer/users/unlock', { login: 'nobody-here', challenge: unknown.data?.challenge }))}`;
  // an expired code doesn't confirm
  for (let i = 1; i <= 5; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('lagi-' + i) });
  const late = (await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' })).data;
  sql(`UPDATE users SET otp_expired_at = otp_expired_at - 11 * 60 * 1000000000::bigint WHERE username = 'kuncibeli'`);
  out.expiredCodeMessage = `${await whatsappSays(buyerPhone, whatsappText(late.whatsapp))} -> ${row('kuncibeli')}`;
  out.expiredPoll = said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: late.challenge }));
  const again = (await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' })).data;
  await whatsappSays(buyerPhone, whatsappText(again.whatsapp));
  out.unlockWithNewCode = said(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: again.challenge }));

  // password reset
  const resetRequest = await api('POST', '/v1/buyer/users/password_reset', { login: 'kuncibeli' });
  const r = resetRequest.data;
  out.resetRequest = `${said(resetRequest)} | ${row('kuncibeli')}`;
  const tokenBefore = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).data?.id_token;
  out.resetShortPassword = said(await api('POST', '/v1/buyer/users/password_reset/confirm', { login: 'kuncibeli', challenge: r.challenge, password: b64('pendek') }));
  out.resetBeforeMessage = said(await api('POST', '/v1/buyer/users/password_reset/confirm', { login: 'kuncibeli', challenge: r.challenge, password: b64('lupa-lagi-123') }));
  out.resetCodeAtSignInPoll = said(await api('POST', '/v1/buyer/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: r.challenge }));
  await whatsappSays(buyerPhone, whatsappText(r.whatsapp));
  out.reset = `${said(await api('POST', '/v1/buyer/users/password_reset/confirm', { login: 'kuncibeli', challenge: r.challenge, password: b64('lupa-lagi-123') }))} | jwts ${sql(`SELECT count(*) FROM json_web_tokens WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli')`)} | ${row('kuncibeli')}`;
  out.oldJwt = (await api('GET', '/v1/buyer/users/me', null, tokenBefore)).status;
  out.oldPassword = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).status;
  out.newPassword = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('lupa-lagi-123') })).status;
  const resetUnknown = await api('POST', '/v1/buyer/users/password_reset', { login: 'nobody-here' });
  out.resetUnknown = `${said(resetUnknown)} | lookalike ${!!resetUnknown.data?.challenge} | poll ${said(await api('POST', '/v1/buyer/users/password_reset/confirm', { login: 'nobody-here', challenge: resetUnknown.data?.challenge, password: b64('apa-saja-123') }))}`;
  // back to the usual password
  const back = (await api('POST', '/v1/buyer/users/password_reset', { login: 'kuncibeli' })).data;
  await whatsappSays(buyerPhone, whatsappText(back.whatsapp));
  out.resetBack = said(await api('POST', '/v1/buyer/users/password_reset/confirm', { login: 'kuncibeli', challenge: back.challenge, password: b64('rahasia123') }));

  // sign-in with a code when otp_required_for_login is on
  out.settingOn = sql(`UPDATE setting SET otp_required_for_login = true`);
  try {
    sql(`UPDATE users SET mobile_phone_confirmed_at = NULL WHERE username = 'kuncibeli'`);
    const step1 = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
    const s = step1.data;
    out.signInPassword = `${said(step1)} | code ${/^\d{6}$/.test(s?.code)} | ${row('kuncibeli')}`;
    out.signInWrongPassword = said(await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('salah-salah') }));
    out.pollWrongChallenge = said(await api('POST', '/v1/buyer/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: 'x' + s.challenge.slice(1) }));
    out.pollBeforeMessage = said(await api('POST', '/v1/buyer/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: s.challenge }));
    out.pollOtherRole = said(await api('POST', '/v1/seller/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: s.challenge }));
    // the code's event stream: "waiting" at once, "confirmed" as soon as the message arrives, then it ends
    const codeEvents = await openEvents('/v1/events/codes/' + s.challenge);
    if (codeEvents.status !== 200 || !/text\/event-stream/.test(codeEvents.type)) throw new Error(`code stream: ${codeEvents.status} ${codeEvents.type}`);
    const waiting = await codeEvents.next();
    const unknownStream = await openEvents('/v1/events/codes/' + 'x' + s.challenge.slice(1));
    unknownStream.close();
    const sentAt = Date.now();
    await whatsappSays(buyerPhone, whatsappText(s.whatsapp));
    const confirmedEvent = await codeEvents.next();
    const tookMs = Date.now() - sentAt;
    const ended = await codeEvents.next();
    // a stream opened after the confirmation says so at once
    const late = await openEvents('/v1/events/codes/' + s.challenge);
    const lateEvent = await late.next();
    late.close();
    out.codeEvents = `${waiting?.event} ${waiting?.data} -> ${confirmedEvent?.event} ${confirmedEvent?.data} in ${tookMs < 3000 ? '<3s' : tookMs + 'ms'} -> ended ${ended === null} | unknown ${unknownStream.status} | late ${lateEvent?.data}`;
    if (waiting?.data !== '{"state":"waiting"}' || confirmedEvent?.data !== '{"state":"confirmed"}' || ended !== null || unknownStream.status !== 404 || lateEvent?.data !== '{"state":"confirmed"}') {
      throw new Error('code events: ' + out.codeEvents);
    }
    out.pollAfterMessage = `${said(await api('POST', '/v1/buyer/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: s.challenge }))} | ${sql(`SELECT failed_attempts, mobile_phone_confirmed_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`)} | ${row('kuncibeli')}`;
    out.pollAgain = said(await api('POST', '/v1/buyer/users/sign_in/whatsapp', { login: 'kuncibeli', challenge: s.challenge }));
    const staff = (await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') })).data;
    await whatsappSays(sariPhone, whatsappText(staff.whatsapp));
    out.sellerStaff = said(await api('POST', '/v1/seller/users/sign_in/whatsapp', { login: 'sari', challenge: staff.challenge }));
    const ownerStep = await api('POST', '/v1/seller/users/sign_in', { login: LOGIN, password: b64(PASSWORD) });
    await whatsappSays(phone(LOGIN), whatsappText(ownerStep.data.whatsapp));
    out.sellerOwner = `${said(ownerStep)} -> ${said(await api('POST', '/v1/seller/users/sign_in/whatsapp', { login: LOGIN, challenge: ownerStep.data.challenge }))}`;
  } finally {
    sql(`UPDATE setting SET otp_required_for_login = false`);
  }
  out.settingOff = said(await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') }));
  out.noCodeMessages = sql(`SELECT count(*) FROM messages WHERE message_type NOT IN ('text', 'account_locked')`);
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${Array.isArray(v) ? '\n      ' + v.join('\n      ') : v}`);
}, { needs: ["users: an owner adds, edits and deactivates a staff seller", "account locking after too many failed sign-ins"] });

step('MESSAGING_CHANNEL telegram: codes through the bot, contact shared once, set_webhook (API)', async () => {
  const childProcess = await import('node:child_process');
  const http = await import('node:http');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const backendDir = BACKEND_DIR;
  // a fake Bot API: records every call, answers ok
  const calls = [];
  let messageId = 0;
  const fake = http.createServer((req, res) => {
    let body = '';
    req.on('data', (d) => { body += d; });
    req.on('end', () => {
      let payload = {}; try { payload = JSON.parse(body); } catch {}
      calls.push({ method: req.url.split('/').pop(), path: req.url, payload });
      res.setHeader('Content-Type', 'application/json');
      res.end(JSON.stringify({ ok: true, result: req.url.endsWith('/setWebhook') ? true : { message_id: ++messageId } }));
    });
  });
  await new Promise((resolve) => fake.listen(19010, resolve));
  const telegramEnv = { ...process.env, MESSAGING_CHANNEL: 'telegram', TELEGRAM_BASE_URL: 'http://localhost:19010', TELEGRAM_BOT_TOKEN: '123:e2e', TELEGRAM_BOT_USERNAME: 'laukpauk_e2e_bot', TELEGRAM_WEBHOOK_SECRET_TOKEN: 'e2e-secret' };
  // runs the backend with env until it exits or timeoutMs passes; answers the exit code and its output
  const runOnce = (args, env, timeoutMs = 30000) => new Promise((resolve) => {
    const proc = childProcess.spawn('./laukpauk', args, { cwd: backendDir, env });
    let log = '';
    proc.stdout.on('data', (d) => { log += d; });
    proc.stderr.on('data', (d) => { log += d; });
    const timer = setTimeout(() => { proc.kill(); resolve({ code: 'running', log }); }, timeoutMs);
    proc.on('exit', (code) => { clearTimeout(timer); resolve({ code, log }); });
  });
  const proc = childProcess.spawn('./laukpauk', ['run'], { cwd: backendDir, env: { ...telegramEnv, PORT: '19004' }, stdio: ['ignore', 'pipe', 'pipe'] });
  let log = '';
  proc.stdout.on('data', (d) => { log += d; });
  proc.stderr.on('data', (d) => { log += d; });
  const base = 'http://localhost:19004';
  const out = {};
  const fail = (what) => { throw new Error(`${what}\n   ${JSON.stringify(out)}`); };
  try {
    await new Promise((resolve, reject) => {
      const deadline = Date.now() + 60000;
      const poll = async () => {
        try { if ((await fetch(`${base}/ping`)).ok) return resolve(); } catch {}
        if (proc.exitCode !== null || Date.now() > deadline) return reject(new Error(`telegram backend: ${log.slice(-600)}`));
        setTimeout(poll, 1000);
      };
      poll();
    });
    const api = async (method, path, body) => {
      const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json' }, body: body && JSON.stringify(body) });
      let json = null; try { json = await r.json(); } catch {}
      return { status: r.status, data: json?.data, message: json?.message };
    };
    let updateId = 1000;
    const telegramSays = async (fromId, message, secret = 'e2e-secret') => {
      const r = await fetch(`${base}/v1/telegram/webhook`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Telegram-Bot-Api-Secret-Token': secret },
        body: JSON.stringify({ update_id: ++updateId, message: { message_id: updateId, from: { id: fromId }, chat: { id: fromId, type: 'private' }, ...message } }),
      });
      return r.status;
    };
    // whether the bot sent chatId a text matching re since call number since (the account-locked warning may arrive
    // at any time, so the checks don't rely on the last call)
    const sentTo = (chatId, since, re) => calls.slice(since).some((c) => c.payload.chat_id === chatId && re.test(c.payload.text ?? ''));
    const askedContact = (chatId, since) => calls.slice(since).some((c) => c.payload.chat_id === chatId && c.payload.reply_markup?.keyboard?.[0]?.[0]?.request_contact === true);
    const b64 = (s) => Buffer.from(s).toString('base64');
    const buyerPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'kuncibeli'`);
    const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
    const lock = async () => { for (let i = 1; i <= 5; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('tg-salah-' + i) }); };
    const locked = () => sql(`SELECT locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
    const confirmed = () => sql(`SELECT otp_confirmed_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
    sql(`DELETE FROM telegram_chats`);

    // the setting and the deletion page tell the apps which channel
    const setting = (await api('GET', '/v1/buyer/setting')).data;
    out.setting = `${setting?.messaging_channel} ${JSON.stringify(setting?.telegram_phone_number)}`;
    if (setting?.messaging_channel !== 'telegram' || setting?.telegram_phone_number !== '') fail('setting: messaging_channel or telegram_phone_number');
    const page = await (await fetch(`${base}/hapus-akun`)).text();
    out.page = `${/Kirim kode lewat Telegram/.test(page)} ${/Buka Telegram/.test(page)} ${/WhatsApp/.test(page)}`;
    if (out.page !== 'true true false') fail('the deletion page is not Telegram');
    out.whatsappSetting = (await (await fetch('http://localhost:19000/v1/buyer/setting')).json())?.data?.messaging_channel;
    if (out.whatsappSetting !== 'whatsapp') fail('the WhatsApp backend answers another channel');

    // a webhook call without the secret token is refused
    out.badSecret = await telegramSays(9002, { text: '/start 123456' }, 'wrong');
    out.noSecret = (await fetch(`${base}/v1/telegram/webhook`, { method: 'POST', body: '{}' })).status;
    // the original path still answers
    out.originalPath = (await fetch(`${base}/telegram/v1/webhook`, { method: 'POST', body: '{}' })).status;
    if (out.originalPath !== 401) fail('the original webhook path');
    if (out.badSecret !== 401 || out.noSecret !== 401) fail('a webhook call without the secret was taken');
    // WhatsApp mode has no Telegram webhook
    out.whatsappModeWebhook = (await fetch('http://localhost:19000/v1/telegram/webhook', { method: 'POST', headers: { 'X-Telegram-Bot-Api-Secret-Token': 'e2e-secret' }, body: '{}' })).status;
    if (out.whatsappModeWebhook !== 404) fail('the WhatsApp backend has a Telegram webhook');

    // unlock: the code comes as a t.me link
    await lock();
    const u = (await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' })).data;
    out.unlockRequest = `${u?.channel} ${u?.link} ${u?.whatsapp === u?.link}`;
    if (u?.channel !== 'telegram' || u?.link !== `https://t.me/laukpauk_e2e_bot?start=${u?.code}` || u?.whatsapp !== u?.link) fail('the code link is not the bot');
    // a new chat: the bot asks for the contact, the code waits
    let since = calls.length;
    await telegramSays(9002, { text: `/start ${u.code}` });
    out.askContact = `${askedContact(9002, since)} ${confirmed()}`;
    if (out.askContact !== 'true f') fail('the bot did not ask for the contact');
    // someone else's contact proves nothing
    since = calls.length;
    await telegramSays(9002, { contact: { phone_number: sariPhone.replace(/^\+/, ''), user_id: 4242 } });
    out.otherContact = `${confirmed()} ${sql(`SELECT count(*) FROM telegram_chats`)} ${askedContact(9002, since)}`;
    if (out.otherContact !== 'f 0 true') fail('someone else\'s contact counted');
    // another chat proving another number (its own) doesn't confirm this account's code
    since = calls.length;
    await telegramSays(9003, { text: u.code });
    await telegramSays(9003, { contact: { phone_number: sariPhone.replace(/^\+/, ''), user_id: 9003 } });
    out.otherNumber = `${confirmed()} ${sql(`SELECT mobile_phone FROM telegram_chats WHERE chat_id = 9003`) === sariPhone} ${sentTo(9003, since, /tidak dikenali/)}`;
    if (out.otherNumber !== 'f true true') fail('another number confirmed the code');
    // the account owner's own contact confirms the waiting code
    out.unlockBefore = (await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: u.challenge })).status;
    since = calls.length;
    await telegramSays(9002, { contact: { phone_number: '+' + buyerPhone.replace(/\D/g, ''), user_id: 9002 } });
    out.ownContact = `${confirmed()} ${sql(`SELECT mobile_phone FROM telegram_chats WHERE chat_id = 9002`) === buyerPhone} ${sentTo(9002, since, /diterima/)} ${calls.slice(since).some((c) => c.payload.chat_id === 9002 && c.payload.reply_markup?.remove_keyboard === true)}`;
    if (out.ownContact !== 't true true true') fail('the owner\'s contact did not confirm');
    out.unlock = `${(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: u.challenge })).status} ${locked()}`;
    if (out.unlock !== '200 f') fail('unlock failed');

    // the next code from the known chat counts at once
    await lock();
    const again = (await api('POST', '/v1/buyer/users/unlock/request', { login: 'kuncibeli' })).data;
    since = calls.length;
    await telegramSays(9002, { text: `/start ${again.code}` });
    out.knownChat = `${confirmed()} ${askedContact(9002, since)} ${sentTo(9002, since, /diterima/)}`;
    if (out.knownChat !== 't false true') fail('a known chat\'s code did not count');
    out.unlockAgain = `${(await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', challenge: again.challenge })).status} ${locked()}`;
    if (out.unlockAgain !== '200 f') fail('second unlock failed');
    // a wrong code from the known chat
    since = calls.length;
    await telegramSays(9002, { text: '000000' });
    out.wrongCode = sentTo(9002, since, /tidak dikenali/);
    // other messages get a hello
    since = calls.length;
    await telegramSays(9002, { text: 'halo' });
    out.hello = sentTo(9002, since, /^Halo/);
    if (!out.wrongCode || !out.hello) fail('replies');
    // the account-locked warning is a text to the chat (informational: the WhatsApp backend shares the job queue)
    const lockedSent = calls.filter((c) => c.payload.chat_id === 9002 && /dikunci/.test(c.payload.text ?? '')).length;
    out.lockedWarningsToChat = `${lockedSent} | ${sql(`SELECT coalesce(channel, '-') || ':' || coalesce(delivery_status, '-') FROM messages WHERE message_type = 'account_locked' ORDER BY created_at DESC LIMIT 4`).split('\n').join(',')}`;

    // telegram_phone_number: validated, saved as E.164
    sql(`UPDATE setting SET telegram_phone_number = '+6281234567890'`);
    out.savedNumber = (await api('GET', '/v1/buyer/setting')).data?.telegram_phone_number;
    sql(`UPDATE setting SET telegram_phone_number = ''`);

    // set_webhook points the bot at DOMAIN/telegram/v1/webhook with the secret
    // Telegram only calls HTTPS: set_webhook refuses an http:// DOMAIN (the test backend's own), so a public one here
    const setWebhook = await runOnce(['telegram', 'set_webhook'], { ...telegramEnv, DOMAIN: 'https://laukpauk.test' });
    const set = calls.filter((c) => c.method === 'setWebhook').pop()?.payload;
    out.setWebhook = `exit ${setWebhook.code} | ${set?.url} ${set?.secret_token} ${JSON.stringify(set?.allowed_updates)}`;
    if (set?.url !== 'https://laukpauk.test/v1/telegram/webhook' || set?.secret_token !== 'e2e-secret') fail('set_webhook');
    // an http:// DOMAIN is refused
    const httpDomain = await runOnce(['telegram', 'set_webhook'], { ...telegramEnv, DOMAIN: 'http://laukpauk.test' });
    out.setWebhookHttp = `exit ${httpDomain.code} ${/must be https/.test(httpDomain.log)}`;
    if (out.setWebhookHttp !== 'exit 1 true') fail('set_webhook with an http DOMAIN');
    const setWebhookWhatsapp = await runOnce(['telegram', 'set_webhook'], process.env);
    out.setWebhookInWhatsappMode = `exit ${setWebhookWhatsapp.code} ${/MESSAGING_CHANNEL must be telegram/.test(setWebhookWhatsapp.log)}`;
    // startup refuses an unknown channel and a Telegram channel without the bot
    const unknown = await runOnce(['run'], { ...process.env, PORT: '19005', MESSAGING_CHANNEL: 'sms' });
    out.unknownChannel = `exit ${unknown.code} ${/MESSAGING_CHANNEL must be/.test(unknown.log)}`;
    const noBot = await runOnce(['run'], { ...process.env, PORT: '19005', MESSAGING_CHANNEL: 'telegram' });
    out.telegramWithoutBot = `exit ${noBot.code} ${/TELEGRAM_BOT_TOKEN is required/.test(noBot.log)}`;
    if (setWebhook.code !== 0 || out.setWebhookInWhatsappMode !== 'exit 1 true' || out.unknownChannel !== 'exit 1 true' || out.telegramWithoutBot !== 'exit 1 true') fail('startup checks and their exit codes');
    for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
  } finally {
    proc.kill();
    fake.close();
    sql(`DELETE FROM telegram_chats`);
    sql(`UPDATE users SET failed_attempts = 0, locked_at = NULL WHERE username = 'kuncibeli'`);
  }
}, { needs: ["photo entity: remaining checks (API)", "SIMILAR_PRODUCTS_SOURCE: postgres (words, category, bought together) and category, without a model (API)", "users: an owner adds, edits and deactivates a staff seller", "account locking after too many failed sign-ins"] });

step('mobile phone change confirmed from the new number', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => { try { return run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q], { stdio: ['ignore', 'pipe', 'pipe'] }).toString().trim(); } catch (e) { return 'SQL ERROR ' + String(e.stderr ?? e.message).slice(0, 200); } };
  const api = async (method, path, body, token) => {
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers.Authorization = `Bearer ${token}`;
    const r = await fetch('http://localhost:19000' + path, { method, headers, body: body && JSON.stringify(body) });
    const text = await r.text();
    let json = null; try { json = JSON.parse(text); } catch {}
    return { status: r.status, message: json?.message ?? ('UNPARSED ' + text.slice(-200)), data: json?.data };
  };
  const b64 = (s) => Buffer.from(s).toString('base64');
  const said = (r) => `${r.status} ${r.message}${r.data?.mobile_phone ? ' ' + r.data.mobile_phone : ''}`;
  const row = (name) => sql(`SELECT mobile_phone, coalesce(otp_purpose, '-'), coalesce(unconfirmed_mobile_phone, '-'), mobile_phone_confirmed_at IS NOT NULL FROM users WHERE username = '${name}'`);
  const out = {};
  const buyer = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).data?.id_token;
  const oldPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'kuncibeli'`);
  const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
  const change = (phone, password, token = buyer, role = 'buyer') => api('POST', `/v1/${role}/users/mobile_phone/change`, { mobile_phone: phone, current_password: b64(password) }, token);
  out.noJwt = (await api('POST', '/v1/buyer/users/mobile_phone/change', { mobile_phone: '081299990099', current_password: b64('rahasia123') })).status;
  out.wrongPassword = said(await change('081299990099', 'salah-salah'));
  out.badNumber = said(await change('12', 'rahasia123'));
  out.currentNumber = said(await change(oldPhone, 'rahasia123'));
  out.takenNumber = said(await change(sariPhone, 'rahasia123'));
  const started = await change('0812 9999 0099', 'rahasia123');
  const c = started.data;
  out.started = `${said(started)} | ${row('kuncibeli')}`;
  out.pollBefore = said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: c.challenge }, buyer));
  out.codeFromOldNumber = `${await whatsappSays(oldPhone, whatsappText(c.whatsapp))} -> ${row('kuncibeli')} | ${said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: c.challenge }, buyer))}`;
  out.codeFromNewNumber = `${await whatsappSays('+6281299990099', whatsappText(c.whatsapp))}`;
  out.confirmed = `${said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: c.challenge }, buyer))} | ${row('kuncibeli')}`;
  out.sameJwtStillWorks = (await api('GET', '/v1/buyer/users/me', null, buyer)).status;
  out.signInOldNumber = (await api('POST', '/v1/buyer/users/sign_in', { login: oldPhone, password: b64('rahasia123') })).status;
  out.signInNewNumber = (await api('POST', '/v1/buyer/users/sign_in', { login: '+6281299990099', password: b64('rahasia123') })).status;
  out.confirmAgain = said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: c.challenge }, buyer));
  // two accounts asking for the same number: the first to confirm gets it
  const rina = (await api('POST', '/v1/buyer/users/sign_in', { login: 'rina', password: b64('rahasia123') })).data?.id_token;
  const mine = (await change('081299990100', 'rahasia123')).data;
  const theirs = (await change('081299990100', 'rahasia123', rina)).data;
  await whatsappSays('+6281299990100', whatsappText(theirs?.whatsapp ?? 'https://x/?text=0'));
  out.raceWinner = said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: theirs?.challenge ?? '-' }, rina));
  await whatsappSays('+6281299990100', whatsappText(mine.whatsapp));
  out.raceLoser = `${said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: mine.challenge }, buyer))} | ${row('kuncibeli')}`;
  // sellers change theirs too, then back
  const staff = (await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') })).data?.id_token;
  const s1 = (await change('081299990101', 'baru12345', staff, 'seller')).data;
  await whatsappSays('+6281299990101', whatsappText(s1.whatsapp));
  out.seller = said(await api('POST', '/v1/seller/users/mobile_phone/change/confirm', { challenge: s1.challenge }, staff));
  const s2 = (await change(sariPhone, 'baru12345', staff, 'seller')).data;
  await whatsappSays(sariPhone, whatsappText(s2.whatsapp));
  out.sellerBack = said(await api('POST', '/v1/seller/users/mobile_phone/change/confirm', { challenge: s2.challenge }, staff));
  // back to the old numbers
  const b1 = (await change(oldPhone, 'rahasia123')).data;
  await whatsappSays(oldPhone, whatsappText(b1.whatsapp));
  out.buyerBack = said(await api('POST', '/v1/buyer/users/mobile_phone/change/confirm', { challenge: b1.challenge }, buyer));
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
}, { needs: ["photo entity: remaining checks (API)", "SIMILAR_PRODUCTS_SOURCE: postgres (words, category, bought together) and category, without a model (API)", "notifications API: drafts, photo, send", "users: an owner adds, edits and deactivates a staff seller", "account locking after too many failed sign-ins"] });

step('users: shows a locked buyer and unlocks it', async () => {
  for (let i = 1; i <= 5; i++) await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'rina', password: Buffer.from('salah-ui-' + i).toString('base64') });
  await closeToasts();
  await page.goto(APP + '#/users?role=buyer&status=locked');
  await page.waitForTimeout(500);
  if (page.url().includes('#/login')) {
    await page.locator('#login').fill(LOGIN);
    await page.locator('#password').fill(PASSWORD);
    await page.getByRole('button', { name: /Masuk/ }).click();
    await page.locator('#topbar').waitFor({ state: 'visible' });
    await page.goto(APP + '#/users?role=buyer&status=locked');
  }
  const row = page.locator('tr', { hasText: 'Rina Pembeli' });
  await row.locator('.badge', { hasText: 'Terkunci' }).waitFor();
  if (await page.locator('tbody tr').count() !== 1) throw new Error('the Terkunci filter lists more than the locked buyer');
  await shot('20b-users-locked');
  await row.getByRole('button', { name: 'Buka kunci Rina Pembeli' }).click();
  await modal().getByRole('button', { name: 'Buka kunci' }).click();
  await toast('Kunci akun dibuka.');
  await page.goto(APP + '#/users?role=buyer');
  await page.locator('tr', { hasText: 'Rina Pembeli' }).locator('.badge', { hasText: 'Aktif' }).waitFor();
  if (await page.getByRole('button', { name: 'Buka kunci Rina Pembeli' }).count()) throw new Error('the unlock button is still shown');
  const signIn = await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'rina', password: Buffer.from('rahasia123').toString('base64') });
  if (signIn.status >= 300) throw new Error(`an unlocked buyer can't sign in: ${signIn.status}`);
}, { needs: ["validates a category name", "notifications API: drafts, photo, send"] });

step('login: a locked seller unlocks with a code sent from WhatsApp', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  try {
    await p.goto(APP + '#/login');
    const attempt = async (password) => {
      await p.locator('#login').fill('sari');
      await p.locator('#password').fill(password);
      await p.getByRole('button', { name: /Masuk/ }).click();
    };
    for (let i = 1; i <= 3; i++) { await attempt('salah-ui-' + i); await p.locator('#loginError .alert').waitFor(); }
    await attempt('salah-ui-4');
    await p.locator('#loginError', { hasText: 'Satu kali lagi gagal, akun Anda akan terkunci.' }).waitFor();
    await attempt('salah-ui-5');
    await p.locator('#loginError', { hasText: 'Akun Anda terkunci' }).waitFor();
    await p.screenshot({ path: 'shots/22a-login-locked.png' });
    await p.getByRole('link', { name: 'Buka kunci dengan kode' }).click();
    await p.waitForURL(/#\/unlock\?login=sari/);
    if (await p.locator('#login').inputValue() !== 'sari') throw new Error('the login is not carried over');
    await p.getByRole('button', { name: 'Minta kode' }).click();
    const link = p.getByRole('link', { name: 'Kirim lewat WhatsApp' });
    await link.waitFor();
    const href = await link.getAttribute('href');
    const shown = (await p.locator('.whatsapp-code-digits').textContent()).replace(/\s/g, '');
    if (!href.includes(shown) || !/^\d{6}$/.test(shown)) throw new Error(`the link ${href} doesn't carry the code ${shown}`);
    if (await p.locator('#unlockLogin').textContent() !== 'sari') throw new Error('the account is not named');
    await p.screenshot({ path: 'shots/22b-unlock.png' });
    await p.waitForTimeout(2500);
    if (!p.url().includes('#/unlock')) throw new Error('left the page before the message came');
    if (await whatsappSays(sariPhone, whatsappText(href)) !== 200) throw new Error('the webhook refused the message');
    await p.waitForURL(/#\/login\?login=sari/, { timeout: 10000 });
    await p.locator('.toast', { hasText: 'Kunci akun dibuka. Silakan masuk.' }).waitFor();
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    await p.locator('#topbar').waitFor({ state: 'visible' });
  } finally {
    await ctx.close();
  }
}, { needs: ["photo entity: remaining checks (API)", "validates a category name", "search misses become synonyms in the seller app", "users: an owner adds, edits and deactivates a staff seller", "account locking after too many failed sign-ins"] });

step('login: a seller resets a forgotten password with a code sent from WhatsApp', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  try {
    await p.goto(APP + '#/login');
    await p.locator('#login').fill('sari');
    await p.getByRole('link', { name: 'Lupa password?' }).click();
    await p.waitForURL(/#\/password_reset\?login=sari/);
    if (await p.locator('#login').inputValue() !== 'sari') throw new Error('the login is not carried over');
    await p.locator('#password').fill('pendek');
    await p.locator('#passwordConfirmation').fill('pendek');
    await p.getByRole('button', { name: 'Minta kode' }).click();
    if (!(await p.locator('#password').evaluate((el) => el.matches(':invalid')))) throw new Error('a short password passes');
    await p.locator('#password').fill('baru12345');
    await p.locator('#passwordConfirmation').fill('baru1234x');
    await p.getByRole('button', { name: 'Minta kode' }).click();
    if (!(await p.locator('#passwordConfirmation').evaluate((el) => el.matches(':invalid')))) throw new Error('a mismatched repeat passes');
    await p.locator('#passwordConfirmation').fill('baru12345');
    await p.screenshot({ path: 'shots/23a-password-reset-request.png' });
    await p.getByRole('button', { name: 'Minta kode' }).click();
    const link = p.getByRole('link', { name: 'Kirim lewat WhatsApp' });
    await link.waitFor();
    if (await p.locator('#resetForm').isVisible()) throw new Error('the form is still shown');
    await p.screenshot({ path: 'shots/23b-password-reset.png' });
    // a message from another number doesn't count
    await whatsappSays('+6281100000000', whatsappText(await link.getAttribute('href')));
    await p.waitForTimeout(2500);
    if (!p.url().includes('#/password_reset')) throw new Error('reset without the account\'s message');
    await whatsappSays(sariPhone, whatsappText(await link.getAttribute('href')));
    await p.waitForURL(/#\/login\?login=sari/, { timeout: 10000 });
    await p.locator('.toast', { hasText: 'Password diganti. Silakan masuk dengan password baru.' }).waitFor();
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    await p.locator('#topbar').waitFor({ state: 'visible' });
  } finally {
    await ctx.close();
  }
}, { needs: ["photo entity: remaining checks (API)", "validates a category name", "search misses become synonyms in the seller app", "users: an owner adds, edits and deactivates a staff seller", "codes sent from the account's WhatsApp", "login: a locked seller unlocks with a code sent from WhatsApp"] });

step('login: a WhatsApp code is asked when the setting is on', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
  // the owner turns it on in the settings page
  await page.goto(APP + '#/settings');
  const toggle = page.getByLabel('Wajib kode WhatsApp saat masuk (penjual & pembeli)');
  await toggle.waitFor();
  await toggle.check();
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await page.locator('.toast', { hasText: 'Pengaturan disimpan.' }).waitFor();
  if (sql(`SELECT otp_required_for_login FROM setting`) !== 't') throw new Error('the setting was not saved');
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  try {
    await p.goto(APP + '#/login');
    await p.locator('#login').fill('sari');
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    const link = p.getByRole('link', { name: 'Kirim lewat WhatsApp' });
    await link.waitFor();
    if (await p.locator('#loginForm').isVisible()) throw new Error('the password form is still shown');
    if (await p.locator('#otpLogin').textContent() !== 'sari') throw new Error('the code step does not name the account');
    // an expired code offers a new one
    sql(`UPDATE users SET otp_expired_at = otp_expired_at - 11 * 60 * 1000000000::bigint WHERE username = 'sari'`);
    // the code's event stream is open, so the page asks only every 15 seconds
    await p.locator('#loginError', { hasText: 'Kode sudah kedaluwarsa' }).waitFor({ timeout: 20000 });
    await p.getByRole('button', { name: 'Minta kode baru' }).click();
    await link.waitFor();
    await p.screenshot({ path: 'shots/24-login-otp.png' });
    await whatsappSays(sariPhone, whatsappText(await link.getAttribute('href')));
    await p.locator('#topbar').waitFor({ state: 'visible', timeout: 10000 });
    if (sql(`SELECT failed_attempts, otp_secret IS NULL FROM users WHERE username = 'sari'`) !== '0|t') throw new Error('the sign-in did not clear the code');
  } finally {
    await ctx.close();
    sql(`UPDATE setting SET otp_required_for_login = false`);
  }
}, { needs: ["photo entity: remaining checks (API)", "validates a category name", "search misses become synonyms in the seller app", "users: an owner adds, edits and deactivates a staff seller", "login: a locked seller unlocks with a code sent from WhatsApp"] });

step('login: a staff member confirms a number the owner changed, then changes it', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sariPhone = sql(`SELECT mobile_phone FROM users WHERE username = 'sari'`);
  // the owner changes Sari's number in the users page
  await closeToasts();
  await page.goto(APP + '#/users');
  await page.getByRole('link', { name: 'Penjual', exact: true }).click();
  await page.getByRole('button', { name: 'Ubah Sari Kasir' }).click();
  await modal().getByLabel('Nomor HP').fill('081299990202');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Penjual diperbarui.');
  await page.locator('tr', { hasText: 'Sari Kasir' }).locator('.badge', { hasText: 'Belum dikonfirmasi' }).waitFor();
  if (sql(`SELECT mobile_phone, mobile_phone_confirmed_at IS NULL FROM users WHERE username = 'sari'`) !== '+6281299990202|t') throw new Error('the changed number is not unconfirmed');
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  try {
    await p.goto(APP + '#/login');
    await p.locator('#login').fill('sari');
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    await p.waitForURL(/#\/mobile_phone\?next=/);
    await p.locator('.badge', { hasText: 'Belum dikonfirmasi' }).waitFor();
    // other pages lead back here until it's confirmed
    await p.goto(APP + '#/products');
    await p.waitForURL(/#\/mobile_phone\?next=%2Fproducts/);
    await p.getByRole('button', { name: 'Konfirmasi nomor HP' }).click();
    const link = p.locator('#confirmCode').getByRole('link', { name: 'Kirim lewat WhatsApp' });
    await link.waitFor();
    await p.screenshot({ path: 'shots/25a-confirm-number.png' });
    await whatsappSays('+6281299990202', whatsappText(await link.getAttribute('href')));
    await p.waitForURL(/#\/products/, { timeout: 10000 });
    await p.locator('.toast', { hasText: 'Nomor HP dikonfirmasi.' }).waitFor();
    // then changes it herself, back to her old number
    await p.getByRole('link', { name: 'Nomor HP' }).click();
    await p.locator('#newPhone').fill(sariPhone);
    await p.locator('#currentPassword').fill('salah-salah');
    await p.getByRole('button', { name: 'Minta kode' }).click();
    await p.locator('#phoneError', { hasText: 'Kata sandi saat ini salah.' }).waitFor();
    await p.locator('#currentPassword').fill('baru12345');
    await p.getByRole('button', { name: 'Minta kode' }).click();
    const changeLink = p.locator('#changeCode').getByRole('link', { name: 'Kirim lewat WhatsApp' });
    await changeLink.waitFor();
    await p.screenshot({ path: 'shots/25b-change-number.png' });
    await whatsappSays(sariPhone, whatsappText(await changeLink.getAttribute('href')));
    await p.locator('.toast', { hasText: 'Nomor HP diganti dan dikonfirmasi.' }).waitFor({ timeout: 10000 });
    await p.locator('.badge', { hasText: 'Terkonfirmasi' }).waitFor();
    if (sql(`SELECT mobile_phone, mobile_phone_confirmed_at IS NOT NULL FROM users WHERE username = 'sari'`) !== `${sariPhone}|t`) throw new Error('the number was not changed');
  } finally {
    await ctx.close();
  }
}, { needs: ["photo entity: remaining checks (API)", "search misses become synonyms in the seller app", "users: an owner adds, edits and deactivates a staff seller", "login: a locked seller unlocks with a code sent from WhatsApp"] });

step('referral: the referee gets referee_points when the transaction completes (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const b64 = (t) => Buffer.from(t).toString('base64');
  const setting = (await apiAs(null, 'GET', '/v1/buyer/setting')).json.data;
  // every buyer gets a referral code of 6 random characters when signing up
  const referralCode = sql(`SELECT referral_code FROM users WHERE username = 'rina'`);
  const referrerBefore = Number(sql(`SELECT COALESCE(points, 0) FROM users WHERE username = 'rina'`));
  if (!/^[A-Z0-9]{6}$/.test(referralCode)) throw new Error(`rina's referral code: ${referralCode}`);
  if (!setting.referral_points_enabled) throw new Error('referral points are off');
  // the referee: a new buyer with a confirmed number and enough in the wallet to pay without a payment channel
  const signUp = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Tamu Referal', username: 'tamuref', mobile_phone: '081299990099', password: b64('rahasia123') });
  if (signUp.status !== 201) throw new Error(`referee sign-up: ${signUp.status} ${signUp.json?.message}`);
  const codes = sql(`SELECT count(DISTINCT referral_code), count(*) FROM users WHERE username IN ('rina', 'tamuref')`);
  console.log(`   referral codes: rina ${referralCode}, tamuref ${signUp.json.data.referral_code} (distinct|users ${codes})`);
  if (!/^[A-Z0-9]{6}$/.test(signUp.json.data.referral_code ?? '') || codes !== '2|2') throw new Error('the new buyer has no unique referral code');
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: b64('rahasia123') })).json.data.id_token;
  const confirmation = (await apiAs(token, 'POST', '/v1/buyer/users/mobile_phone/confirmation')).json.data;
  await whatsappSays('+6281299990099', whatsappText(confirmation.whatsapp));
  await apiAs(token, 'POST', '/v1/buyer/users/mobile_phone/confirm', { challenge: confirmation.challenge });
  sql(`UPDATE users SET wallet = 100000000, points = 1000 WHERE username = 'tamuref'`);
  // with the rows that explain them, as every change to a wallet or points has
  sql(`INSERT INTO wallets (user_id, wallet_transfer_type, amount, description, created_at)
    SELECT id, 2, 100000000, 'Saldo awal E2E', ${Date.now() * 1e6} FROM users WHERE username = 'tamuref'`);
  sql(`INSERT INTO points (record_status, point_type, user_id, amount, description, created_at, updated_at)
    SELECT 0, 1, id, 1000, 'Poin awal E2E', ${Date.now() * 1e6}, ${Date.now() * 1e6} FROM users WHERE username = 'tamuref'`);
  // sized by the discounted price, which checkout charges once the variant's discount applies
  const [variantId, price] = sql(`SELECT v.id, v.sale_price FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.sale_price > 0 ORDER BY v.selling_price DESC LIMIT 1`).split('|');
  const quantity = Math.ceil((setting.referral_points_minimum_shopping_cost + 1) / Number(price));
  const cart = await apiAs(token, 'POST', '/v1/buyer/cart', { items: [{ product_variant_id: variantId, quantity, note: '' }] });
  // the cost price (Harga modal) is the store's own: a buyer's cart never answers it
  if (JSON.stringify(cart.json?.data ?? {}).includes('cost_price')) throw new Error('the buyer cart answers cost_price');
  if (cart.status >= 300) throw new Error(`cart: ${cart.status} ${cart.json?.message}`);
  // an address as the backend saves one (adding it through the API asks a routing service the probe can't reach)
  const addressId = sql(`INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude,
    destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at)
    SELECT 0, id, '98.6722', '3.5952', '98.6800', '3.6000', 2500, 3, 'Jl. Uji Referal 1', '', 'Rumah', true, ${Date.now() * 1e6}, ${Date.now() * 1e6}
    FROM users WHERE username = 'tamuref' RETURNING id`).split('\n')[0];
  const plan = await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now');
  const deliveryTime = (plan.json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
  if (!deliveryTime) throw new Error(`no delivery time now: ${plan.status} ${plan.json?.message}`);
  const created = await apiAs(token, 'POST', '/v1/buyer/transactions', {
    cart_id: cart.json.data.id, items: cart.json.data.items.map((i) => ({ cart_item_id: i.id, buyer_note: '' })),
    recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
    delivery_address_id: addressId, delivery_datetime: deliveryTime,
    points_discounted: true, wallet_discounted: true, wallet_amount: 100000000, referral_code: referralCode,
  });
  if (created.status >= 300) throw new Error(`transaction: ${created.status} ${created.json?.message}`);
  const id = created.json.data.id ?? created.json.data.transaction?.id;
  const saved = sql(`SELECT referrer_points, referee_points FROM transactions WHERE id = '${id}'`);
  console.log(`   referral transaction: referrer_points|referee_points ${saved} (setting referee ${setting.referee_points})`);
  if (saved !== `${setting.referrer_points_slots[0]}|${setting.referee_points}`) throw new Error('the transaction lacks the referee points');
  if (created.json.data.referee_points !== setting.referee_points) throw new Error(`answer referee_points: ${created.json.data.referee_points}`);
  // shipped, then completed by the seller
  sql(`UPDATE transactions SET status = 4, sub_status = 4, shipped_at = ${Date.now() * 1e6} WHERE id = '${id}'`);
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const completed = await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${id}/complete`);
  if (completed.status >= 300) throw new Error(`complete: ${completed.status} ${completed.json?.message}`);
  const spent = Number(sql(`SELECT points_discount FROM transactions WHERE id = '${id}'`));
  const points = sql(`SELECT points FROM users WHERE username = 'tamuref'`);
  console.log(`   referee points after completion: ${points} (1000 - ${spent} spent + ${setting.referee_points})`);
  if (Number(points) !== 1000 - spent + setting.referee_points) throw new Error(`referee points: ${points}`);
  // the points history: the referee's referral and spent points, the referrer's referral points
  // (leaving out the starting points the test gave the buyer)
  const history = ((await apiAs(token, 'GET', '/v1/buyer/points')).json?.data?.rows ?? []).filter((p) => p.description !== 'Poin awal E2E');
  const referral = (await apiAs(token, 'GET', '/v1/buyer/points?point_type=0')).json?.data?.rows ?? [];
  console.log(`   referee history: ${history.map((p) => `${p.point_type}:${p.amount}`).join(', ')}; referral tab ${referral.length}`);
  const want = [`0:${setting.referee_points}`, ...(spent > 0 ? [`2:${-spent}`] : [])].sort().join(',');
  if (history.map((p) => `${p.point_type}:${p.amount}`).sort().join(',') !== want || referral.length !== 1
    || history.some((p) => p.transaction_id !== id)) throw new Error('the referee points history is wrong');
  const badType = await apiAs(token, 'GET', '/v1/buyer/points?point_type=9');
  if (badType.status !== 400 || badType.json?.message !== 'point_type: not found') throw new Error(`point_type 9: ${badType.status}`);
  const referrerRow = sql(`SELECT point_type, amount FROM points WHERE transaction_id = '${id}' AND user_id = (SELECT id FROM users WHERE username = 'rina')`);
  if (referrerRow !== `0|${setting.referrer_points_slots[0]}`) throw new Error(`referrer points row: ${referrerRow}`);
  const referrerAfter = Number(sql(`SELECT COALESCE(points, 0) FROM users WHERE username = 'rina'`));
  console.log(`   referrer points: ${referrerBefore} -> ${referrerAfter}`);
  if (referrerAfter - referrerBefore !== setting.referrer_points_slots[0]) throw new Error('the referrer did not gain referrer_points');
}, { needs: ["notifications API: drafts, photo, send", "photo entity: remaining checks (API)", "settings: referral slots must add up"] });

step('points: shopping points accumulate once a period is over (CLI)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const days = Number(sql(`SELECT points_accumulation_window_in_days FROM setting`));
  // the referee's completed transaction, moved back so that its period is over
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  const completedAt = BigInt(Date.now() - (days + 2) * 86400000) * 1000000n;
  // and big enough to earn shopping points under the seeded caps
  sql(`UPDATE transactions SET completed_at = ${completedAt}, revised_shopping_cost = 250000 WHERE user_id = '${buyer}' AND status = 7`);
  const cost = Number(sql(`SELECT SUM(revised_shopping_cost) FROM transactions WHERE user_id = '${buyer}' AND status = 7`));
  const want = Number(sql(`SELECT COALESCE(MAX(earned_points), 0) FROM point_earning_caps WHERE record_status = 0 AND shopping_cost @> ${cost}::bigint`));
  const before = Number(sql(`SELECT COALESCE(points, 0) FROM users WHERE id = '${buyer}'`));
  const accumulate = () => run('./laukpauk', ['transaction', 'accumulate_points'], { cwd: BACKEND_DIR }).toString();
  accumulate();
  accumulate(); // a period is counted once
  const earnings = sql(`SELECT count(*), SUM(amount), MIN(end_date - start_date) / 86400000000000 FROM point_earnings WHERE user_id = '${buyer}'`);
  const after = Number(sql(`SELECT COALESCE(points, 0) FROM users WHERE id = '${buyer}'`));
  const rewardRows = sql(`SELECT count(*), COALESCE(SUM(amount), 0) FROM points WHERE user_id = '${buyer}' AND point_type = 1 AND description <> 'Poin awal E2E'`);
  console.log(`   shopping cost ${cost} -> ${want} points; point_earnings count|sum|days ${earnings}; points ${before} -> ${after}; reward rows ${rewardRows}`);
  if (want < 1 || !earnings.startsWith(`1|${want}|${days}`) || after - before !== want || rewardRows !== (want > 0 ? `1|${want}` : '0|0')) throw new Error('shopping points were not accumulated once');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('buyer history: Terakhir dilihat and Beli lagi (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const b64 = (t) => Buffer.from(t).toString('base64');
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: b64('rahasia123') })).json.data.id_token;
  // the referral step's order, completed by the seller, is a purchase
  const bought = sql(`SELECT DISTINCT i.product_id FROM transaction_items i JOIN transactions t ON t.id = i.transaction_id
    JOIN users u ON u.id = t.user_id WHERE u.username = 'tamuref' AND t.status = 7`).split('\n').filter(Boolean);
  const again = await apiAs(token, 'GET', '/v1/buyer/products/buy_again');
  console.log(`   buy_again: ${again.status} ${(again.json?.data?.rows ?? []).map((p) => p.name).join(', ')}`);
  if (again.status !== 200 || bought.length === 0 || !bought.every((id) => again.json.data.rows.some((p) => p.id === id))) throw new Error('buy_again lacks the completed order');
  if (again.json.data.rows.some((p) => 'cost_price' in p && p.cost_price !== undefined && p.cost_price !== 0)) throw new Error('cost prices shown');
  if (sql(`SELECT purchases FROM product_purchases WHERE product_id = '${bought[0]}' AND user_id = (SELECT id FROM users WHERE username = 'tamuref')`) !== '1') throw new Error('purchase not counted once');
  // views: two products, the first viewed twice, then the second; the last viewed comes first
  const [a, b] = sql(`SELECT id FROM products WHERE record_status = 0 AND ready_stock ORDER BY id LIMIT 2`).split('\n');
  for (const id of [a, a, b]) {
    const r = await apiAs(token, 'POST', `/v1/buyer/products/${id}/views`);
    if (r.status !== 204) throw new Error(`view: ${r.status} ${r.json?.message}`);
  }
  const unknown = await apiAs(token, 'POST', '/v1/buyer/products/01a00000-0000-7000-8000-000000000000/views');
  const guest = await apiAs(null, 'POST', `/v1/buyer/products/${a}/views`);
  if (unknown.status !== 404 || guest.status !== 401) throw new Error(`unknown product ${unknown.status}, guest ${guest.status}`);
  if (sql(`SELECT views FROM product_views WHERE product_id = '${a}' AND user_id = (SELECT id FROM users WHERE username = 'tamuref')`) !== '2') throw new Error('views not counted');
  const viewed = await apiAs(token, 'GET', '/v1/buyer/products/recently_viewed?limit=1');
  console.log(`   recently_viewed?limit=1: ${viewed.status} ${(viewed.json?.data?.rows ?? []).map((p) => p.id).join(', ')}`);
  if (viewed.status !== 200 || viewed.json.data.rows.length !== 1 || viewed.json.data.rows[0].id !== b) throw new Error('recently_viewed order or limit');
  // the detail stays public
  if ((await apiAs(null, 'GET', `/v1/buyer/products/${a}`)).status !== 200) throw new Error('the product detail needs no sign-in');
  const cleared = await apiAs(token, 'DELETE', '/v1/buyer/products/recently_viewed');
  const after = await apiAs(token, 'GET', '/v1/buyer/products/recently_viewed');
  if (cleared.status !== 204 || after.json?.data?.rows?.length !== 0) throw new Error('recently_viewed not cleared');
  await apiAs(token, 'POST', `/v1/buyer/products/${a}/views`); // for the account deletion step
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)", "buyer product search ranks by relevance, tolerates typos and sorts (API)"] });

step('signed-in buyers: familiar products first, and a search history (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const b64 = (t) => Buffer.from(t).toString('base64');
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: b64('rahasia123') })).json.data.id_token;
  const bought = sql(`SELECT product_id FROM product_purchases WHERE user_id = (SELECT id FROM users WHERE username = 'tamuref')`).split('\n').filter(Boolean);
  const list = async (t, q = '') => {
    const r = await apiAs(t, 'GET', `/v1/buyer/products?limit=100${q}`);
    if (r.status !== 200) throw new Error(`list: ${r.status} ${r.json?.message}`);
    return (r.json?.data?.rows ?? []).map((p) => p.id);
  };
  const guest = await list(null);
  const mine = await list(token);
  const stale = await list('not-a-jwt');
  console.log(`   first product: guest ${guest[0]}, signed in ${mine[0]} (bought ${bought.join(', ')})`);
  if (!bought.includes(mine[0])) throw new Error('a bought product is not first for its buyer');
  if (guest.join() !== stale.join()) throw new Error('an invalid token is not a guest');
  if ([...guest].sort().join() !== [...mine].sort().join()) throw new Error('personalization changed the products, not only their order');
  const explicit = await list(token, '&sort_by=id:desc');
  if (explicit.join() !== guest.join()) throw new Error('an explicit sort_by is personalized');
  // listing with q keeps nothing (the app searches while typing); a submitted search is posted: normalized, counted
  await list(token, '&q=bay');
  const keep = (keyword) => apiAs(token, 'POST', '/v1/buyer/search_histories', { keyword });
  if ((await keep('bayam')).status !== 200) throw new Error('keep a search');
  await keep('  BAYAM ');
  const posted = await keep('kangkung');
  if ((await keep('   ')).status !== 400 || (await apiAs(null, 'POST', '/v1/buyer/search_histories', { keyword: 'x' })).status !== 401) throw new Error('blank or guest search kept');
  if (posted.json?.data?.rows?.[0]?.keyword !== 'kangkung') throw new Error('POST answers the history');
  const history = await apiAs(token, 'GET', '/v1/buyer/search_histories');
  const rows = history.json?.data?.rows ?? [];
  console.log(`   history: ${rows.map((h) => `${h.keyword}×${h.searches}`).join(', ')}`);
  if (history.status !== 200 || rows[0]?.keyword !== 'kangkung' || rows.find((h) => h.keyword === 'bayam')?.searches !== 2 || rows.some((h) => h.keyword === 'bay')) throw new Error('search history');
  const other = await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  const otherToken = other.json?.data?.id_token;
  if (otherToken && (await apiAs(otherToken, 'DELETE', `/v1/buyer/search_histories/${rows[0].id}`)).status !== 404) throw new Error("another buyer's search deleted");
  if ((await apiAs(token, 'DELETE', `/v1/buyer/search_histories/${rows[0].id}`)).status !== 204) throw new Error('delete one');
  if ((await apiAs(token, 'GET', '/v1/buyer/search_histories')).json.data.rows.some((h) => h.keyword === 'kangkung')) throw new Error('deleted search still listed');
  if ((await apiAs(token, 'DELETE', '/v1/buyer/search_histories')).status !== 204) throw new Error('clear');
  if ((await apiAs(token, 'GET', '/v1/buyer/search_histories')).json.data.rows.length !== 0) throw new Error('not cleared');
  if ((await apiAs(null, 'GET', '/v1/buyer/search_histories')).status !== 401) throw new Error('history without a JWT');
}, { needs: ["photo entity: remaining checks (API)", "buyer product search ranks by relevance, tolerates typos and sorts (API)", "search misses become synonyms in the seller app", "account locking after too many failed sign-ins", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('popularity: orders of the last 30 days, the Terlaris sort and the relevance tie-break (API)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const cli = (...args) => new Promise((resolve, reject) => childProcess.execFile('./laukpauk', args, { cwd: BACKEND_DIR },
    (error, stdout, stderr) => (error ? reject(new Error(`${args.join(' ')}: ${error.code} ${stderr}`)) : resolve(`${stdout}${stderr}`))));
  const want = sql(`SELECT i.product_id || '|' || COUNT(DISTINCT t.id) FROM transaction_items i JOIN transactions t ON t.id = i.transaction_id
    WHERE t.status = 7 AND t.completed_at >= ${(Date.now() - 30 * 864e5) * 1e6} AND NOT i.out_of_stock AND i.revised_quantity > 0
    GROUP BY i.product_id ORDER BY 1`).split('\n').filter(Boolean);
  const out = await cli('product', 'popularity');
  const got = sql(`SELECT id || '|' || orders_30_days FROM products WHERE orders_30_days > 0 ORDER BY 1`).split('\n').filter(Boolean);
  console.log(`   popularity: ${got.length} products with orders (${out.match(/popularity of \d+ products/)?.[0]})`);
  if (want.length === 0 || got.join() !== want.join()) throw new Error(`popularity ${got.join()} vs ${want.join()}`);
  // an order completed more than 30 days ago doesn't count, and a stale count goes back to 0
  const [top] = want[0].split('|');
  sql(`UPDATE products SET orders_30_days = 99 WHERE id = (SELECT id FROM products WHERE orders_30_days = 0 AND record_status = 0 LIMIT 1)`);
  await cli('product', 'popularity');
  if (sql(`SELECT count(*) FROM products WHERE orders_30_days = 99`) !== '0') throw new Error('a stale count stayed');
  const r = await apiAs(null, 'GET', '/v1/buyer/products?limit=100&sort_by=orders_30_days:desc');
  const rows = r.json?.data?.rows ?? [];
  console.log(`   Terlaris: ${rows.slice(0, 3).map((p) => `${p.name}:${p.orders_30_days}`).join(', ')}`);
  if (r.status !== 200 || rows.some((p, i) => i > 0 && p.orders_30_days > rows[i - 1].orders_30_days) || !rows.some((p) => p.id === top && p.orders_30_days > 0)) throw new Error('sort_by=orders_30_days');
}, { needs: ["photo entity: remaining checks (API)", "completes a transaction"] });

step('Sering dibeli bersamaan: pairs of completed orders on the product detail and for the cart (API)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const cli = (...args) => new Promise((resolve, reject) => childProcess.execFile('./laukpauk', args, { cwd: BACKEND_DIR },
    (error, stdout, stderr) => (error ? reject(new Error(`${args.join(' ')}: ${error.code} ${stderr}`)) : resolve(`${stdout}${stderr}`))));
  const cols = (table) => sql(`SELECT string_agg(quote_ident(column_name), ', ' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_name = '${table}' AND is_generated = 'NEVER'`);
  // two more completed orders like the referral step's, each also holding a second product
  const [source, p] = sql(`SELECT t.id || '|' || i.product_id FROM transactions t JOIN transaction_items i ON i.transaction_id = t.id
    JOIN users u ON u.id = t.user_id WHERE u.username = 'tamuref' AND t.status = 7 LIMIT 1`).split('|');
  // the second product: Kangkung Cabut (search step), given a variant copied from the first product's
  const q = sql(`SELECT id FROM products WHERE name = 'Kangkung Cabut' AND record_status = 0 LIMIT 1`);
  const vc = cols('product_variants');
  const qVariant = sql(`INSERT INTO product_variants (${vc}) SELECT ${vc} FROM (SELECT (jsonb_populate_record(v, jsonb_build_object('id', uuidv7(), 'product_id', '${q}'))).*
    FROM product_variants v WHERE v.product_id = '${p}' ORDER BY v.id LIMIT 1) x RETURNING id`).split('\n')[0];
  if (!q || !qVariant) throw new Error('no second product with a variant');
  sql(`UPDATE products SET ready_stock = true WHERE id = '${q}'`);
  const tc = cols('transactions'), ic = cols('transaction_items');
  const cc = cols('carts');
  for (const n of [1, 2]) {
    // each transaction has its own cart (unique), a copy without a buyer (one cart a buyer); no money moves in
    // these copies (the wallet and points checks count the buyer's rows)
    const cart = sql(`INSERT INTO carts (${cc}) SELECT ${cc} FROM (SELECT (jsonb_populate_record(c, jsonb_build_object('id', uuidv7(), 'user_id', null))).* FROM carts c
      WHERE c.id = (SELECT cart_id FROM transactions WHERE id = '${source}')) x RETURNING id`).split('\n')[0];
    const t = sql(`INSERT INTO transactions (${tc}) SELECT ${tc} FROM (SELECT (jsonb_populate_record(t, jsonb_build_object('id', uuidv7(), 'cart_id', '${cart}',
      'payment_reference', null, 'payment_notification_id', null,
      'wallet_discounted', false, 'wallet_amount', 0, 'wallet_discount', 0, 'points_discounted', false, 'points_discount', 0,
      'referrer_id', null, 'referral_code', '', 'referrer_points', 0, 'referee_points', 0, 'revision_refund', 0,
      'cancellation_refund', 0, 'points_refund', 0,
      'reference_number', t.reference_number || 'BT${n}', 'completed_at', ${Date.now() * 1e6}))).* FROM transactions t WHERE t.id = '${source}') x RETURNING id`).split('\n')[0];
    sql(`INSERT INTO transaction_items (${ic}) SELECT ${ic} FROM (SELECT (jsonb_populate_record(i, jsonb_build_object('id', uuidv7(), 'transaction_id', '${t}'))).* FROM transaction_items i WHERE i.transaction_id = '${source}') x`);
    sql(`INSERT INTO transaction_items (${ic}) SELECT ${ic} FROM (SELECT (jsonb_populate_record(i, jsonb_build_object('id', uuidv7(), 'transaction_id', '${t}',
      'product_id', '${q}', 'product_variant_id', '${qVariant}', 'out_of_stock', false, 'revised_quantity', 1, 'quantity', 1))).* FROM transaction_items i WHERE i.transaction_id = '${source}' LIMIT 1) x`);
  }
  const out = await cli('product', 'pairs');
  const stored = sql(`SELECT product_id || '>' || paired_product_id || ':' || orders || ':' || score FROM product_pairs ORDER BY 1`);
  console.log(`   ${out.match(/pairs of \d+ products/)?.[0]}: ${stored.replace(/\n/g, ', ')}`);
  if (sql(`SELECT orders FROM product_pairs WHERE product_id = '${p}' AND paired_product_id = '${q}'`) !== '2') throw new Error('pair p>q not counted');
  const detail = await apiAs(null, 'GET', `/v1/buyer/products/${p}`);
  const together = (detail.json?.data?.bought_together ?? []).map((x) => x.id);
  if (detail.status !== 200 || together[0] !== q || together.includes(p)) throw new Error(`bought_together of the detail: ${together.join()}`);
  const cart = await apiAs(null, 'GET', `/v1/buyer/products/bought_together?product_ids=${q}`);
  const both = await apiAs(null, 'GET', `/v1/buyer/products/bought_together?product_ids=${p},${q}`);
  const bad = await apiAs(null, 'GET', '/v1/buyer/products/bought_together?product_ids=nope');
  console.log(`   cart [q]: ${(cart.json?.data?.rows ?? []).map((x) => x.id === p ? 'p' : x.id).join()}; cart [p,q]: ${both.json?.data?.rows?.length}; bad ${bad.status}`);
  if (cart.json?.data?.rows?.[0]?.id !== p || both.json?.data?.rows?.length !== 0 || bad.status !== 400) throw new Error('bought_together for the cart');
}, { needs: ["photo entity: remaining checks (API)", "buyer product search ranks by relevance, tolerates typos and sorts (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('Untuk Anda: paired and similar to what the buyer bought and viewed, then the most bought (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const b64 = (t) => Buffer.from(t).toString('base64');
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: b64('rahasia123') })).json.data.id_token;
  const me = `(SELECT id FROM users WHERE username = 'tamuref')`;
  const seeds = sql(`SELECT product_id FROM product_purchases WHERE user_id = ${me} UNION SELECT product_id FROM product_views WHERE user_id = ${me}`).split('\n').filter(Boolean);
  const paired = sql(`SELECT paired_product_id FROM product_pairs WHERE product_id IN (SELECT product_id FROM product_purchases WHERE user_id = ${me}) ORDER BY score DESC LIMIT 1`);
  const r = await apiAs(token, 'GET', '/v1/buyer/products/for_you?limit=5');
  const rows = r.json?.data?.rows ?? [];
  console.log(`   for_you: ${r.status} ${rows.map((p) => p.name).join(', ')} (paired ${paired}, ${seeds.length} seeds)`);
  if (r.status !== 200 || rows.length === 0 || rows.length > 5) throw new Error('for_you');
  if (!seeds.includes(paired) && rows[0].id !== paired) throw new Error('the paired product is not first');
  if (rows.some((p) => seeds.includes(p.id) || !p.ready_stock)) throw new Error('a seed or an out-of-stock product');
  if (new Set(rows.map((p) => p.id)).size !== rows.length) throw new Error('a product twice');
  if ((await apiAs(null, 'GET', '/v1/buyer/products/for_you')).status !== 401) throw new Error('for_you without a JWT');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)", "Sering dibeli bersamaan: pairs of completed orders on the product detail and for the cart (API)", "buyer history: Terakhir dilihat and Beli lagi (API)"] });

step('receive: a buyer confirms or complains, auto-complete skips the complaint, the seller cancels it', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  // three shipped orders of the buyer, copied from a seeded one and shipped long enough ago to be completed automatically
  const columns = sql(`SELECT string_agg(column_name, ', ' ORDER BY ordinal_position) FROM information_schema.columns
    WHERE table_name = 'transactions' AND is_generated = 'NEVER' AND column_name NOT IN ('id', 'reference_number', 'user_id', 'cart_id', 'status', 'sub_status',
      'shipped_at', 'payment_request_id', 'payment_token_id', 'payment_id')`);
  const shippedAt = BigInt(Date.now() - 2 * 86400000) * 1000000n;
  const [plain, complained, untouched] = ['LP26334101RCV1', 'LP26334102RCV2', 'LP26334103RCV3'].map((ref) => sql(`WITH cart AS (
      INSERT INTO carts (created_at, updated_at) VALUES (${shippedAt}, ${shippedAt}) RETURNING id)
    INSERT INTO transactions (reference_number, user_id, cart_id, status, sub_status, shipped_at, ${columns})
    SELECT '${ref}', (SELECT id FROM users WHERE username = 'tamuref'), (SELECT id FROM cart), 4, 4, ${shippedAt}, ${columns}
    FROM transactions WHERE reference_number = 'LP26334001E2E1' RETURNING id`).split('\n')[0]);
  const received = await apiAs(token, 'PUT', `/v1/buyer/transactions/${plain}/receive`, {});
  const again = await apiAs(token, 'PUT', `/v1/buyer/transactions/${plain}/receive`, { complaint: 'Telat' });
  const complaint = await apiAs(token, 'PUT', `/v1/buyer/transactions/${complained}/receive`, { complaint: '  Tahu hancur  ' });
  console.log(`   receive: ${received.status} ${received.json?.message} (sub ${received.json?.data?.sub_status}); again: ${again.status}; complaint: ${complaint.status} ${complaint.json?.message} (sub ${complaint.json?.data?.sub_status}, "${complaint.json?.data?.complaint}")`);
  if (received.status !== 200 || received.json.data.sub_status !== 5 || !received.json.data.received_at || received.json.data.complaint !== null) throw new Error('a plain receipt was not saved');
  if (again.status !== 404) throw new Error('a confirmed order was confirmed again');
  if (complaint.status !== 200 || complaint.json.data.sub_status !== 6 || complaint.json.data.complaint !== 'Tahu hancur') throw new Error('the complaint was not saved');
  // auto-complete completes the received and the untouched orders, not the complained one
  execFileSync('./laukpauk', ['transaction', 'autocomplete'], { cwd: BACKEND_DIR });
  const states = [plain, complained, untouched].map((id) => sql(`SELECT status || '/' || sub_status FROM transactions WHERE id = '${id}'`)).join(' ');
  console.log(`   after autocomplete: ${states}`);
  if (states !== '7/7 4/6 7/7') throw new Error('auto-complete did not skip only the complaint');
  // the seller sees the complaint and cancels the order after talking to the buyer
  await page.goto(`${APP}#/transactions/${complained}`);
  await page.locator('.alert-danger', { hasText: 'Tahu hancur' }).waitFor();
  await page.getByRole('button', { name: 'Tandai selesai' }).waitFor();
  await page.getByRole('button', { name: 'Batalkan pesanan' }).click();
  await modal().getByRole('button', { name: 'Batalkan pesanan' }).click();
  await toast('Pesanan dibatalkan.');
  const cancelled = sql(`SELECT status, sub_status, cancelled_by IS NOT NULL, cancellation_reason IS NULL, complaint FROM transactions WHERE id = '${complained}'`);
  console.log(`   cancelled: ${cancelled}`);
  if (cancelled !== '8|8|t|t|Tahu hancur') throw new Error('the complained order was not cancelled');
}, { needs: ["referral: the referee gets referee_points when the transaction completes (API)"] });

step('wallet: spending, refunds and revision refunds are recorded, and balances match their rows (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  // the referral order spent wallet and points when it was created, recorded once (not again when it completed)
  const [referral, walletDiscount, pointsDiscount] = sql(`SELECT id, wallet_discount, points_discount FROM transactions
    WHERE user_id = '${buyer}' AND referee_points > 0`).split('|');
  const spent = sql(`SELECT
    (SELECT string_agg(amount::text, ',') FROM wallets WHERE transaction_id = '${referral}' AND wallet_transfer_type = 0),
    (SELECT string_agg(amount::text, ',') FROM points WHERE transaction_id = '${referral}' AND point_type = 2)`);
  console.log(`   referral order: wallet_discount ${walletDiscount}, points_discount ${pointsDiscount}; rows ${spent}`);
  if (spent !== `${Number(walletDiscount) > 0 ? -walletDiscount : ''}|${Number(pointsDiscount) > 0 ? -pointsDiscount : ''}`) throw new Error('the spending was not recorded once');
  // the auto-completed orders' revision refunds went to the wallet
  const revisions = sql(`SELECT string_agg((w.amount = t.revision_refund AND t.revision_refund > 0)::int::text, '' ORDER BY t.reference_number)
    FROM wallets w JOIN transactions t ON t.id = w.transaction_id
    WHERE w.wallet_transfer_type = 2 AND t.reference_number IN ('LP26334101RCV1', 'LP26334103RCV3')`);
  console.log(`   revision refunds: ${revisions}`);
  if (revisions !== '11') throw new Error('the revision refunds were not recorded');
  // a paid order: the cancellation reason is required, and the cancellation gives the payment back once
  const columns = sql(`SELECT string_agg(column_name, ', ' ORDER BY ordinal_position) FROM information_schema.columns
    WHERE table_name = 'transactions' AND is_generated = 'NEVER' AND column_name NOT IN ('id', 'reference_number', 'user_id', 'cart_id', 'status', 'sub_status',
      'paid_at', 'payment_amount', 'payment_request_id', 'payment_token_id', 'payment_id', 'wallet_discount', 'points_discount', 'created_at')`);
  const now = BigInt(Date.now()) * 1000000n;
  const paid = sql(`WITH cart AS (INSERT INTO carts (created_at, updated_at) VALUES (${now}, ${now}) RETURNING id)
    INSERT INTO transactions (reference_number, user_id, cart_id, status, sub_status, paid_at, payment_amount, wallet_discount, points_discount, created_at, ${columns})
    SELECT 'LP26334201WLT1', '${buyer}', (SELECT id FROM cart), 1, 1, ${now}, 50000, 0, 0, ${now - 86400000000000n}, ${columns}
    FROM transactions WHERE reference_number = 'LP26334001E2E1' RETURNING id`).split('\n')[0];
  const walletBefore = Number(sql(`SELECT wallet FROM users WHERE id = '${buyer}'`));
  const noReason = await apiAs(token, 'PUT', `/v1/buyer/transactions/${paid}/cancel`, { reason: '  ' });
  const requested = await apiAs(token, 'PUT', `/v1/buyer/transactions/${paid}/cancel`, { reason: 'Salah alamat' });
  let cancelled = requested;
  if (requested.json?.data?.status !== 8) {
    cancelled = await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${paid}/cancel`);
    if (cancelled.status !== 200) throw new Error(`approve: ${cancelled.status} ${cancelled.json?.message}`);
  }
  const again = await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${paid}/cancel`);
  const refunds = sql(`SELECT count(*), SUM(amount) FROM wallets WHERE transaction_id = '${paid}' AND wallet_transfer_type = 1`);
  const walletAfter = Number(sql(`SELECT wallet FROM users WHERE id = '${buyer}'`));
  console.log(`   paid order: empty reason ${noReason.status} ${noReason.json?.message}; request ${requested.status} (status ${requested.json?.data?.status}); again ${again.status}; refunds ${refunds}; wallet ${walletBefore} -> ${walletAfter}`);
  if (noReason.status !== 400 || noReason.json?.message !== 'reason: is required') throw new Error('an empty cancellation reason was accepted');
  if (requested.status !== 200 || again.status !== 404 || refunds !== '1|50000' || walletAfter - walletBefore !== 50000) throw new Error('the payment was not given back once');
  // the order shows what its cancellation gave back, from its ledger rows: in the cancel response and the buyer's detail
  const detail = (await apiAs(token, 'GET', `/v1/buyer/transactions/${paid}`)).json?.data;
  console.log(`   refund fields: cancel response ${cancelled.json?.data?.cancellation_refund}/${cancelled.json?.data?.points_refund}; detail ${detail?.cancellation_refund}/${detail?.points_refund} revision ${detail?.revision_refund}`);
  if (cancelled.json?.data?.cancellation_refund !== 50000 || cancelled.json?.data?.points_refund !== 0) throw new Error('the cancel response does not show the refund');
  if (detail?.cancellation_refund !== 50000 || detail?.points_refund !== 0 || typeof detail?.revision_refund !== 'number' || 'refund_amount' in detail) throw new Error('the detail does not show the refund');
  // the seller app shows it in the order's breakdown
  await page.goto(`${APP}#/transactions/${paid}`);
  await page.locator('dt', { hasText: 'Dikembalikan ke dompet pembeli' }).waitFor();
  // every order of the buyer's list matches its own ledger rows (the referral order's points too, when it was cancelled)
  const list = (await apiAs(token, 'GET', '/v1/buyer/transactions?limit=100')).json?.data?.rows ?? [];
  const ledger = Object.fromEntries(sql(`SELECT t.id,
      (SELECT COALESCE(SUM(amount), 0) FROM wallets w WHERE w.transaction_id = t.id AND w.wallet_transfer_type = 1),
      (SELECT COALESCE(SUM(amount), 0) FROM points p WHERE p.transaction_id = t.id AND p.point_type = 3), t.revision_refund
    FROM transactions t WHERE t.user_id = '${buyer}'`).split('\n').map((l) => { const [id, ...v] = l.split('|'); return [id, v.map(Number)]; }));
  const off = list.filter((t) => JSON.stringify([t.cancellation_refund, t.points_refund, t.revision_refund]) !== JSON.stringify(ledger[t.id]));
  console.log(`   list: ${list.length} orders, ${off.length} off their ledger`);
  if (!list.length || off.length) throw new Error(`orders off their ledger: ${JSON.stringify(off.map((t) => [t.reference_number, t.cancellation_refund, t.points_refund, ledger[t.id]]))}`);
  // the history: newest first, with reference numbers, filtered by type
  const all = await apiAs(token, 'GET', '/v1/buyer/wallets?limit=10');
  const refundsOnly = await apiAs(token, 'GET', '/v1/buyer/wallets?wallet_transfer_type=1');
  const first = all.json?.data?.rows?.[0];
  console.log(`   history: ${all.status} rows ${all.json?.data?.rows?.length}, first ${first?.wallet_transfer_type} ${first?.amount} ${first?.transaction_reference_number} "${first?.description}"; refunds only ${refundsOnly.json?.data?.rows?.map((r) => r.wallet_transfer_type)}`);
  if (all.status !== 200 || first?.transaction_reference_number !== 'LP26334201WLT1' || first?.amount !== 50000) throw new Error('the wallet history does not list the refund first');
  if (!refundsOnly.json?.data?.rows?.length || refundsOnly.json.data.rows.some((r) => r.wallet_transfer_type !== 1)) throw new Error('the type filter does not work');
  if ((await apiAs(token, 'GET', '/v1/buyer/wallets?wallet_transfer_type=9')).status !== 400) throw new Error('an unknown type was accepted');
  // every buyer's wallet and points are the sums of their rows
  const mismatches = sql(`SELECT count(*) FROM users u WHERE COALESCE(u.wallet, 0) <> (SELECT COALESCE(SUM(amount), 0) FROM wallets w WHERE w.user_id = u.id)
    OR COALESCE(u.points, 0) <> (SELECT COALESCE(SUM(amount), 0) FROM points p WHERE p.user_id = u.id AND p.record_status = 0)`);
  const details = sql(`SELECT string_agg(username || ':' || COALESCE(wallet, 0) || '/' || COALESCE(points, 0), ' ') FROM users WHERE wallet <> 0 OR points <> 0`);
  console.log(`   balances: ${mismatches} mismatches (${details})`);
  // and every order keeps what its cancellation gave back as its own rows add up to
  const refundsOff = sql(`SELECT count(*) FROM transactions t
    WHERE t.cancellation_refund <> (SELECT COALESCE(SUM(amount), 0) FROM wallets w WHERE w.transaction_id = t.id AND w.wallet_transfer_type = 1)
      OR t.points_refund <> (SELECT COALESCE(SUM(amount), 0) FROM points p WHERE p.transaction_id = t.id AND p.point_type = 3)`);
  const refunded = sql(`SELECT string_agg(reference_number || ':' || cancellation_refund || '/' || points_refund, ' ') FROM transactions WHERE cancellation_refund > 0 OR points_refund > 0`);
  console.log(`   order refunds: ${refundsOff} off their rows (${refunded})`);
  if (refundsOff !== '0') throw new Error('an order refund does not match its rows');
  if (mismatches !== '0') throw new Error('a balance does not match its rows');
}, { needs: ["receive: a buyer confirms or complains, auto-complete skips the complaint, the seller cancels it", "photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)", "processes a transaction with a revision"] });

step('payouts: a buyer asks, the seller rejects then transfers, and the wallet follows (API + UI)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  const wallet = () => Number(sql(`SELECT wallet FROM users WHERE id = '${buyer}'`));
  const bank = { bank_name: 'BCA', bank_account_number: '123 4567 890', bank_account_holder: 'Tamu Referal', note: 'Untuk belanja' };
  const minimum = Number(sql(`SELECT minimum_payout_amount FROM setting`));
  const tooLittle = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, amount: minimum - 1 });
  const badAccount = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, bank_account_number: '12a4', amount: minimum });
  console.log(`   minimum ${minimum}: ${tooLittle.status} ${tooLittle.json?.message}; bad account: ${badAccount.status} ${badAccount.json?.message}`);
  if (tooLittle.status !== 422 || badAccount.status !== 400) throw new Error('an invalid payout was accepted');
  // a request takes the amount from the wallet now; a second one waits for the first
  let before = wallet();
  const first = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, amount: 60000 });
  const second = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, amount: 60000 });
  const row = sql(`SELECT amount, wallet_transfer_type FROM wallets WHERE payout_id = '${first.json?.data?.id}'`);
  console.log(`   request: ${first.status} ${first.json?.data?.bank_account_number} status ${first.json?.data?.status}; second: ${second.status} ${second.json?.message}; wallet ${before} -> ${wallet()}; row ${row}`);
  if (first.status !== 201 || first.json.data.bank_account_number !== '1234567890' || before - wallet() !== 60000 || row !== '-60000|3') throw new Error('the payout did not take the wallet');
  if (second.status !== 422 || second.json?.message !== 'payout: a pending one exists') throw new Error('a second pending payout was accepted');
  // the seller rejects it in the app: the amount comes back
  await page.goto(`${APP}#/payouts`);
  await page.locator('td', { hasText: 'Tamu Referal' }).first().waitFor();
  await page.getByRole('button', { name: 'Tolak' }).first().click();
  await modal().getByLabel('Alasan').fill('Nama pemilik rekening tidak cocok');
  await modal().getByRole('button', { name: 'Tolak' }).click();
  await toast('Penarikan ditolak.');
  const rejected = sql(`SELECT status, rejection_reason, reviewed_by IS NOT NULL FROM payouts WHERE id = '${first.json.data.id}'`);
  const back = sql(`SELECT amount FROM wallets WHERE payout_id = '${first.json.data.id}' AND wallet_transfer_type = 4`);
  console.log(`   rejected: ${rejected}; back ${back}; wallet ${wallet()}`);
  if (rejected !== '2|Nama pemilik rekening tidak cocok|t' || back !== '60000' || wallet() !== before) throw new Error('the rejection did not give the amount back');
  // a new request, transferred and approved with the bank's reference
  before = wallet();
  const third = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, amount: 70000 });
  await page.goto(`${APP}#/payouts?status=0`);
  await page.getByRole('button', { name: 'Sudah ditransfer' }).first().click();
  await modal().getByLabel('Nomor referensi transfer').fill('BCA-20261210-001');
  await modal().getByRole('button', { name: 'Sudah ditransfer' }).click();
  await toast('Penarikan ditandai sudah ditransfer.');
  const approved = sql(`SELECT status, transfer_reference, reviewed_at IS NOT NULL FROM payouts WHERE id = '${third.json?.data?.id}'`);
  const again = await page.evaluate(async ({ id }) => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const r = await fetch(`http://localhost:19000/v1/seller/payouts/${id}/reject`, { method: 'PUT', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ rejection_reason: 'x' }) });
    return r.status;
  }, { id: third.json?.data?.id });
  console.log(`   approved: ${approved}; reject afterwards ${again}; wallet ${before} -> ${wallet()}`);
  if (approved !== '1|BCA-20261210-001|t' || again !== 404 || before - wallet() !== 70000) throw new Error('the approval was not saved once');
  await page.goto(`${APP}#/payouts?status=1`);
  await page.locator('td', { hasText: 'BCA-20261210-001' }).waitFor();
  // more than the wallet is refused; the buyer's list shows both
  const tooMuch = await apiAs(token, 'POST', '/v1/buyer/payouts', { ...bank, amount: wallet() + 1 });
  const list = await apiAs(token, 'GET', '/v1/buyer/payouts');
  console.log(`   too much: ${tooMuch.status} ${tooMuch.json?.message}; list ${list.json?.data?.rows?.map((p) => p.status)}`);
  if (tooMuch.status !== 422 || tooMuch.json?.message !== 'amount: exceeds the wallet') throw new Error('more than the wallet was accepted');
  if (JSON.stringify(list.json?.data?.rows?.map((p) => p.status)) !== '[1,2]') throw new Error('the buyer list is wrong');
  const mismatches = sql(`SELECT count(*) FROM users u WHERE COALESCE(u.wallet, 0) <> (SELECT COALESCE(SUM(amount), 0) FROM wallets w WHERE w.user_id = u.id)`);
  if (mismatches !== '0') throw new Error('a wallet does not match its rows');
}, { needs: ["wallet: spending, refunds and revision refunds are recorded, and balances match their rows (API)"] });

step('notifications: each transaction event notifies the buyer or every seller, linked to the transaction', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellers = Number(sql(`SELECT count(*) FROM users WHERE role = 'seller' AND status = 'active'`));
  // event -> who was notified (the buyer; other sellers), for the orders earlier steps took through every change.
  // E2E1 and E2E2 were seeded as orders of the seller bigben, so their buyer is a seller too.
  const rows = sql(`SELECT n.params->>'event', t.reference_number, count(*) FILTER (WHERE n.user_id = t.user_id), count(*) FILTER (WHERE u.role = 'seller' AND n.user_id <> t.user_id),
      bool_and(n.link = 'transactions' AND n.link_id = t.id AND n.params->>'link' = '/transactions/' || t.id AND n.queued_at IS NOT NULL)
    FROM notifications n JOIN transactions t ON t.id = n.link_id JOIN users u ON u.id = n.user_id
    WHERE n.notification_type = 'transaction'
    GROUP BY 1, 2 ORDER BY 2, 1`).split('\n');
  console.log(`   ${sellers} sellers; ${rows.length} event rows:\n${rows.map((r) => `     ${r}`).join('\n')}`);
  const has = (event, ref, buyer, seller) => rows.includes(`${event}|${ref}|${buyer}|${seller}|t`);
  const expected = [
    ['processed', 'LP26334001E2E1', 1, 0], ['shipped', 'LP26334001E2E1', 1, 0], ['completed', 'LP26334001E2E1', 1, 0],
    ['received', 'LP26334101RCV1', 0, sellers], ['completed', 'LP26334101RCV1', 1, 0], ['auto_completed', 'LP26334101RCV1', 0, sellers],
    ['complained', 'LP26334102RCV2', 0, sellers], ['cancelled', 'LP26334102RCV2', 1, 0],
    ['auto_completed', 'LP26334103RCV3', 0, sellers],
    ['cancelled', 'LP26334002E2E2', 1, 0],
  ];
  const missing = expected.filter(([e, r, b, s]) => !has(e, r, b, s));
  if (missing.length) throw new Error(`missing notifications: ${JSON.stringify(missing)}`);
  // a paid order notified the sellers (the referral order was paid by the wallet when created)
  if (!rows.some((r) => r.startsWith('paid|') && r.endsWith(`|0|${sellers}|t`))) throw new Error('no paid notification');
  if (!rows.some((r) => r.startsWith('cancellation_requested|'))) console.log('   (no pending cancellation request in this run)');

  // every user's badge counter equals their queued, unread notifications
  const counterOff = () => sql(`SELECT count(*) FROM users u WHERE u.unread_notifications <> (SELECT count(*) FROM notifications n WHERE n.user_id = u.id AND n.queued_at IS NOT NULL AND n.read_at IS NULL)`);
  const off = counterOff();
  const counts = sql(`SELECT string_agg(name || ':' || unread_notifications, ' ' ORDER BY name) FROM users WHERE unread_notifications <> 0`);
  console.log(`   unread counters: ${off} off (${counts})`);
  if (off !== '0') throw new Error('an unread_notifications counter is off its notifications');
  // the seller's profile carries it; reading one notification takes one off, reading it again nothing
  const token = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const me = async () => (await apiAs(token, 'GET', '/v1/seller/users/me')).json?.data?.unread_notifications;
  const before = await me();
  const meID = (await apiAs(token, 'GET', '/v1/seller/users/me')).json?.data?.id;
  const unreadID = sql(`SELECT id FROM notifications WHERE user_id = '${meID}' AND queued_at IS NOT NULL AND read_at IS NULL ORDER BY created_at LIMIT 1`);
  const first = await apiAs(token, 'POST', `/v1/seller/notifications/${unreadID}/read`);
  const again = await apiAs(token, 'POST', `/v1/seller/notifications/${unreadID}/read`);
  const after = await me();
  console.log(`   seller badge ${before} -> ${after} (read ${first.status}, again ${again.status})`);
  if (typeof before !== 'number' || before < 1 || after !== before - 1 || counterOff() !== '0') throw new Error('reading did not take exactly one off');
}, { needs: ["photo entity: remaining checks (API)", "search misses become synonyms in the seller app", "receive: a buyer confirms or complains, auto-complete skips the complaint, the seller cancels it", "completes a transaction", "approves a cancellation"] });

step('notifications (buyer): list, filters, read one and read all, in step with the profile counter (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  const me = async () => (await apiAs(token, 'GET', '/v1/buyer/users/me')).json?.data?.unread_notifications;
  const list = async (query = '') => (await apiAs(token, 'GET', `/v1/buyer/notifications?limit=100${query}`)).json?.data;
  // a seller's draft to the buyer never shows (nor counts) until it is sent
  const draft = await apiAs(sellerToken, 'POST', '/v1/seller/notifications', { user_id: buyer, subject: 'Draf E2E', body: 'Belum dikirim' });
  const draftID = draft.json?.data?.id;
  // 12 more, already read (the unread counter is unchanged), so the cursor pages below span several pages
  sql(`INSERT INTO notifications (user_id, notification_type, subject, body, params, created_by, created_at, queued_at, sent_at, read_at)
    SELECT '${buyer}', 'other', 'Lama E2E ' || g, 'Sudah dibaca', '{}', '${buyer}', t, t, t, t
    FROM generate_series(1, 12) AS g, LATERAL (SELECT (extract(epoch FROM clock_timestamp()) * 1e9)::bigint AS t) AS now_ns`);
  const queued = Number(sql(`SELECT count(*) FROM notifications WHERE user_id = '${buyer}' AND queued_at IS NOT NULL`));
  const all = await list();
  const unreadBefore = await me();
  const unread = await list('&unread=true');
  const orders = await list('&notification_type=transaction');
  const bogus = await apiAs(token, 'GET', '/v1/buyer/notifications?notification_type=bogus');
  // cursor pages: following links.next from limit=10 gives every row once, newest first
  const paged = [];
  let nextURL = '/v1/buyer/notifications?limit=10';
  let pages = 0;
  while (nextURL && pages < 50) {
    const pageData = (await apiAs(token, 'GET', nextURL)).json?.data;
    paged.push(...(pageData?.rows ?? []));
    pages++;
    nextURL = pageData?.links?.next ? pageData.links.next.replace(/^https?:\/\/[^/]+/, '') : null;
  }
  const pagedIDs = paged.map((n) => n.id);
  const newestFirst = pagedIDs.every((id, i) => i === 0 || pagedIDs[i - 1] > id);
  console.log(`   cursor pages: ${pages} pages, ${paged.length} rows of ${queued}, distinct ${new Set(pagedIDs).size}, newest first ${newestFirst}`);
  if (paged.length !== queued || new Set(pagedIDs).size !== paged.length || !newestFirst) throw new Error('cursor pages are wrong');
  const badCursor = await apiAs(token, 'GET', '/v1/buyer/notifications?before_id=abc');
  if (badCursor.status !== 422) throw new Error(`an invalid before_id gave ${badCursor.status}`);
  console.log(`   draft ${draft.status}; list ${all?.rows?.length} of ${queued} queued; unread ${unread?.rows?.length} (profile ${unreadBefore}); transaction ${orders?.rows?.length}; bogus type ${bogus.status}`);
  if (draft.status !== 201 && draft.status !== 200) throw new Error(`draft: ${draft.status} ${draft.json?.message}`);
  if (all?.rows?.length !== queued || all.rows.some((n) => n.id === draftID || n.user_id !== buyer || !n.queued_at)) throw new Error('the list is not the buyer\'s queued notifications');
  if (unread?.rows?.length !== unreadBefore || unread.rows.some((n) => n.read_at)) throw new Error('unread=true does not match the profile counter');
  if (!orders?.rows?.length || orders.rows.some((n) => n.notification_type !== 'transaction') || bogus.status !== 422) throw new Error('the type filter is wrong');
  if ((await apiAs(token, 'GET', `/v1/buyer/notifications/${draftID}`)).status !== 404) throw new Error('a draft is readable');
  // reading one marks it read and takes one off; again, nothing; another user's is not found
  const one = unread.rows[0];
  const shown = await apiAs(token, 'GET', `/v1/buyer/notifications/${one.id}`);
  const afterOne = await me();
  const shownAgain = await apiAs(token, 'GET', `/v1/buyer/notifications/${one.id}`);
  const afterAgain = await me();
  const others = sql(`SELECT id FROM notifications WHERE user_id <> '${buyer}' AND queued_at IS NOT NULL LIMIT 1`);
  const foreign = await apiAs(token, 'GET', `/v1/buyer/notifications/${others}`);
  console.log(`   read one: ${shown.status} read_at ${Boolean(shown.json?.data?.read_at)}, profile ${unreadBefore} -> ${afterOne} -> ${afterAgain}; another user's ${foreign.status}`);
  if (shown.status !== 200 || !shown.json?.data?.read_at || afterOne !== unreadBefore - 1 || shownAgain.status !== 200 || afterAgain !== afterOne || foreign.status !== 404) throw new Error('reading one is wrong');
  // reading all takes the rest off
  const readAll = await apiAs(token, 'PUT', '/v1/buyer/notifications/read');
  const afterAll = await me();
  const left = (await list('&unread=true'))?.rows?.length;
  console.log(`   read all: ${readAll.status} read ${readAll.json?.data?.read}, profile ${afterAll}, unread left ${left}`);
  if (readAll.status !== 200 || readAll.json?.data?.read !== afterOne || afterAll !== 0 || left !== 0) throw new Error('reading all is wrong');
  await apiAs(sellerToken, 'DELETE', `/v1/seller/notifications/${draftID}`);
  const off = sql(`SELECT count(*) FROM users u WHERE u.unread_notifications <> (SELECT count(*) FROM notifications n WHERE n.user_id = u.id AND n.queued_at IS NOT NULL AND n.read_at IS NULL)`);
  if (off !== '0') throw new Error('an unread_notifications counter is off its notifications');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('notifications (seller app): the bell badge, the inbox, opening one and reading all', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const meID = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).user.id);
  const unread = () => Number(sql(`SELECT unread_notifications FROM users WHERE id = '${meID}'`));
  const start = unread();
  // the badge is read from the profile when the tab gets the focus back
  await page.goto(`${APP}#/transactions`);
  await page.evaluate(() => window.dispatchEvent(new Event('focus')));
  const badge = page.locator('#inboxBadge');
  await page.waitForFunction((n) => document.querySelector('#inboxBadge')?.textContent === String(n), start);
  // opening an unread one goes to its order and takes one off
  await page.goto(`${APP}#/inbox?unread=true`);
  const first = page.locator('#inbox [data-id]').first();
  await first.waitFor();
  await first.click();
  await page.waitForURL(/#\/transactions\//);
  await page.waitForFunction((n) => document.querySelector('#inboxBadge')?.textContent === String(n), start - 1);
  const afterOne = unread();
  // "Tandai semua dibaca" clears it
  await page.goto(`${APP}#/inbox`);
  await page.locator('#readAll').click();
  await page.waitForFunction(() => document.querySelector('#inboxBadge')?.classList.contains('d-none'));
  const afterAll = unread();
  console.log(`   seller badge ${start} -> ${afterOne} -> ${afterAll} (hidden ${await badge.evaluate((b) => b.classList.contains('d-none'))})`);
  if (afterOne !== start - 1 || afterAll !== 0) throw new Error('the seller badge did not follow');
}, { needs: ["photo entity: remaining checks (API)", "receive: a buyer confirms or complains, auto-complete skips the complaint, the seller cancels it"] });

step('profile: the seller edits their own profile and photo', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Profil' }).click();
  await modal().getByLabel('Nama').fill('Ben Pemilik');
  await modal().locator('input[type=file]').setInputFiles(PHOTO);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Profil disimpan.');
  await page.locator('#currentUser', { hasText: 'Ben Pemilik' }).waitFor();
  const token = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const me = (await apiAs(token, 'GET', '/v1/seller/users/me')).json?.data;
  console.log(`   seller profile: ${me?.name} @${me?.username} photo ${me?.photo}`);
  if (me?.name !== 'Ben Pemilik' || me?.username !== 'bigben' || !me?.photo?.endsWith('.webp')) throw new Error('the seller profile was not saved');
  // back to the old name, keeping the photo (an empty photo keeps it)
  const back = await apiAs(token, 'PUT', '/v1/seller/users/me', { name: 'Ben', username: 'bigben', photo: '' });
  if (back.status !== 200 || back.json?.data?.photo !== me.photo) throw new Error(`seller profile back: ${back.status} ${back.json?.message}`);
});

step('profile: a buyer edits their own profile and photo (API)', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const b64 = (t) => Buffer.from(t).toString('base64');
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: b64('rahasia123') })).json.data.id_token;
  const upload = (table) => page.evaluate(async ({ token, table, photo }) => {
    const bytes = Uint8Array.from(atob(photo), (ch) => ch.charCodeAt(0));
    const r = await fetch(`http://localhost:19000/v1/buyer/photos/${table}`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/png' }, body: bytes });
    return { status: r.status, json: await r.json().catch(() => null) };
  }, { token, table, photo: readPhoto(PHOTO).toString('base64') });
  const first = await upload('users');
  if (first.status !== 201) throw new Error(`buyer photo upload: ${first.status} ${first.json?.message}`);
  const other = await upload('products');
  if (other.status !== 422 || other.json?.message !== 'table_name: invalid') throw new Error(`buyer upload to products: ${other.status}`);
  const saved = await apiAs(token, 'PUT', '/v1/buyer/users/me', { name: 'Tamu Baru', username: 'tamuref', photo: first.json.data.filename });
  if (saved.status !== 200 || saved.json?.data?.name !== 'Tamu Baru' || saved.json?.data?.photo !== first.json.data.filename || saved.json?.data?.photo_url !== `http://localhost:19000/images/${first.json.data.filename}`) throw new Error(`buyer profile: ${saved.status} ${saved.json?.message}`);
  const second = await upload('users');
  const replaced = await apiAs(token, 'PUT', '/v1/buyer/users/me', { name: 'Tamu Baru', username: 'tamuref', photo: second.json.data.filename });
  const statuses = sql(`SELECT string_agg(record_status::text, ',' ORDER BY created_at) FROM photos WHERE filename IN ('${first.json.data.filename}', '${second.json.data.filename}')`);
  console.log(`   buyer photos: ${replaced.status}, record_status of first,second ${statuses}`);
  if (replaced.status !== 200 || statuses !== '1,0') throw new Error('the replaced buyer photo was not deleted');
  const me = (await apiAs(token, 'GET', '/v1/buyer/users/me')).json?.data?.photo_url;
  const signIn = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json?.data?.user?.photo_url;
  console.log(`   buyer photo URLs: me ${me}; sign_in ${signIn}`);
  if (me !== `http://localhost:19000/images/${second.json.data.filename}` || signIn !== me) throw new Error('buyer photo is not a full URL');
  // a photo the buyer didn't upload, a taken username, and a profile without a photo keeping it
  const sellerPhoto = sql(`SELECT photo FROM users WHERE username = 'bigben'`);
  const stolen = await apiAs(token, 'PUT', '/v1/buyer/users/me', { name: 'Tamu Baru', username: 'tamuref', photo: sellerPhoto });
  const taken = await apiAs(token, 'PUT', '/v1/buyer/users/me', { name: 'Tamu Baru', username: 'rina' });
  const kept = await apiAs(token, 'PUT', '/v1/buyer/users/me', { name: 'Tamu Referal', username: 'tamuref' });
  console.log(`   buyer profile refusals: ${stolen.status} ${stolen.json?.message}; ${taken.status} ${taken.json?.message}; kept photo ${kept.json?.data?.photo}`);
  if (stolen.status !== 422 || stolen.json?.message !== 'photo: not found' || taken.status !== 422 || taken.json?.message !== 'username: already exists'
    || kept.status !== 200 || kept.json?.data?.photo !== second.json.data.filename) throw new Error('buyer profile refusals');
}, { needs: ["photo entity: remaining checks (API)", "notifications API: drafts, photo, send", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('cart: skip_unavailable leaves out a variant that is gone or out of stock (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const [ready, productId] = sql(`SELECT v.id, p.id FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock ORDER BY v.id LIMIT 1`).split('|');
  if (!ready) throw new Error('no ready variant');
  const gone = '00000000-0000-7000-8000-000000000001';
  const items = [{ product_variant_id: ready, quantity: 2, note: 'segar' }, { product_variant_id: gone, quantity: 1, note: '' }];
  // without the option the first unavailable item is refused, as before
  const refused = await apiAs(token, 'POST', '/v1/buyer/cart', { items });
  console.log(`   without skip_unavailable: ${refused.status} ${refused.json?.message}`);
  if (refused.status !== 400 || refused.json?.message !== 'items[1].product_variant_id: not found or out of stock') {
    throw new Error('a cart with an unknown variant was not refused');
  }
  // with it the rest is saved and the unknown variant listed
  const saved = await apiAs(token, 'POST', '/v1/buyer/cart', { items, skip_unavailable: true });
  const data = saved.json?.data ?? {};
  console.log(`   with skip_unavailable: ${saved.status}, items ${(data.items ?? []).map((i) => `${i.product_variant_id}x${i.quantity}`)}, skipped ${data.skipped_product_variant_ids}`);
  if (saved.status !== 200) throw new Error(`skip_unavailable: ${saved.status} ${saved.json?.message}`);
  if ((data.items ?? []).length !== 1 || data.items[0].product_variant_id !== ready || data.items[0].quantity !== 2 || data.items[0].note !== 'segar') {
    throw new Error('the available item was not saved alone');
  }
  if (JSON.stringify(data.skipped_product_variant_ids) !== JSON.stringify([gone])) throw new Error('the unknown variant is not listed');
  // an out-of-stock product's variant is left out too (its variants keep a copy of ready_stock), and a plain save lists nothing
  sql(`UPDATE products SET ready_stock = false WHERE id = '${productId}'`);
  sql(`UPDATE product_variants SET product_ready_stock = false WHERE product_id = '${productId}'`);
  try {
    const outOfStock = await apiAs(token, 'POST', '/v1/buyer/cart', { id: data.id, items: [{ product_variant_id: ready, quantity: 1, note: '' }], skip_unavailable: true });
    console.log(`   out of stock: ${outOfStock.status}, items ${(outOfStock.json?.data?.items ?? []).length}, skipped ${outOfStock.json?.data?.skipped_product_variant_ids}`);
    if (outOfStock.status !== 200 || (outOfStock.json.data.items ?? []).length !== 0
      || JSON.stringify(outOfStock.json.data.skipped_product_variant_ids) !== JSON.stringify([ready])) {
      throw new Error('the out-of-stock variant was not left out');
    }
  } finally {
    sql(`UPDATE products SET ready_stock = true WHERE id = '${productId}'`);
    sql(`UPDATE product_variants SET product_ready_stock = true WHERE product_id = '${productId}'`);
  }
  const plain = await apiAs(token, 'POST', '/v1/buyer/cart', { id: data.id, items: [] });
  if (plain.status !== 200 || 'skipped_product_variant_ids' in plain.json.data) throw new Error('a plain save lists skipped variants');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('checkout: line prices come from the variant, its discount only from its minimum quantity (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  // a variant with Rp 1.000 off from 2 units
  const [variantId, price, before] = sql(`SELECT v.id, v.selling_price, v.discount_type || ',' || v.discount_rate || ',' || v.discount_minimum_quantity || ',' || v.discount_amount || ',' || v.sale_price
    FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.selling_price > 2000 ORDER BY v.selling_price LIMIT 1`).split('|');
  sql(`UPDATE product_variants SET discount_type = 0, discount_rate = 1000, discount_minimum_quantity = 2, discount_amount = 1000, sale_price = selling_price - 1000 WHERE id = '${variantId}'`);
  const addressId = sql(`SELECT id FROM delivery_addresses WHERE user_id = '${buyer}' LIMIT 1`);
  const plan = await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now');
  const deliveryTime = (plan.json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
  const order = async (quantity, injected) => {
    const cart = await apiAs(token, 'POST', '/v1/buyer/cart', { items: [{ product_variant_id: variantId, quantity, note: '' }] });
    if (cart.status >= 300) throw new Error(`cart: ${cart.status} ${cart.json?.message}`);
    const created = await apiAs(token, 'POST', '/v1/buyer/transactions', {
      cart_id: cart.json.data.id,
      items: cart.json.data.items.map((i) => ({ cart_item_id: i.id, buyer_note: '', ...(injected ? { discount_amount: injected, selling_price: 1 } : {}) })),
      recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
      delivery_address_id: addressId, delivery_datetime: deliveryTime, wallet_discounted: true, wallet_amount: 100000000,
    });
    if (created.status >= 300) throw new Error(`transaction: ${created.status} ${created.json?.message}`);
    const data = created.json.data.transaction ?? created.json.data;
    await apiAs(token, 'PUT', `/v1/buyer/transactions/${data.id}/cancel`, { reason: 'Uji harga E2E' });
    if (sql(`SELECT status FROM transactions WHERE id = '${data.id}'`) !== '8') {
      const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
      await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${data.id}/cancel`);
    }
    return data.items?.[0]?.subtotal ?? Number(sql(`SELECT subtotal FROM transaction_items WHERE transaction_id = '${data.id}'`));
  };
  const one = await order(1, 999999);
  const two = await order(2);
  sql(`UPDATE product_variants SET (discount_type, discount_rate, discount_minimum_quantity, discount_amount, sale_price) = (${before}) WHERE id = '${variantId}'`);
  console.log(`   price ${price}: 1 unit with discount_amount 999999 sent -> ${one}; 2 units -> ${two}`);
  if (one !== Number(price)) throw new Error('a discount sent with the request, or one below its minimum quantity, was applied');
  if (two !== (Number(price) - 1000) * 2) throw new Error('the variant discount was not applied from its minimum quantity');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('promotions: a product promotion prices its items once per buyer, one promotion per variant at a time (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  const day = (n) => new Date(Date.now() + n * 86400000).toISOString();
  const promo = async (name, from, to) => apiAs(sellerToken, 'POST', '/v1/seller/promotions', { promotion_type: 1, name, description: 'Uji promo E2E', effective_start_date: day(from), effective_end_date: day(to) });
  const running = await promo('Promo Gajian E2E', 0, 7);
  if (running.status !== 201 || running.json.data.code !== null || running.json.data.promotion_type !== 1) throw new Error(`product promotion: ${running.status} ${running.json?.message}`);
  const promotionId = running.json.data.id;
  const [variantId, salePrice, onePrice] = sql(`SELECT v.id, v.sale_price,
      CASE WHEN v.discount_amount > 0 AND v.discount_minimum_quantity <= 1 THEN v.sale_price ELSE v.selling_price END
    FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.sale_price > 1500 ORDER BY v.sale_price DESC LIMIT 1`).split('|').map((x, i) => (i ? Number(x) : x));
  if (!variantId) throw new Error('no variant to promote');
  const itemBody = { product_variant_id: variantId, promotion_discount: 1000, max_quantity_per_buyer: 2, total_quantity: 3, description: 'Maks. 2 per pembeli' };
  const tooHigh = await apiAs(sellerToken, 'POST', `/v1/seller/promotions/${promotionId}/items`, { ...itemBody, promotion_discount: salePrice });
  const added = await apiAs(sellerToken, 'POST', `/v1/seller/promotions/${promotionId}/items`, itemBody);
  const item = added.json?.data;
  console.log(`   item: ${added.status} promo_price ${item?.promo_price} (sale ${salePrice}); discount = sale price ${tooHigh.status}`);
  if (added.status !== 201 || item.promo_price !== salePrice - 1000 || tooHigh.status !== 422) throw new Error(`promotion item: ${added.status} ${added.json?.message}`);
  // the same variant: refused in an overlapping promotion, fine in a later one, until that one is moved onto this one's dates
  const overlapping = (await promo('Promo Bentrok E2E', 3, 10)).json.data;
  const clash = await apiAs(sellerToken, 'POST', `/v1/seller/promotions/${overlapping.id}/items`, itemBody);
  const later = (await promo('Promo Depan E2E', 20, 25)).json.data;
  const laterItem = await apiAs(sellerToken, 'POST', `/v1/seller/promotions/${later.id}/items`, itemBody);
  const moved = await apiAs(sellerToken, 'PUT', `/v1/seller/promotions/${later.id}`, { name: later.name, description: later.description, effective_start_date: day(5), effective_end_date: day(25) });
  console.log(`   same variant: overlapping ${clash.status}, later ${laterItem.status}, later moved onto it ${moved.status}`);
  if (clash.status !== 409 || laterItem.status !== 201 || moved.status !== 409) throw new Error('one promotion per variant at a time is not enforced');
  // buyers see product promotions only (never codes), with their items
  const list = (await apiAs(token, 'GET', '/v1/buyer/promotions')).json?.data ?? [];
  const shown = list.find((p) => p.id === promotionId);
  const detail = (await apiAs(token, 'GET', `/v1/buyer/promotions/${promotionId}`)).json?.data;
  console.log(`   buyer list: ${list.length} promotions (codes ${list.filter((p) => p.promotion_type !== 1).length}); ours with ${shown?.items?.length} item(s), bought ${shown?.items?.[0]?.bought}; detail items ${detail?.items?.length}`);
  if (!shown || list.some((p) => p.promotion_type !== 1 || p.code) || shown.items[0].id !== item.id || shown.items[0].bought !== false || shown.items[0].product_photo.includes('/') || !shown.items[0].product_photo_url?.endsWith(`/images/${shown.items[0].product_photo}`) || detail?.items?.length !== 1) throw new Error('the buyer promotions are wrong');
  // checkout: at most max_quantity_per_buyer at the promo price, once per buyer; cancelling gives it back
  const addressId = sql(`SELECT id FROM delivery_addresses WHERE user_id = '${buyer}' LIMIT 1`);
  const deliveryTime = ((await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now')).json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
  const order = async (quantity) => {
    const cart = await apiAs(token, 'POST', '/v1/buyer/cart', { items: [{ product_variant_id: variantId, quantity, note: '' }] });
    return apiAs(token, 'POST', '/v1/buyer/transactions', {
      cart_id: cart.json.data.id, items: cart.json.data.items.map((i) => ({ cart_item_id: i.id, buyer_note: '', promotion_discount: 999999 })),
      recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
      delivery_address_id: addressId, delivery_datetime: deliveryTime, wallet_discounted: true, wallet_amount: 100000000,
    });
  };
  const line = (id) => sql(`SELECT subtotal, COALESCE(promotion_item_id::text, ''), promotion_discount FROM transaction_items WHERE transaction_id = '${id}'`);
  const sold = () => Number(sql(`SELECT sold_quantity FROM promotion_items WHERE id = '${item.id}'`));
  const tooMany = await order(3);
  const first = await order(2);
  const firstId = (first.json.data.transaction ?? first.json.data).id;
  const soldAfterFirst = sold();
  const boughtNow = (await apiAs(token, 'GET', '/v1/buyer/promotions')).json.data.find((p) => p.id === promotionId)?.items?.[0]?.bought;
  const second = await order(1);
  const secondId = (second.json.data.transaction ?? second.json.data).id;
  console.log(`   orders: 3 units ${tooMany.status} (${tooMany.json?.message}); 2 units ${first.status} line ${line(firstId)}, sold ${soldAfterFirst}, bought ${boughtNow}; again 1 unit line ${line(secondId)}`);
  if (tooMany.status !== 422 || first.status >= 300 || line(firstId) !== `${(salePrice - 1000) * 2}|${item.id}|1000` || soldAfterFirst !== 2 || boughtNow !== true) throw new Error('the promo price was not applied once');
  if (line(secondId) !== `${onePrice}||0`) throw new Error('a second order got the promo price again');
  // a paid order's cancellation is asked by the buyer and approved by the seller
  for (const id of [secondId, firstId]) {
    await apiAs(token, 'PUT', `/v1/buyer/transactions/${id}/cancel`, { reason: 'Uji promo E2E' });
    if (sql(`SELECT status FROM transactions WHERE id = '${id}'`) !== '8') await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${id}/cancel`);
  }
  const soldAfterCancel = sold();
  const buyers = sql(`SELECT count(*) FROM promotion_item_buyers WHERE promotion_item_id = '${item.id}'`);
  console.log(`   cancelled: sold ${soldAfterCancel}, buyer rows ${buyers}`);
  if (soldAfterCancel !== 0 || buyers !== '0') throw new Error('cancelling did not give the promo units back');
  // the variant's price change reaches its items; a price at or below promotion_discount is refused
  const variant = (await apiAs(sellerToken, 'GET', `/v1/seller/product_variants/${variantId}`)).json.data;
  const repriced = await apiAs(sellerToken, 'PUT', `/v1/seller/product_variants/${variantId}`, { ...variant, selling_price: variant.selling_price + 500 });
  const synced = sql(`SELECT selling_price || '|' || promo_price FROM promotion_items WHERE id = '${item.id}'`);
  // a variant discount that leaves a sale price of 1000, the item's promotion_discount
  const tooCheap = await apiAs(sellerToken, 'PUT', `/v1/seller/product_variants/${variantId}`, { ...variant, discount_type: 0, discount_rate: variant.selling_price - 1000, discount_minimum_quantity: 0 });
  await apiAs(sellerToken, 'PUT', `/v1/seller/product_variants/${variantId}`, variant);
  console.log(`   variant +500: ${repriced.status} item ${synced}; at the discount: ${tooCheap.status} ${tooCheap.json?.message}`);
  if (repriced.status !== 200 || synced !== `${variant.selling_price + 500}|${salePrice + 500 - 1000}` || tooCheap.status < 400 || !/promotion_discount/.test(tooCheap.json?.message ?? '')) throw new Error('the variant change did not reach its promotion items');
  // deleting the promotions takes their items out
  for (const id of [promotionId, overlapping.id, later.id]) await apiAs(sellerToken, 'DELETE', `/v1/seller/promotions/${id}`);
  const left = sql(`SELECT count(*) FROM promotion_items WHERE record_status = 0 AND promotion_id IN ('${promotionId}', '${later.id}')`);
  if (left !== '0') throw new Error('deleting a promotion left its items');
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('vouchers: excluded products count toward neither the minimum purchase nor the discount (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  // two ready variants of different products, priced as one unit is
  const rows = sql(`SELECT DISTINCT ON (p.id) v.id, p.id,
      CASE WHEN v.discount_amount > 0 AND v.discount_minimum_quantity <= 1 THEN v.sale_price ELSE v.selling_price END
    FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.sale_price > 3000
      AND NOT EXISTS (SELECT 1 FROM promotion_items i WHERE i.product_variant_id = v.id AND i.record_status = 0)
    ORDER BY p.id, v.sale_price LIMIT 2`).split('\n').map((r) => r.split('|'));
  if (rows.length < 2) throw new Error('two products are needed');
  const [[variantA, productA, priceA], [variantB, productB, priceB]] = rows.map(([v, p, price]) => [v, p, Number(price)]);
  const photo = sql(`SELECT voucher_default_photo FROM setting LIMIT 1`);
  const day = (n) => new Date(Date.now() + n * 86400000).toISOString();
  const body = {
    voucher_type: 1, target_audience: 0, code: 'KECUALI-E2E', photo, name: 'Voucher Kecuali E2E', description: 'Uji produk dikecualikan',
    discount: priceA * 2 + 100000, minimum_purchase: priceA + 1, quota_per_buyer: 5,
    effective_start_time: '1970-01-01T00:00:00+07:00', effective_end_time: '1970-01-01T23:59:59+07:00',
    effective_start_date: day(-1), effective_end_date: day(7),
  };
  const unknown = await apiAs(sellerToken, 'POST', '/v1/seller/vouchers', { ...body, excluded_product_ids: [crypto.randomUUID()] });
  const created = await apiAs(sellerToken, 'POST', '/v1/seller/vouchers', { ...body, excluded_product_ids: [productB, productB] });
  const voucher = created.json?.data;
  console.log(`   create: unknown product ${unknown.status} ${unknown.json?.message}; ${created.status} count ${voucher?.excluded_products_count} ids ${JSON.stringify(voucher?.excluded_product_ids)} first ${voucher?.excluded_products?.[0]?.product_name}`);
  if (unknown.status !== 422 || created.status !== 201 || voucher.excluded_products_count !== 1 || JSON.stringify(voucher.excluded_product_ids) !== JSON.stringify([productB])
    || voucher.excluded_products?.[0]?.product_id !== productB || !voucher.excluded_products[0].product_photo_url?.endsWith(`/images/${voucher.excluded_products[0].product_photo}`)) throw new Error('the excluded products were not saved');
  const sellerList = (await apiAs(sellerToken, 'GET', '/v1/seller/vouchers?limit=100')).json?.data?.rows ?? [];
  const listed = sellerList.find((v) => v.id === voucher.id);
  const buyerList = (await apiAs(token, 'GET', '/v1/buyer/vouchers')).json?.data ?? [];
  const buyerDetail = (await apiAs(token, 'GET', `/v1/buyer/vouchers/${voucher.id}`)).json?.data;
  console.log(`   lists: seller count ${listed?.excluded_products_count} (ids key ${listed && 'excluded_product_ids' in listed}), buyer count ${buyerList.find((v) => v.id === voucher.id)?.excluded_products_count}; buyer detail ${buyerDetail?.excluded_products?.length}`);
  const buyerListed = buyerList.find((v) => v.id === voucher.id);
  const otherListed = buyerList.find((v) => v.id !== voucher.id);
  console.log(`   buyer list ids: ours ${JSON.stringify(buyerListed?.excluded_product_ids)}, another ${JSON.stringify(otherListed?.excluded_product_ids)}`);
  if (listed?.excluded_products_count !== 1 || 'excluded_product_ids' in listed || buyerListed?.excluded_products_count !== 1 || JSON.stringify(buyerListed?.excluded_product_ids) !== JSON.stringify([productB])
    || (otherListed && JSON.stringify(otherListed.excluded_product_ids) !== '[]') || buyerDetail?.excluded_products?.[0]?.product_id !== productB) throw new Error('the vouchers lists or the buyer detail are wrong');
  // checkout
  const addressId = sql(`SELECT id FROM delivery_addresses WHERE user_id = '${buyer}' LIMIT 1`);
  const deliveryTime = ((await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now')).json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
  const order = async (items) => {
    const cart = await apiAs(token, 'POST', '/v1/buyer/cart', { items: items.map(([product_variant_id, quantity]) => ({ product_variant_id, quantity, note: '' })) });
    return apiAs(token, 'POST', '/v1/buyer/transactions', {
      cart_id: cart.json.data.id, items: cart.json.data.items.map((i) => ({ cart_item_id: i.id, buyer_note: '', excluded_from_voucher: true })),
      recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
      delivery_address_id: addressId, delivery_datetime: deliveryTime, voucher_id: voucher.id,
      wallet_discounted: true, wallet_amount: 100000000,
    });
  };
  const onlyExcluded = await order([[variantB, 1]]);
  const belowMinimum = await order([[variantA, 1], [variantB, 5]]);
  const placed = await order([[variantA, 2], [variantB, 1]]);
  const placedData = placed.json?.data?.transaction ?? placed.json?.data;
  const flags = placedData ? sql(`SELECT string_agg(product_id::text || ':' || excluded_from_voucher, ',' ORDER BY product_id) FROM transaction_items WHERE transaction_id = '${placedData.id}'`) : '';
  // what the eligible items cost, a quantity discount included
  const eligible = placedData ? Number(sql(`SELECT COALESCE(sum(subtotal), 0) FROM transaction_items WHERE transaction_id = '${placedData.id}' AND product_id = '${productA}'`)) : null;
  const wantFlags = [[productA, 'false'], [productB, 'true']].sort((x, y) => (x[0] < y[0] ? -1 : 1)).map((x) => x.join(':')).join(',');
  console.log(`   only excluded: ${onlyExcluded.status} ${onlyExcluded.json?.message}; eligible below the minimum: ${belowMinimum.status} ${belowMinimum.json?.message}`);
  // the dompet pays the rest: what the voucher took is what neither it nor the payment covers
  const voucherTook = placedData ? placedData.shopping_cost + placedData.delivery_estimated_cost - placedData.wallet_discount - placedData.payment_amount : null;
  console.log(`   placed: ${placed.status} ${placed.json?.message ?? ''} shopping ${placedData?.shopping_cost}, voucher took ${voucherTook} (eligible ${eligible}, discount ${body.discount}); flags ${flags}`);
  if (onlyExcluded.status !== 422 || onlyExcluded.json?.message !== 'voucher_id: no eligible products') throw new Error('an order of excluded products only took the voucher');
  if (belowMinimum.status !== 422 || belowMinimum.json?.message !== 'voucher_id: minimum purchase not reached') throw new Error('excluded products counted toward the minimum purchase');
  if (placed.status >= 300 || flags !== wantFlags || voucherTook !== eligible) throw new Error('the voucher discount was not capped by the eligible items');
  await apiAs(token, 'PUT', `/v1/buyer/transactions/${placedData.id}/cancel`, { reason: 'Uji voucher E2E' });
  if (sql(`SELECT status FROM transactions WHERE id = '${placedData.id}'`) !== '8') await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${placedData.id}/cancel`);
  // editing replaces the list; deleting the voucher keeps its rows (soft delete)
  const edited = await apiAs(sellerToken, 'PUT', `/v1/seller/vouchers/${voucher.id}`, { ...body, excluded_product_ids: [productA] });
  const cleared = await apiAs(sellerToken, 'PUT', `/v1/seller/vouchers/${voucher.id}`, { ...body, excluded_product_ids: [] });
  const shown = (await apiAs(sellerToken, 'GET', `/v1/seller/vouchers/${voucher.id}`)).json?.data;
  const rowsLeft = sql(`SELECT count(*) || '|' || (SELECT excluded_products_count FROM vouchers WHERE id = '${voucher.id}') FROM vouchers_excluded_products WHERE voucher_id = '${voucher.id}'`);
  console.log(`   edit: ${edited.status} ids ${JSON.stringify(edited.json?.data?.excluded_product_ids)}; cleared ${cleared.status} count ${cleared.json?.data?.excluded_products_count}; detail ${JSON.stringify(shown?.excluded_product_ids)}; rows|count ${rowsLeft}`);
  if (edited.status !== 200 || JSON.stringify(edited.json?.data?.excluded_product_ids) !== JSON.stringify([productA]) || cleared.status !== 200 || cleared.json?.data?.excluded_products_count !== 0 || JSON.stringify(shown?.excluded_product_ids) !== '[]' || rowsLeft !== '0|0') throw new Error('editing the excluded products failed');
  const deleted = await apiAs(sellerToken, 'DELETE', `/v1/seller/vouchers/${voucher.id}`);
  if (deleted.status !== 200) throw new Error(`deleting the voucher: ${deleted.status} ${deleted.json?.message}`);
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)", "buyer product search ranks by relevance, tolerates typos and sorts (API)", "Sering dibeli bersamaan: pairs of completed orders on the product detail and for the cart (API)"] });

step('gifts: a cart gets the oldest gift it reaches, keeps it, and the order takes it (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const buyer = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
  const setting = (await apiAs(sellerToken, 'GET', '/v1/seller/setting')).json.data;
  const toggle = async (on) => apiAs(sellerToken, 'POST', '/v1/seller/setting', { ...setting, gift_enabled: on });
  const [variantId, sellingPrice, discountAmount, discountMinimum] = sql(`SELECT v.id, v.selling_price, v.discount_amount, v.discount_minimum_quantity
    FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.selling_price > 1000
      AND NOT EXISTS (SELECT 1 FROM promotion_items i WHERE i.product_variant_id = v.id AND i.record_status = 0)
    ORDER BY v.selling_price LIMIT 1`).split('|').map((x, i) => (i ? Number(x) : x));
  if (!variantId) throw new Error('no variant for the cart');
  // what n units cost, as the cart counts them
  const cost = (n) => n * (discountAmount > 0 && n >= Math.max(1, discountMinimum) ? sellingPrice - discountAmount : sellingPrice);
  const day = (n) => new Date(Date.now() + n * 86400000).toISOString();
  const gift = (name, minimum, from = -1, until = 7) => apiAs(sellerToken, 'POST', '/v1/seller/gifts', {
    name, description: `Hadiah ${name}`, minimum_purchase: minimum, quota: 10, valid_from: day(from), valid_until: day(until) });
  const invalid = await apiAs(sellerToken, 'POST', '/v1/seller/gifts', { name: 'Tanpa tanggal', description: 'x', minimum_purchase: 1, quota: 1 });
  const bigResponse = await gift('Tas Belanja E2E', cost(3));
  if (bigResponse.status !== 201) console.log(`   gift create: ${bigResponse.status} ${bigResponse.json?.message}; backend: ${execFileSync('sh', ['-c', 'grep -i gift /tmp/backend.log | tail -5 | cut -c1-400']).toString()}`);
  const big = bigResponse.json?.data;
  const small = (await gift('Gantungan Kunci E2E', cost(1))).json?.data;
  const future = (await gift('Hadiah Depan E2E', 1, 3, 10)).json?.data;
  console.log(`   gifts: invalid ${invalid.status} ${invalid.json?.message}; ${big?.name} min ${big?.minimum_purchase}, ${small?.name} min ${small?.minimum_purchase}, photo_url ${big?.photo_url}`);
  if (invalid.status !== 400 || !big?.id || !small?.id || !future?.id || big.photo_url !== null) throw new Error('creating gifts failed');
  const enabled = await toggle(true);
  if (enabled.status !== 200 || enabled.json?.data?.gift_enabled !== true) throw new Error(`gift_enabled: ${enabled.status} ${enabled.json?.message}`);
  const cart = async (quantity) => (await apiAs(token, 'POST', '/v1/buyer/cart', { items: quantity ? [{ product_variant_id: variantId, quantity, note: '' }] : [] })).json?.data;
  const giftOf = (c) => c?.gift?.name ?? null;
  const steps = [];
  steps.push(['empty', giftOf(await cart(0))]);
  steps.push(['3 units, both reached: the oldest', giftOf(await cart(3))]);
  steps.push(['1 unit, below it: removed', giftOf(await cart(1))]);
  steps.push(['1 unit again: the one reached', giftOf(await cart(1))]);
  steps.push(['3 units: kept', giftOf(await cart(3))]);
  const shown = (await apiAs(token, 'GET', '/v1/buyer/cart')).json?.data;
  console.log(`   cart: ${steps.map(([k, v]) => `${k} -> ${v}`).join('; ')}; GET ${giftOf(shown)} (${shown?.gift_id === small.id})`);
  const want = [null, big.name, null, small.name, small.name];
  if (steps.some(([, v], i) => v !== want[i]) || shown?.gift_id !== small.id || shown?.gift?.description !== `Hadiah ${small.name}`) throw new Error('the cart gift check is not the legacy one');
  const list = (await apiAs(token, 'GET', '/v1/buyer/gifts')).json?.data ?? [];
  const one = await apiAs(token, 'GET', `/v1/buyer/gifts/${big.id}`);
  const notYet = await apiAs(token, 'GET', `/v1/buyer/gifts/${future.id}`);
  console.log(`   buyer gifts: ${list.map((g) => g.name).join(', ')}; detail ${one.status}; not yet valid ${notYet.status}`);
  if (list.map((g) => g.id).join() !== [small.id, big.id].join() || one.status !== 200 || notYet.status !== 404) throw new Error('the buyer gifts are wrong');
  // the order takes the cart's gift, with a copy
  const addressId = sql(`SELECT id FROM delivery_addresses WHERE user_id = '${buyer}' LIMIT 1`);
  const deliveryTime = ((await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now')).json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
  const placed = await apiAs(token, 'POST', '/v1/buyer/transactions', {
    cart_id: shown.id, items: shown.items.map((i) => ({ cart_item_id: i.id, buyer_note: '' })),
    recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
    delivery_address_id: addressId, delivery_datetime: deliveryTime, wallet_discounted: true, wallet_amount: 100000000,
    gift_id: big.id, gift_name: 'Dari klien',
  });
  const order = placed.json?.data?.transaction ?? placed.json?.data;
  const sellerView = order ? (await apiAs(sellerToken, 'GET', `/v1/seller/transactions/${order.id}`)).json?.data : null;
  console.log(`   order: ${placed.status} ${placed.json?.message} gift ${order?.gift_name} (${order?.gift_id === small.id}), seller sees ${(sellerView?.transaction ?? sellerView)?.gift_name}`);
  if (placed.status >= 300 || order.gift_id !== small.id || order.gift_name !== small.name || order.gift_description !== `Hadiah ${small.name}` || (sellerView?.transaction ?? sellerView)?.gift_name !== small.name) throw new Error('the order did not take the cart gift');
  // the seller app's order detail shows it, to pack it
  await page.goto(APP + `#/transactions/${order.id}`);
  await page.locator('.card', { has: page.getByRole('heading', { name: 'Hadiah' }) }).filter({ hasText: small.name }).waitFor({ timeout: 10000 });
  await apiAs(token, 'PUT', `/v1/buyer/transactions/${order.id}/cancel`, { reason: 'Uji hadiah E2E' });
  if (sql(`SELECT status FROM transactions WHERE id = '${order.id}'`) !== '8') await apiAs(sellerToken, 'PUT', `/v1/seller/transactions/${order.id}/cancel`);
  // off: carts get none, buyers see none
  await toggle(false);
  const offCart = await cart(3);
  const offList = (await apiAs(token, 'GET', '/v1/buyer/gifts')).json?.data;
  console.log(`   off: cart gift ${giftOf(offCart)}, buyer gifts ${JSON.stringify(offList)}`);
  if (giftOf(offCart) !== null || JSON.stringify(offList) !== '[]') throw new Error('gifts showed while off');
  await cart(0);
  // the seller's list, edit and delete
  const sellerList = (await apiAs(sellerToken, 'GET', '/v1/seller/gifts?limit=100&sort_by=minimum_purchase:asc')).json?.data?.rows ?? [];
  const edited = await apiAs(sellerToken, 'PUT', `/v1/seller/gifts/${small.id}`, { ...small, quota: 20 });
  for (const g of [big, small, future]) await apiAs(sellerToken, 'DELETE', `/v1/seller/gifts/${g.id}`);
  const left = sql(`SELECT count(*) FROM gifts WHERE record_status = 0 AND id IN ('${big.id}', '${small.id}', '${future.id}')`);
  console.log(`   seller: list ${sellerList.map((g) => g.name).join(', ')}; edit ${edited.status} quota ${edited.json?.data?.quota}; left ${left}`);
  if (sellerList.length !== 3 || sellerList[0].id !== future.id || edited.status !== 200 || edited.json?.data?.quota !== 20 || left !== '0') throw new Error('the seller gifts are wrong');
}, { needs: ["photo entity: remaining checks (API)", "gifts (seller app): the switch in Pengaturan, adds with a photo, edits, deletes", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('promotions (seller app): a product promotion and its items', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  await page.goto(`${APP}#/promotions?type=product`);
  await page.getByRole('button', { name: 'Tambah promo produk' }).click();
  const today = new Date().toISOString().slice(0, 10);
  const week = new Date(Date.now() + 7 * 86400000).toISOString().slice(0, 10);
  await modal().locator('#promoName').fill('Promo Akhir Pekan E2E');
  await modal().locator('#promoStartDate').fill(today);
  await modal().locator('#promoEndDate').fill(week);
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await page.locator('tr', { hasText: 'Promo Akhir Pekan E2E' }).getByRole('link', { name: 'Atur produk' }).click();
  await page.locator('h1', { hasText: 'Promo Akhir Pekan E2E' }).waitFor();
  // a product whose variant sells above Rp 1.500
  const [productId, variantId] = sql(`SELECT v.product_id, v.id FROM product_variants v JOIN products p ON p.id = v.product_id
    WHERE v.record_status = 0 AND p.record_status = 0 AND v.sale_price > 1500 ORDER BY v.sale_price LIMIT 1`).split('|');
  await page.getByRole('button', { name: 'Tambah produk' }).click();
  await modal().locator('#itemProduct option').nth(1).waitFor({ state: 'attached' });
  await modal().locator('#itemProduct').selectOption(productId);
  await modal().locator(`#itemVariant option[value="${variantId}"]`).waitFor({ state: 'attached' });
  await modal().locator('#itemVariant').selectOption(variantId);
  await modal().locator('#itemDiscount').fill('500');
  const hint = await modal().locator('#itemPromoPrice').textContent();
  await modal().locator('#itemMax').fill('2');
  await modal().locator('#itemTotal').fill('5');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  const row = page.locator('#promotionItems tbody tr').first();
  await row.waitFor();
  const text = (await row.textContent()).replace(/\s+/g, ' ');
  const saved = sql(`SELECT promo_price || '|' || max_quantity_per_buyer || '|' || total_quantity FROM promotion_items WHERE product_variant_id = '${variantId}' AND record_status = 0`);
  console.log(`   item row: ${text.trim()} (hint "${hint}"); saved ${saved}`);
  if (!/0 \/ 5/.test(text) || !saved.endsWith('|2|5')) throw new Error('the promotion item was not saved from the form');
  const promotionId = sql(`SELECT id FROM promotions WHERE name = 'Promo Akhir Pekan E2E'`);
  await apiAs(sellerToken, 'DELETE', `/v1/seller/promotions/${promotionId}`);
});

step('contents: the seller builds home sections, buyers see visible ones with available products (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const bad = await apiAs(sellerToken, 'POST', '/v1/seller/contents', { screen: 0, content_type: 1, title: 'Tanpa tautan', position: 0, visible: true });
  const products = (await apiAs(sellerToken, 'POST', '/v1/seller/contents', { screen: 0, content_type: 0, title: 'Pilihan E2E', position: 1, visible: true })).json?.data;
  const banners = (await apiAs(sellerToken, 'POST', '/v1/seller/contents', { screen: 0, content_type: 1, title: 'Banner E2E', position: 0, link: 'recipes', visible: true })).json?.data;
  const hidden = (await apiAs(sellerToken, 'POST', '/v1/seller/contents', { screen: 0, content_type: 0, title: 'Tersembunyi E2E', position: 2, visible: false })).json?.data;
  console.log(`   banners without link ${bad.status}; created ${products?.id ? 'products' : '-'} ${banners?.id ? 'banners' : '-'} ${hidden?.id ? 'hidden' : '-'}`);
  if (bad.status !== 400 && bad.status !== 422 || !products?.id || !banners?.id || !hidden?.id) throw new Error('content sections');
  const [inStock, outOfStock] = [
    sql(`SELECT id FROM products WHERE record_status = 0 AND ready_stock ORDER BY id LIMIT 1`),
    sql(`SELECT id FROM products WHERE record_status = 0 ORDER BY id DESC LIMIT 1`),
  ];
  const add = (id, body) => apiAs(sellerToken, 'POST', `/v1/seller/contents/${id}/items`, body);
  const first = await add(products.id, { product_id: inStock, caption: 'Segar' });
  const dup = await add(products.id, { product_id: inStock, caption: 'Lagi' });
  const second = outOfStock !== inStock ? await add(products.id, { product_id: outOfStock, caption: 'Habis' }) : null;
  if (second) sql(`UPDATE products SET ready_stock = false WHERE id = '${outOfStock}'`);
  await add(hidden.id, { product_id: inStock, caption: 'Tersembunyi' });
  const photo = await page.evaluate(async ({ photoB64, token }) => {
    const png = Uint8Array.from(atob(photoB64), (c) => c.charCodeAt(0));
    const res = await fetch('http://localhost:19000/v1/seller/photos/content_items', { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/png' }, body: png });
    return (await res.json()).data?.filename;
  }, { photoB64: readPhoto(PHOTO).toString('base64'), token: sellerToken });
  const recipe = sql(`SELECT id FROM recipes WHERE record_status = 0 LIMIT 1`) || null;
  const noPhoto = await add(banners.id, { caption: 'Tanpa foto' });
  const banner = await add(banners.id, { photo, link_id: recipe, caption: 'Resep minggu ini' });
  const linked = sql(`SELECT table_id = '${banner.json?.data?.id}' FROM photos WHERE filename = '${photo}'`);
  console.log(`   items: product ${first.status}, again ${dup.status}, banner without photo ${noPhoto.status}, banner ${banner.status} (photo linked ${linked})`);
  if (first.status !== 201 || dup.status !== 409 || noPhoto.status === 201 || banner.status !== 201 || linked !== 't') throw new Error('content items');
  const home = (await apiAs(token, 'GET', '/v1/buyer/contents?screen=0')).json?.data ?? [];
  const titles = home.map((c) => c.title);
  const pick = home.find((c) => c.id === products.id);
  const slide = home.find((c) => c.id === banners.id)?.items?.[0];
  console.log(`   buyer home: ${titles.join(', ')}; products ${pick?.items?.map((i) => i.product?.name).join(', ')}; banner ${slide?.photo}`);
  if (titles.indexOf('Banner E2E') < 0 || titles.indexOf('Banner E2E') > titles.indexOf('Pilihan E2E') || titles.includes('Tersembunyi E2E')) throw new Error('buyer sections: order or visibility');
  if (pick.items.length !== 1 || pick.items[0].product?.id !== inStock || !/^[^/]+\.webp$/.test(slide?.photo ?? '') || slide.photo_url !== `http://localhost:19000/images/${slide.photo}` || slide.link_id !== recipe) throw new Error('buyer items');
  const search = (await apiAs(null, 'GET', '/v1/buyer/contents?screen=1')).json?.data ?? [];
  const hiddenShow = await apiAs(token, 'GET', `/v1/buyer/contents/${hidden.id}`);
  const moved = await apiAs(sellerToken, 'PUT', `/v1/seller/contents/${products.id}`, { screen: 1, content_type: 0, title: 'Pilihan E2E', position: 1, visible: true });
  const del = await apiAs(sellerToken, 'DELETE', `/v1/seller/contents/${banners.id}/items/${banner.json.data.id}`);
  const after = (await apiAs(sellerToken, 'GET', `/v1/seller/contents/${banners.id}`)).json?.data;
  console.log(`   search screen sections ${search.filter((c) => /E2E/.test(c.title)).length}; hidden for buyers ${hiddenShow.status}; screen change ${moved.status}; item deleted ${del.status} -> ${after?.items?.length ?? 0} left`);
  if (search.some((c) => /E2E/.test(c.title)) || hiddenShow.status !== 404 || moved.status !== 422 || del.status !== 204 || (after?.items?.length ?? 0) !== 0) throw new Error('contents: page, visibility or delete');
  if (second) sql(`UPDATE products SET ready_stock = true WHERE id = '${outOfStock}'`);
  for (const c of [products, banners, hidden]) await apiAs(sellerToken, 'DELETE', `/v1/seller/contents/${c.id}`);
}, { needs: ["photo entity: remaining checks (API)", "recipes API: upload, then create and replace with the filename", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('contents (seller app): a home section and its products', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  await page.goto(APP + '#/contents');
  await page.getByRole('button', { name: 'Tambah bagian' }).click();
  await modal().locator('#contentTitle').fill('Sayur Pilihan E2E');
  await modal().locator('#f-position').fill('3');
  const linkHidden = await modal().locator('#contentLinkBlock').isHidden();
  await modal().locator('#contentType').selectOption('1');
  const linkShown = await modal().locator('#contentLinkBlock').isVisible();
  await modal().locator('#contentType').selectOption('0');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await page.getByRole('link', { name: 'Sayur Pilihan E2E' }).click();
  await page.waitForURL(/#\/contents\/[0-9a-f-]+$/);
  await page.getByRole('button', { name: 'Tambah produk' }).click();
  const select = modal().locator('#itemProduct');
  await select.locator('option:nth-child(2)').waitFor({ state: 'attached' });
  await select.selectOption({ index: 1 });
  await modal().locator('#itemCaption').fill('Segar tiap pagi');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await page.locator('#contentItems tbody tr').first().waitFor();
  await shot('contents-detail');
  const saved = sql(`SELECT c.screen || '|' || c.content_type || '|' || c.position || '|' || c.visible || '|' || i.caption FROM contents c JOIN content_items i ON i.content_id = c.id AND i.record_status = 0 WHERE c.title = 'Sayur Pilihan E2E' AND c.record_status = 0`);
  console.log(`   link field hidden for products ${linkHidden}, shown for banners ${linkShown}; saved ${saved}`);
  if (!linkHidden || !linkShown || saved !== '0|0|3|true|Segar tiap pagi') throw new Error('the section or its product was not saved from the forms');
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  await apiAs(sellerToken, 'DELETE', `/v1/seller/contents/${sql(`SELECT id FROM contents WHERE title = 'Sayur Pilihan E2E' AND record_status = 0`)}`);
});

step('invoices: the buyer and the seller open an order invoice page (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
  const [mine, ref] = sql(`SELECT t.id, t.reference_number FROM transactions t JOIN users u ON u.id = t.user_id WHERE u.username = 'tamuref' AND EXISTS (SELECT 1 FROM transaction_items i WHERE i.transaction_id = t.id) ORDER BY (t.processed_at IS NOT NULL) DESC, t.created_at DESC LIMIT 1`).split('|');
  const other = sql(`SELECT t.id FROM transactions t JOIN users u ON u.id = t.user_id WHERE u.username <> 'tamuref' LIMIT 1`);
  const get = (tok, path) => page.evaluate(async ({ tok, path }) => {
    const r = await fetch('http://localhost:19000' + path, { headers: { Authorization: `Bearer ${tok}` } });
    return { status: r.status, type: r.headers.get('content-type'), body: await r.text() };
  }, { tok, path });
  const buyer = await get(token, `/v1/buyer/transactions/${mine}/invoice`);
  const notMine = other ? await get(token, `/v1/buyer/transactions/${other}/invoice`) : { status: 404 };
  const seller = await get(sellerToken, `/v1/seller/transactions/${mine}/invoice`);
  const anonymous = await page.evaluate(async (path) => (await fetch('http://localhost:19000' + path)).status, `/v1/buyer/transactions/${mine}/invoice`);
  console.log(`   invoice ${ref}: buyer ${buyer.status} ${buyer.type}, another buyer's ${notMine.status}, seller ${seller.status}, no token ${anonymous}`);
  const rows = (buyer.body.match(/<tr( class="out")?>\s*<td>\s*<strong>/g) ?? []).length;
  console.log(`   invoice item rows ${rows}`);
  if (rows === 0 || buyer.status !== 200 || !/text\/html/.test(buyer.type) || !buyer.body.includes(ref) || !buyer.body.includes('Total pembayaran')
    || notMine.status !== 404 || seller.status !== 200 || seller.body !== buyer.body || anonymous !== 401) throw new Error('invoice pages');
  const view = await browser.newPage({ viewport: { width: 820, height: 1100 } });
  await view.setContent(buyer.body);
  await view.screenshot({ path: 'shots/invoice.png', fullPage: true });
  await view.close();
}, { needs: ["photo entity: remaining checks (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('invoices (seller app): the order page opens its invoice in a new tab', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const [id, ref] = sql(`SELECT t.id, t.reference_number FROM transactions t WHERE EXISTS (SELECT 1 FROM transaction_items i WHERE i.transaction_id = t.id) ORDER BY t.created_at DESC LIMIT 1`).split('|');
  await page.goto(APP + `#/transactions/${id}`);
  const [tab] = await Promise.all([
    page.context().waitForEvent('page'),
    page.getByRole('button', { name: 'Invoice' }).click(),
  ]);
  await tab.waitForFunction((r) => document.body && document.body.innerText.includes(r), ref);
  const text = await tab.evaluate(() => document.body.innerText);
  await tab.screenshot({ path: 'shots/invoice-seller-tab.png', fullPage: true });
  await tab.close();
  console.log(`   invoice tab: ${ref} ${text.includes('Total pembayaran') ? 'with totals' : 'no totals'}`);
  if (!text.includes('Total pembayaran')) throw new Error('the invoice tab did not show the invoice');
});

step('payments (Kasera active): channels synced, checkout asks Kasera, its signed webhook is checked and applied once; Xendit still pays older orders (API + UI)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const { createServer } = await import('node:http');
  const { createHmac } = await import('node:crypto');
  // a fake Kasera Pay API (KASERA_PAY_BASE_URL)
  const asked = [];
  // each payment by its checkout token (checkout_url …/p/{token}): a simulated payment sends its signed webhook
  const payments = {};
  const kasera = createServer((req, res) => {
    let body = '';
    req.on('data', (chunk) => { body += chunk; });
    req.on('end', () => {
      const request = body ? JSON.parse(body) : {};
      asked.push({ method: req.method, path: req.url, request, idempotencyKey: req.headers['idempotency-key'], authorization: req.headers.authorization });
      res.setHeader('Content-Type', 'application/json');
      // test mode: POST /api/v1/checkout/{token}/simulate-payment pays it, then Kasera sends payment.paid
      const simulated = /^\/api\/v1\/checkout\/([^/]+)\/simulate-payment$/.exec(req.url);
      if (simulated) {
        const payment = payments[simulated[1]];
        if (!payment) { res.writeHead(404); res.end('{}'); return; }
        res.end(JSON.stringify({ status: 'succeeded' }));
        const event = JSON.stringify({ id: `evt_sim_${simulated[1]}`, type: 'payment.paid', livemode: false, created_at: new Date().toISOString(),
          data: { payment_request_id: payment.id, amount: payment.amount, fee: 0, net: payment.amount, currency: 'IDR', paid_at: new Date().toISOString(), external_id: payment.external_id, merchant_ref: payment.merchant_ref } });
        const seconds = Math.floor(Date.now() / 1000);
        setTimeout(() => fetch('http://localhost:19000/v1/payments/kasera', { method: 'POST', body: event, headers: { 'Content-Type': 'application/json',
          'Kasera-Signature-V1': `t=${seconds},v1=${createHmac('sha256', 'whsec_e2e_secret').update(`${seconds}.${event}`).digest('hex')}` } }).catch(() => {}), 200);
        return;
      }
      if (req.url === '/v1/payment_methods') {
        res.end(JSON.stringify({ data: [
          { code: 'qris', display_name: 'QRIS', type: 'qr', min_amount: 1, max_amount: 10000000, required_customer_fields: [] },
          { code: 'va_bca', display_name: 'BCA Virtual Account', type: 'payment_code', min_amount: 10000, max_amount: 50000000, required_customer_fields: [] },
        ] }));
        return;
      }
      const method = request.payment_methods?.[0];
      payments[`ck_e2e_${asked.length}`] = { id: `payreq_e2e_${asked.length}`, amount: request.amount, external_id: request.external_id, merchant_ref: request.merchant_ref };
      res.writeHead(201);
      res.end(JSON.stringify({
        id: `payreq_e2e_${asked.length}`, status: 'pending', currency: 'IDR', amount: request.amount, fee: 0, net: request.amount,
        checkout_url: `https://pay.kasera.id/p/ck_e2e_${asked.length}`, payment_method: method, livemode: false,
        expires_at: new Date(Date.now() + request.expires_in_minutes * 60e3).toISOString(),
        payment: method === 'qris' ? { type: 'qr', qr_string: '00020101021226KASERAE2E' } : { type: 'payment_code', payment_code: '8808000012345', bank: 'bca' },
        instructions: { title: 'Cara bayar', steps: ['Buka m-banking', 'Bayar ke kode di atas'] },
      }));
    });
  });
  await new Promise((resolve) => kasera.listen(18998, resolve));
  try {
    // payment_channel sync: Kasera's methods become its channels, one it no longer has is turned off
    sql(`INSERT INTO payment_channels (payment_gateway, name, channel_code, payment_type, minimum_amount, maximum_amount, created_at)
      VALUES (1, 'BNI Lama', 'va_bni_old', 0, 1, 1000000, ${Date.now() * 1e6}) ON CONFLICT DO NOTHING`);
    // not execFileSync: that would block this process, and with it the fake Kasera API the command calls
    const { execFile } = await import('node:child_process');
    const synced = await new Promise((resolve) => execFile('./laukpauk', ['payment_channel', 'sync'], { cwd: BACKEND_DIR },
      (err, stdout, stderr) => resolve(`${stdout}${stderr}${err ? ` (${err.message})` : ''}`)));
    const kaseraChannels = sql(`SELECT string_agg(channel_code || ':' || payment_type || ':' || active, ',' ORDER BY channel_code) FROM payment_channels WHERE payment_gateway = 1`);
    console.log(`   sync: ${/payment channels synced/.test(synced) ? 'done' : synced.slice(-200)}; kasera channels ${kaseraChannels}`);
    if (kaseraChannels !== 'qris:1:true,va_bca:0:true,va_bni_old:0:false') throw new Error('payment_channel sync did not save Kasera\'s methods');
    const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json.data.id_token;
    const channels = (await apiAs(token, 'GET', '/v1/buyer/payment_channels?amount=50000')).json?.data ?? [];
    console.log(`   channels offered: ${channels.map((c) => `${c.channel_code}(${c.payment_type})`).join(', ')}`);
    const bca = channels.find((c) => c.channel_code === 'va_bca');
    if (!bca || channels.length !== 2 || !channels.some((c) => c.channel_code === 'qris')) throw new Error('only Kasera\'s active channels are offered');
    const [variantId, price] = sql(`SELECT v.id, v.sale_price FROM product_variants v JOIN products p ON p.id = v.product_id
      WHERE v.record_status = 0 AND p.record_status = 0 AND p.ready_stock AND v.sale_price > 1000
        AND NOT EXISTS (SELECT 1 FROM promotion_items i WHERE i.product_variant_id = v.id AND i.record_status = 0)
      ORDER BY v.sale_price DESC LIMIT 1`).split('|');
    // over the virtual account's minimum (Rp10.000)
    const quantity = Math.max(1, Math.ceil(20000 / Number(price)));
    const addressId = sql(`SELECT a.id FROM delivery_addresses a JOIN users u ON u.id = a.user_id WHERE u.username = 'tamuref' AND a.record_status = 0 LIMIT 1`);
    const order = async (channelId) => {
      const cart = await apiAs(token, 'POST', '/v1/buyer/cart', { items: [{ product_variant_id: variantId, quantity, note: '' }] });
      const plan = await apiAs(token, 'GET', '/v1/buyer/delivery_plans/now');
      const deliveryTime = (plan.json?.data?.delivery_times ?? []).find((t) => new Date(t) > new Date());
      const created = await apiAs(token, 'POST', '/v1/buyer/transactions', {
        cart_id: cart.json.data.id, items: cart.json.data.items.map((i) => ({ cart_item_id: i.id, buyer_note: '' })),
        recipient_name: 'Tamu Referal', recipient_mobile_phone: '081299990099', buyer_note: '',
        delivery_address_id: addressId, delivery_datetime: deliveryTime, payment_channel_id: channelId,
        points_discounted: false, wallet_discounted: false, wallet_amount: 0,
      });
      if (created.status >= 300) throw new Error(`transaction: ${created.status} ${created.json?.message}`);
      return created.json.data;
    };
    const o = await order(bca.id);
    const call = asked.find((a) => a.method === 'POST' && a.request.external_id === o.id);
    console.log(`   order ${o.reference_number}: ${o.payment_amount}, gateway ${o.payment_gateway}, ${o.payment_reference}, type ${o.payment_type}, code ${o.payment_code}, steps ${o.payment_instructions?.steps?.length}, due ${o.payment_due_date}`);
    if (o.status !== 0 || o.payment_gateway !== 1 || o.payment_type !== 0 || o.payment_code !== '8808000012345' || o.payment_status !== 0 ||
      o.payment_instructions?.steps?.length !== 2 || !o.payment_reference?.startsWith('payreq_e2e_') ||
      call?.path !== '/v1/transactions' || call.idempotencyKey !== o.id || call.authorization !== 'Bearer kp_test_e2e' ||
      call.request.amount !== o.payment_amount || call.request.merchant_ref !== o.reference_number || call.request.payment_methods?.[0] !== 'va_bca' ||
      call.request.customer?.phone !== '+6281299990099' || call.request.delivery_terms_shown !== true || !/^\d{4}-\d{2}-\d{2}$/.test(call.request.delivery_date ?? '')) {
      throw new Error(`the order was not asked of Kasera or its payment not saved: ${JSON.stringify(call?.request)}`);
    }
    // a test-mode payment can be simulated (the buyer app's development builds): Kasera's webhook then pays it
    const s = await order(bca.id);
    const otherBuyer = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'rina', password: Buffer.from('rahasia123').toString('base64') })).json?.data?.id_token;
    // the buyer's event stream opens with a single-use ticket, and says when the payment came
    const ticket = await apiAs(token, 'POST', '/v1/buyer/events/ticket');
    const buyerEvents = await openEventStream('/v1/buyer/events?ticket=' + encodeURIComponent(ticket.json?.data?.ticket ?? ''));
    const reused = await openEventStream('/v1/buyer/events?ticket=' + encodeURIComponent(ticket.json?.data?.ticket ?? ''));
    reused.close();
    const sellerTicket = await apiAs(token, 'POST', '/v1/seller/events/ticket');
    const otherTicket = (await apiAs(otherBuyer, 'POST', '/v1/buyer/events/ticket')).json?.data?.ticket ?? '';
    const asSeller = await openEventStream('/v1/seller/events?ticket=' + encodeURIComponent(otherTicket));
    asSeller.close();
    const noTicket = await openEventStream('/v1/buyer/events');
    noTicket.close();
    // the seller app shows the order; its event stream reloads it once paid, without a navigation
    await page.goto(APP + '#/transactions/' + s.id);
    await page.locator('.badge', { hasText: 'Menunggu pembayaran' }).first().waitFor();
    await page.waitForTimeout(1500); // the seller's stream is open
    const simulate = await apiAs(token, 'POST', `/v1/buyer/transactions/${s.id}/simulate_payment`);
    const simulateCall = asked.find((a) => a.path === `/api/v1/checkout/${Object.keys(payments).find((k) => payments[k].external_id === s.id)}/simulate-payment`);
    let paidStatus = '';
    await until(() => (paidStatus = sql(`SELECT status || ':' || payment_status FROM transactions WHERE id = '${s.id}'`)) === '1:1', null);
    const paidEvent = await buyerEvents.next();
    buyerEvents.close();
    const paidData = JSON.parse(paidEvent?.data ?? '{}');
    const eventsSummary = `ticket ${ticket.status} ${ticket.json?.data?.ticket?.length} until ${ticket.json?.data?.expired_at ? 'set' : '-'}; stream ${buyerEvents.status}; ${paidEvent?.event} ${paidData.event} ${paidData.id === s.id ? 'this order' : paidData.id} unread ${paidData.unread_notifications}; reused ${reused.status}; buyer's ticket on the seller stream ${asSeller.status}; buyer asking a seller ticket ${sellerTicket.status}; none ${noTicket.status}`;
    console.log(`   events: ${eventsSummary}`);
    if (ticket.status !== 201 || buyerEvents.status !== 200 || paidEvent?.event !== 'transaction' || paidData.event !== 'paid' || paidData.id !== s.id ||
      typeof paidData.unread_notifications !== 'number' || reused.status !== 401 || asSeller.status !== 401 || sellerTicket.status !== 401 || noTicket.status !== 401) {
      throw new Error('buyer events: ' + eventsSummary);
    }
    const sellerSaw = await page.locator('.badge', { hasText: /^Dibayar$/ }).first().waitFor({ timeout: 8000 }).then(() => 'paid', () => 'not reloaded');
    const sellerBadge = await page.locator('#inboxBadge').textContent();
    console.log(`   seller app: order ${sellerSaw}, bell badge ${sellerBadge}`);
    if (sellerSaw !== 'paid') throw new Error('the seller app did not reload the order on its event');
    const simulateAgain = await apiAs(token, 'POST', `/v1/buyer/transactions/${s.id}/simulate_payment`);
    const notMine = await apiAs(otherBuyer, 'POST', `/v1/buyer/transactions/${s.id}/simulate_payment`);
    console.log(`   simulate: ${simulate.status} ${simulate.json?.message}; Kasera asked ${simulateCall?.method} ${simulateCall?.path} ${JSON.stringify(simulateCall?.request)}; order ${paidStatus}; again ${simulateAgain.status} ${simulateAgain.json?.message}; other buyer ${notMine.status}`);
    if (simulate.status !== 202 || simulateCall?.request?.outcome !== 'succeeded' || paidStatus !== '1:1' ||
      simulateAgain.status !== 422 || simulateAgain.json?.message !== 'payment: not waiting to be paid' || notMine.status !== 404) {
      throw new Error('payment simulation');
    }
    const event = (amount, id = 'evt_e2e_1') => JSON.stringify({
      id, type: 'payment.paid', livemode: false, created_at: new Date().toISOString(),
      data: { payment_request_id: o.payment_reference, amount, fee: 4000, net: amount - 4000, currency: 'IDR', paid_at: new Date().toISOString(), external_id: o.id, merchant_ref: o.reference_number },
    });
    const sign = (body, secret = 'whsec_e2e_secret', seconds = Math.floor(Date.now() / 1000)) =>
      `t=${seconds},v1=${createHmac('sha256', secret).update(`${seconds}.${body}`).digest('hex')}`;
    const post = (path, body, headers = {}) => page.evaluate(async ({ path, body, headers }) => {
      const r = await fetch('http://localhost:19000' + path, { method: 'POST', headers: { 'Content-Type': 'application/json', ...headers }, body });
      return r.status;
    }, { path, body, headers });
    const paidBody = event(o.payment_amount);
    const results = {
      unsigned: await post('/v1/payments/kasera', paidBody),
      wrongSecret: await post('/v1/payments/kasera', paidBody, { 'Kasera-Signature-V1': sign(paidBody, 'whsec_guess') }),
      replayed: await post('/v1/payments/kasera', paidBody, { 'Kasera-Signature-V1': sign(paidBody, undefined, Math.floor(Date.now() / 1000) - 600) }),
      wrongAmount: await ((body) => post('/v1/payments/kasera', body, { 'Kasera-Signature-V1': sign(body) }))(event(o.payment_amount - 1)),
      throughXendit: await post('/v1/payments/xendit', JSON.stringify({ event: 'payment.capture', created: new Date().toISOString(),
        data: { payment_id: 'py-x', payment_request_id: o.payment_reference, reference_id: o.id, status: 'SUCCEEDED', request_amount: o.payment_amount } }),
      { 'x-callback-token': 'e2e-xendit-token' }),
    };
    const stillPending = sql(`SELECT status FROM transactions WHERE id = '${o.id}'`);
    const paid = await post('/v1/payments/kasera', paidBody, { 'Kasera-Signature-V1': sign(paidBody) });
    const notified = sql(`SELECT count(*) FROM notifications WHERE link = 'transactions' AND link_id = '${o.id}'`);
    const againBody = event(o.payment_amount, 'evt_e2e_2');
    const again = await post('/v1/payments/kasera', againBody, { 'Kasera-Signature-V1': sign(againBody) });
    const row = sql(`SELECT status, payment_status, payment_notification_id, payment_fee, paid_at IS NOT NULL,
      (SELECT count(*) FROM notifications WHERE link = 'transactions' AND link_id = '${o.id}') FROM transactions WHERE id = '${o.id}'`);
    console.log(`   kasera webhook: ${JSON.stringify(results)}; still pending ${stillPending}; paid ${paid} (notifications ${notified}); again ${again}; row ${row}`);
    if (results.unsigned !== 401 || results.wrongSecret !== 401 || results.replayed !== 401 || results.wrongAmount !== 422 || results.throughXendit !== 422 ||
      stillPending !== '0' || paid !== 200 || again !== 200 || row !== `1|1|evt_e2e_1|4000|t|${notified}` || Number(notified) < 1) {
      throw new Error('the Kasera webhook is not authenticated, checked or applied once');
    }
    // an order placed through Xendit before the switch still gets paid through Xendit's webhook
    const old = await order(channels.find((c) => c.channel_code === 'qris').id);
    sql(`UPDATE transactions SET payment_gateway = 0, payment_reference = 'pr-e2e-old' WHERE id = '${old.id}'`);
    const capture = JSON.stringify({ event: 'payment.capture', business_id: 'b-e2e', created: new Date().toISOString(),
      data: { payment_id: 'py-e2e-old', payment_request_id: 'pr-e2e-old', reference_id: old.id, status: 'SUCCEEDED', request_amount: old.payment_amount,
        captures: [{ capture_timestamp: new Date().toISOString(), capture_amount: old.payment_amount }] } });
    const viaKasera = await post('/v1/payments/kasera', capture, { 'Kasera-Signature-V1': sign(capture) });
    const viaXendit = await post('/v1/payments/xendit', capture, { 'x-callback-token': 'e2e-xendit-token' });
    const oldRow = sql(`SELECT status, payment_gateway, payment_notification_id FROM transactions WHERE id = '${old.id}'`);
    console.log(`   older Xendit order: through Kasera's webhook ${viaKasera}, Xendit's ${viaXendit}; row ${oldRow}`);
    if (viaKasera === 200 || viaXendit !== 200 || oldRow !== '1|0|py-e2e-old') throw new Error('an older Xendit order is not paid through Xendit\'s webhook');
    // DOKU (configured, not active): its token request is checked against DOKU's key, then the notification against
    // that token and the secret key, signed over the path DOKU calls (before the router's rewrite)
    {
      const { createSign, createHash } = await import('node:crypto');
      const { readFileSync } = await import('node:fs');
      const d = await order(channels.find((c) => c.channel_code === 'qris').id);
      sql(`UPDATE transactions SET payment_gateway = 2, payment_reference = '   190080000000042' WHERE id = '${d.id}'`);
      const ts = new Date(Date.now() + 7 * 3600e3).toISOString().slice(0, 19) + '+07:00';
      const rsa = (file) => createSign('RSA-SHA256').update(`BRN-E2E|${ts}`).sign(readFileSync(file), 'base64');
      const ask = (signature) => fetch('http://localhost:19000/v1/payments/doku/token', { method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-CLIENT-KEY': 'BRN-E2E', 'X-TIMESTAMP': ts, 'X-SIGNATURE': signature },
        body: '{"grantType":"client_credentials"}' });
      const forgedToken = (await ask(rsa('/tmp/doku_merchant.pem'))).status;
      const tokenResponse = await ask(rsa('/tmp/doku.pem'));
      const tokenBody = await tokenResponse.json();
      const body = JSON.stringify({ partnerServiceId: '   19008', customerNo: '0000000042', virtualAccountNo: '   190080000000042', trxId: d.id,
        paymentRequestId: 'pr-e2e-doku', paidAmount: { value: `${d.payment_amount}.00`, currency: 'IDR' }, trxDateTime: ts }, null, 2);
      const digest = createHash('sha256').update(JSON.stringify(JSON.parse(body))).digest('hex');
      const notify = (path, token = tokenBody.accessToken) => fetch('http://localhost:19000/v1/payments/doku', { method: 'POST', body,
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}`, 'X-TIMESTAMP': ts, 'X-EXTERNAL-ID': '418075533589',
          'X-SIGNATURE': createHmac('sha512', 'doku-e2e-secret').update(`POST:${path}:${token}:${digest}:${ts}`).digest('base64') } }).then((r) => r.status);
      const dokuResults = { forgedToken, token: `${tokenResponse.status} ${tokenBody.responseCode}`, noToken: await notify('/v1/payments/doku', 'x.y'),
        rewrittenPath: await notify('/payments/v1/doku'), paid: await notify('/v1/payments/doku') };
      const dokuRow = sql(`SELECT status, payment_gateway, payment_status, payment_notification_id FROM transactions WHERE id = '${d.id}'`);
      console.log(`   doku: ${JSON.stringify(dokuResults)}; row ${dokuRow}`);
      if (forgedToken !== 401 || dokuResults.token !== '200 2007300' || dokuResults.noToken !== 401 || dokuResults.rewrittenPath !== 401 ||
        dokuResults.paid !== 200 || dokuRow !== '1|2|1|pr-e2e-doku') throw new Error('DOKU\'s token and notification are not checked or applied');
    }
    // a ban: refused while paid orders aren't shipped; then unpaid orders are cancelled and the sessions end. A payment
    // that still comes for a cancelled order (Kasera's link can't be closed) is kept and given back: by the sellers
    // for a deactivated buyer, to the wallet for an active one
    {
      const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
      const buyerId = sql(`SELECT id FROM users WHERE username = 'tamuref'`);
      const o2 = await order(bca.id);
      const o3 = await order(bca.id);
      const ban = () => apiAs(sellerToken, 'PUT', `/v1/seller/users/${buyerId}/deactivate`, { reason: 'Uji E2E' });
      const refused = await ban();
      const unshippedRows = sql(`SELECT string_agg(id::text || '=' || status, ',') FROM transactions WHERE user_id = '${buyerId}' AND status IN (1, 3)`);
      const unshipped = unshippedRows.split(',').map((r) => r.split('=')[0]).join(',');
      let banned, sessions, cancelled, lateBanned, lateActive, walletRow, sellerNotice, buyerNotice, reactivated;
      try {
        sql(`UPDATE transactions SET status = 4 WHERE id IN ('${unshipped.split(',').join("','")}')`);
        banned = await ban();
        sessions = sql(`SELECT count(*) FROM json_web_tokens WHERE user_id = '${buyerId}'`);
        cancelled = sql(`SELECT string_agg(status || ':' || coalesce(payment_status::text, '-') || ':' || (cancelled_by IS NOT NULL), ',' ORDER BY created_at) FROM transactions WHERE id IN ('${o2.id}', '${o3.id}')`);
        const paidEvent = (t, id) => JSON.stringify({ id, type: 'payment.paid', livemode: false, created_at: new Date().toISOString(),
          data: { payment_request_id: t.payment_reference, amount: t.payment_amount, fee: 4000, net: t.payment_amount - 4000, currency: 'IDR', paid_at: new Date().toISOString(), external_id: t.id, merchant_ref: t.reference_number } });
        const walletBefore = Number(sql(`SELECT coalesce(wallet, 0) FROM users WHERE id = '${buyerId}'`));
        const late2 = paidEvent(o2, 'evt_e2e_late_2');
        lateBanned = await post('/v1/payments/kasera', late2, { 'Kasera-Signature-V1': sign(late2) });
        const afterBanned = Number(sql(`SELECT coalesce(wallet, 0) FROM users WHERE id = '${buyerId}'`));
        sellerNotice = sql(`SELECT count(*) FROM notifications n JOIN users u ON u.id = n.user_id WHERE u.role = 'seller' AND n.link_id = '${o2.id}' AND n.subject = 'Pembayaran setelah pembatalan'`);
        reactivated = (await apiAs(sellerToken, 'PUT', `/v1/seller/users/${buyerId}/activate`)).status;
        const late3 = paidEvent(o3, 'evt_e2e_late_3');
        lateActive = await post('/v1/payments/kasera', late3, { 'Kasera-Signature-V1': sign(late3) });
        const again = await post('/v1/payments/kasera', late3, { 'Kasera-Signature-V1': sign(late3) });
        const afterActive = Number(sql(`SELECT coalesce(wallet, 0) FROM users WHERE id = '${buyerId}'`));
        walletRow = sql(`SELECT count(*) || ':' || coalesce(sum(amount), 0) FROM wallets WHERE transaction_id = '${o3.id}' AND wallet_transfer_type = 1 AND description LIKE '%setelah dibatalkan%'`);
        buyerNotice = sql(`SELECT count(*) FROM notifications WHERE user_id = '${buyerId}' AND link_id = '${o3.id}' AND subject = 'Pembayaran dikembalikan'`);
        const rows = sql(`SELECT string_agg(payment_status || ':' || (paid_at > cancelled_at) || ':' || cancellation_refund, ',' ORDER BY created_at) FROM transactions WHERE id IN ('${o2.id}', '${o3.id}')`);
        console.log(`   ban: refused ${refused.status} ${refused.json?.message} (${refused.json?.data?.length} orders); banned ${banned.status}, sessions ${sessions}, unpaid ${cancelled}`);
        console.log(`   late payments: banned buyer ${lateBanned} wallet ${walletBefore}->${afterBanned}, seller notices ${sellerNotice}; reactivated ${reactivated}; active buyer ${lateActive} (again ${again}) wallet ->${afterActive}, row ${walletRow}, buyer notice ${buyerNotice}; orders ${rows}`);
        if (refused.status !== 409 || refused.json?.message !== 'transactions: paid orders not shipped yet' || refused.json?.data?.length !== unshipped.split(',').length ||
          banned.status !== 200 || sessions !== '0' || cancelled !== '8:4:true,8:4:true' ||
          lateBanned !== 200 || afterBanned !== walletBefore || Number(sellerNotice) < 1 || reactivated !== 200 ||
          lateActive !== 200 || again !== 200 || afterActive !== walletBefore + o3.payment_amount || walletRow !== `1:${o3.payment_amount}` || buyerNotice !== '1' ||
          rows !== `1:true:0,1:true:${o3.payment_amount}`) {
          throw new Error('the ban or the late payments are wrong');
        }
        await page.goto(APP + `#/transactions/${o2.id}`);
        await page.getByText('akun pembeli tidak aktif').first().waitFor();
      } finally {
        for (const r of unshippedRows.split(',')) { const [id, status] = r.split('='); sql(`UPDATE transactions SET status = ${status} WHERE id = '${id}'`); }
        sql(`UPDATE users SET status = 'active', deactivated_by = NULL, deactivated_at = NULL, deactivation_reason = NULL WHERE id = '${buyerId}'`);
      }
    }
    await page.goto(APP + `#/transactions/${o.id}`);
    await page.getByText(o.reference_number).first().waitFor();
    const shown = (await page.locator('body').innerText()).replace(/\s+/g, ' ');
    console.log(`   seller page: ${/lunas · lewat Kasera Pay/.test(shown) ? 'lunas · lewat Kasera Pay' : shown.slice(0, 300)}`);
    if (!/lunas · lewat Kasera Pay/.test(shown) || !/biaya gateway/.test(shown)) throw new Error('the seller page does not show the Kasera payment');
  } finally {
    kasera.close();
  }
}, { needs: ["photo entity: remaining checks (API)", "SIMILAR_PRODUCTS_SOURCE: postgres (words, category, bought together) and category, without a model (API)", "notifications API: drafts, photo, send", "referral: the referee gets referee_points when the transaction completes (API)", "notifications: each transaction event notifies the buyer or every seller, linked to the transaction"] });

step('maps: the buyer app geocodes and searches places through the backend, with the server key (API)', async () => {
  const { createServer } = await import('node:http');
  const seen = [];
  const google = createServer((req, res) => {
    let body = '';
    req.on('data', (chunk) => { body += chunk; });
    req.on('end', () => {
      seen.push({ path: req.url, key: req.headers['x-goog-api-key'], body });
      res.setHeader('Content-Type', 'application/json');
      if (req.url.startsWith('/geocode')) res.end(JSON.stringify({ status: 'OK', results: [{ formatted_address: 'Jl. E2E No.1, Jakarta' }] }));
      // written by hand: a JavaScript number would already round the latitude
      else res.end('{"places":[{"displayName":{"text":"Pasar E2E"},"formattedAddress":"Jl. Pasar, Jakarta","location":{"latitude":-6.1659849123456789,"longitude":106.8}}]}');
    });
  });
  await new Promise((resolve) => google.listen(18996, resolve));
  try {
    const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'tamuref', password: Buffer.from('rahasia123').toString('base64') })).json?.data?.id_token;
    const noToken = (await apiAs(null, 'GET', '/v1/buyer/geocode?latitude=-6.2&longitude=106.8')).status;
    const geocode = await apiAs(token, 'GET', '/v1/buyer/geocode?latitude=-6.2&longitude=106.8');
    const bad = (await apiAs(token, 'GET', '/v1/buyer/geocode?latitude=99&longitude=106.8')).status;
    const places = await apiAs(token, 'GET', '/v1/buyer/places?q=pasar');
    const empty = await apiAs(token, 'GET', '/v1/buyer/places?q=');
    console.log(`   maps: no token ${noToken}; geocode ${geocode.status} ${JSON.stringify(geocode.json?.data)}; bad ${bad}; places ${places.status} ${JSON.stringify(places.json?.data)}; empty ${JSON.stringify(empty.json?.data)}; google saw ${seen.map((s) => s.path.split('?')[0] + ':' + (s.key ?? new URLSearchParams(s.path.split('?')[1]).get('key'))).join(', ')}`);
    if (noToken !== 401 || geocode.status !== 200 || geocode.json?.data?.address !== 'Jl. E2E No.1, Jakarta' || bad !== 400 ||
      places.status !== 200 || JSON.stringify(places.json?.data) !== JSON.stringify([{ name: 'Pasar E2E', address: 'Jl. Pasar, Jakarta', latitude: '-6.1659849123456789', longitude: '106.8' }]) ||
      !Array.isArray(empty.json?.data) || empty.json.data.length !== 0 || seen.length !== 2) {
      throw new Error('the maps endpoints are wrong');
    }
  } finally {
    google.close();
  }
}, { needs: ["SIMILAR_PRODUCTS_SOURCE: postgres (words, category, bought together) and category, without a model (API)", "referral: the referee gets referee_points when the transaction completes (API)"] });

step('account deletion: refused while an order is open, a payout pending or the wallet not empty; then anonymized, and its number blocked from signing up (API + seller UI)', async () => {
  const psql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const pw = Buffer.from('rahasia123').toString('base64');
  const signUp = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Hapus Saya', username: 'hapussaya', mobile_phone: '081299990777', password: pw });
  const token = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: 'hapussaya', password: pw })).json?.data?.id_token;
  const id = signUp.json?.data?.id;
  if (signUp.status !== 201 || !token) throw new Error(`sign-up: ${signUp.status} ${signUp.json?.message}`);
  psql(`INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude, destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at)
    VALUES (0, '${id}', '106.8', '-6.2', '106.81', '-6.21', 1000, 1, 'Jl. Rahasia 1', '', 'Rumah', true, 0, 0)`);
  const del = (password) => apiAs(token, 'DELETE', '/v1/buyer/users/me', { password: Buffer.from(password).toString('base64') });
  // an open order, a pending payout and money in the wallet each refuse it (borrowed for the check, then put back)
  const order = psql(`SELECT id || '|' || user_id FROM transactions WHERE status NOT IN (7, 8) LIMIT 1`).split('|');
  const payout = psql(`SELECT id || '|' || user_id || '|' || status FROM payouts LIMIT 1`).split('|');
  const refusals = {};
  try {
    refusals.wrongPassword = (await del('salah1234')).json?.message;
    psql(`UPDATE transactions SET user_id = '${id}' WHERE id = '${order[0]}'`);
    refusals.order = (await del('rahasia123')).json?.message;
    psql(`UPDATE transactions SET user_id = '${order[1]}' WHERE id = '${order[0]}'`);
    if (payout[0]) {
      psql(`UPDATE payouts SET user_id = '${id}', status = 0 WHERE id = '${payout[0]}'`);
      refusals.payout = (await del('rahasia123')).json?.message;
      psql(`UPDATE payouts SET user_id = '${payout[1]}', status = ${payout[2]} WHERE id = '${payout[0]}'`);
    }
    psql(`UPDATE users SET wallet = 5000 WHERE id = '${id}'`);
    refusals.wallet = (await del('rahasia123')).json?.message;
  } finally {
    psql(`UPDATE transactions SET user_id = '${order[1]}' WHERE id = '${order[0]}'`);
    if (payout[0]) psql(`UPDATE payouts SET user_id = '${payout[1]}', status = ${payout[2]} WHERE id = '${payout[0]}'`);
    psql(`UPDATE users SET wallet = NULL WHERE id = '${id}'`);
  }
  console.log(`   refusals: ${JSON.stringify(refusals)}`);
  if (refusals.wrongPassword !== 'password: invalid' || refusals.order !== 'transactions: an order is still open' ||
    (payout[0] && refusals.payout !== 'payouts: a payout is still pending') || refusals.wallet !== 'wallet: not empty, request a payout first') {
    throw new Error('account deletion refusals');
  }
  // what the buyer viewed and bought goes with the account
  const someProduct = psql(`SELECT id FROM products WHERE record_status = 0 LIMIT 1`);
  await apiAs(token, 'POST', `/v1/buyer/products/${someProduct}/views`);
  psql(`INSERT INTO product_purchases VALUES ('${id}', '${someProduct}', 1, 0, 0)`);
  await apiAs(token, 'POST', '/v1/buyer/search_histories', { keyword: 'rahasia' });
  const deleted = await del('rahasia123');
  const historyLeft = psql(`SELECT (SELECT count(*) FROM product_views WHERE user_id = '${id}') || '|' || (SELECT count(*) FROM product_purchases WHERE user_id = '${id}') || '|' || (SELECT count(*) FROM search_histories WHERE user_id = '${id}')`);
  console.log(`   history before|after deletion: 1|1|1 -> ${historyLeft}`);
  if (historyLeft !== '0|0|0') throw new Error('the buyer history outlived the account');
  const row = psql(`SELECT status || '|' || name || '|' || (mobile_phone LIKE 'deleted:%') || '|' || (username = '') || '|' || (encrypted_password IS NULL) || '|' || (referral_code = '') || '|' || (deleted_mobile_phone_hash <> '') FROM users WHERE id = '${id}'`);
  const leftovers = psql(`SELECT (SELECT count(*) FROM delivery_addresses WHERE user_id = '${id}') || '|' || (SELECT count(*) FROM json_web_tokens WHERE user_id = '${id}') || '|' || (SELECT count(*) FROM users WHERE deleted_mobile_phone_hash <> '')`);
  const after = (await apiAs(token, 'GET', '/v1/buyer/users/me')).status;
  const signIn = (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login: '081299990777', password: pw })).status;
  const again = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Hapus Lagi', username: 'hapuslagi', mobile_phone: '081299990777', password: pw });
  // the block follows the setting: 0 days lets the number sign up again
  psql(`UPDATE setting SET deleted_mobile_phone_block_in_days = 0`);
  const unblocked = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Hapus Lagi', username: 'hapuslagi', mobile_phone: '081299990777', password: pw });
  psql(`UPDATE setting SET deleted_mobile_phone_block_in_days = 365`);
  console.log(`   deleted ${deleted.status}; row ${row}; addresses|jwts|hashes ${leftovers}; me ${after}; sign-in ${signIn}; sign-up again ${again.status} ${again.json?.message}; with 0 days ${unblocked.status}`);
  if (deleted.status !== 204 || row !== 'deleted|Akun dihapus|true|true|true|true|true' || !leftovers.startsWith('0|0|') || after !== 401 || signIn !== 400 ||
    again.status !== 422 || again.json?.message !== 'mobile_phone: blocked after account deletion' || unblocked.status !== 201) {
    throw new Error('the account was not deleted and its number blocked');
  }
  // the web page (/hapus-akun): the number or username, the code sent from the account's WhatsApp, deleted
  const webId = psql(`SELECT id FROM users WHERE username = 'hapuslagi'`);
  const unknown = await apiAs(null, 'POST', '/v1/buyer/users/deletion/request', { login: 'tidakadaakun' });
  const unknownPoll = (await apiAs(null, 'POST', '/v1/buyer/users/deletion', { login: 'tidakadaakun', challenge: unknown.json?.data?.challenge })).status;
  await page.goto('http://localhost:19000/hapus-akun');
  await page.getByRole('heading', { name: 'Hapus akun pembeli' }).waitFor();
  await page.fill('#login', 'hapuslagi');
  await page.check('#understood');
  await page.click('#send');
  await page.locator('#code').filter({ hasText: /^\d{6}$/ }).waitFor();
  const link = await page.getAttribute('#whatsapp', 'href');
  const beforeCode = psql(`SELECT status FROM users WHERE id = '${webId}'`);
  const webhook = await whatsappSays('+6281299990777', whatsappText(link));
  await page.locator('#result', { hasText: 'Akun Anda sudah dihapus' }).waitFor({ timeout: 15000 });
  const webRow = psql(`SELECT status || '|' || (username = '') FROM users WHERE id = '${webId}'`);
  console.log(`   web page: unknown login ${unknown.status} with a code ${/^\d{6}$/.test(unknown.json?.data?.code ?? '')}, poll ${unknownPoll}; before the code ${beforeCode}; webhook ${webhook}; row ${webRow}`);
  if (unknown.status !== 200 || unknownPoll !== 202 || beforeCode !== 'active' || webRow !== 'deleted|true') throw new Error('the web page did not delete the account');
  // retention: 11 years later the daily cleanup (also `laukpauk account cleanup`) forgets the number's hash (block
  // over), the notifications and WhatsApp messages (after 5 years) and what identifies the buyer on their orders and
  // the address they were sent to (after 10)
  {
    const elevenYearsAgo = `(extract(epoch FROM now() - interval '11 years') * 1000000000)::bigint`;
    const order = psql(`SELECT id FROM transactions WHERE status = 7 LIMIT 1`);
    const addressA = psql(`INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude, destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at, deleted_at, deletion_reason)
      VALUES (1, '${id}', '106.8', '-6.2', '106.82', '-6.22', 1000, 1, 'Jl. Lama 2', 'pagar hijau', 'Kantor', false, 0, 0, 0, 'account deleted') RETURNING id`).split('\n')[0];
    const addressB = psql(`INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude, destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at, deleted_at, deletion_reason)
      VALUES (1, '${id}', '106.8', '-6.2', '106.83', '-6.23', 1000, 1, 'Jl. Lama 3', '', 'Kos', false, 0, 0, 0, 'account deleted') RETURNING id`).split('\n')[0];
    const other = psql(`SELECT id FROM transactions WHERE status = 7 AND id <> '${order}' LIMIT 1`);
    psql(`UPDATE transactions SET user_id = '${id}', delivery_address_id = '${addressA}' WHERE id = '${order}'`);
    psql(`UPDATE transactions SET user_id = '${id}', delivery_address_id = '${addressB}' WHERE id = '${other}'`);
    psql(`INSERT INTO notifications (user_id, notification_type, subject, body, params, created_by, created_at) VALUES ('${id}', 'transaction', 'Uji', 'Uji', '{}', '${id}', 0)`);
    psql(`INSERT INTO messages (user_id, mobile_phone, message_type, body, created_at, updated_at) VALUES ('${id}', '+6281299990777', 'text', 'Uji', 0, 0)`);
    psql(`UPDATE users SET deactivated_at = ${elevenYearsAgo} WHERE id = '${id}'`);
    const before = psql(`SELECT (deleted_mobile_phone_hash <> '') FROM users WHERE id = '${id}'`);
    execFileSync('./laukpauk', ['account', 'cleanup'], { cwd: BACKEND_DIR, env: process.env });
    const after = psql(`SELECT (u.deleted_mobile_phone_hash = '') || '|' || (SELECT count(*) FROM notifications WHERE user_id = u.id) || '|' || (SELECT count(*) FROM messages WHERE user_id = u.id)
      || '|' || (SELECT string_agg(DISTINCT recipient_name || ':' || recipient_mobile_phone || ':' || delivery_street_address || ':' || delivery_destination_latitude || ':' || delivery_address_id::text, ',') FROM transactions WHERE user_id = u.id)
      || '|' || (SELECT string_agg(id::text || ':' || street_address || ':' || label || ':' || destination_latitude, ',') FROM delivery_addresses WHERE user_id = u.id)
      FROM users u WHERE u.id = '${id}'`);
    const amounts = psql(`SELECT count(*) FROM transactions WHERE id IN ('${order}', '${other}') AND payment_amount + wallet_amount >= 0 AND created_at > 0`);
    console.log(`   cleanup: hash before ${before}; after ${after}; amounts kept ${amounts}`);
    const [cleared, notifications, messages, orders, addresses] = after.split('|');
    const kept = orders.split(':').pop();
    if (before !== 't' || cleared !== 'true' || notifications !== '0' || messages !== '0' || orders !== `:::0:${kept}` ||
      addresses !== `${kept}:::0` || ![addressA, addressB].includes(kept) || amounts !== '2') {
      throw new Error('the cleanup of a deleted account is wrong');
    }
  }
  // the seller sees it as deleted, with nothing to manage
  await page.goto(APP + '#/users?role=buyer&status=deleted');
  const shown = page.locator('tr', { hasText: 'Akun dihapus' });
  await shown.locator('.badge', { hasText: 'Dihapus' }).first().waitFor();
  if (await shown.locator('button').count() !== 0) throw new Error('a deleted account can be managed');
  const rowText = await shown.first().innerText();
  if (/deleted:/.test(rowText) || !rowText.includes('—') || /Belum dikonfirmasi/.test(rowText)) throw new Error(`a deleted account's placeholder number shows: ${rowText}`);
}, { needs: ["photo entity: remaining checks (API)", "search cleanup: misses not repeated for 90 days go, recent ones stay (CLI)", "codes sent from the account's WhatsApp", "login: a locked seller unlocks with a code sent from WhatsApp", "notifications: each transaction event notifies the buyer or every seller, linked to the transaction", "payouts: a buyer asks, the seller rejects then transfers, and the wallet follows (API + UI)", "payments (Kasera active): channels synced, checkout asks Kasera, its signed webhook is checked and applied once; Xendit still pays older orders (API + UI)"] });

step('account deletion of a banned buyer: allowed on /hapus-akun, its number blocked for good (API)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const pw = Buffer.from('rahasia123').toString('base64');
  const signUp = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Pembeli Diblokir', username: 'diblokir', mobile_phone: '081299990888', password: pw });
  if (signUp.status !== 201) throw new Error(`sign-up: ${signUp.status} ${signUp.json?.message}`);
  const id = signUp.json.data.id;
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const banned = await apiAs(sellerToken, 'PUT', `/v1/seller/users/${id}/deactivate`, { reason: 'Penipuan' });
  if (banned.status !== 200) throw new Error(`deactivate: ${banned.status} ${banned.json?.message}`);
  // the web flow: a code for the banned account, sent from its WhatsApp, then the poll deletes it
  const del = async () => {
    const req = await apiAs(null, 'POST', '/v1/buyer/users/deletion/request', { login: 'diblokir' });
    if (req.status !== 200) throw new Error(`deletion request: ${req.status}`);
    await whatsappSays('+6281299990888', whatsappText(req.json.data.whatsapp));
    return apiAs(null, 'POST', '/v1/buyer/users/deletion', { login: 'diblokir', challenge: req.json.data.challenge });
  };
  // money in the wallet: a banned buyer can't sign in for a payout, so the seller settles it
  sql(`UPDATE users SET wallet = 1000 WHERE id = '${id}'`);
  const walletRefusal = await del();
  sql(`UPDATE users SET wallet = 0 WHERE id = '${id}'`);
  const deleted = await del();
  const row = sql(`SELECT status || '|' || deleted_mobile_phone_blocked_permanently || '|' || (deleted_mobile_phone_hash <> '') FROM users WHERE id = '${id}'`);
  console.log(`   banned: wallet ${walletRefusal.status} ${walletRefusal.json?.message}; deleted ${deleted.status}; row ${row}`);
  if (walletRefusal.status !== 422 || walletRefusal.json?.message !== 'wallet: not empty, contact the seller' || deleted.status !== 204 || row !== 'deleted|true|true') throw new Error('a banned buyer could not delete the account');
  // blocked for good: with no block period, and after the 10-year cleanup of number hashes
  sql(`UPDATE setting SET deleted_mobile_phone_block_in_days = 0`);
  const again = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Coba Lagi', username: 'cobalagi', mobile_phone: '081299990888', password: pw });
  sql(`UPDATE setting SET deleted_mobile_phone_block_in_days = 365`);
  sql(`UPDATE users SET deactivated_at = ${(Date.now() - 11 * 365 * 864e5) * 1e6} WHERE id = '${id}'`);
  await new Promise((resolve, reject) => childProcess.execFile('./laukpauk', ['account', 'cleanup'], { cwd: BACKEND_DIR }, (e) => (e ? reject(e) : resolve())));
  const hashKept = sql(`SELECT deleted_mobile_phone_hash <> '' FROM users WHERE id = '${id}'`);
  const later = await apiAs(null, 'POST', '/v1/buyer/users', { name: 'Coba Lagi', username: 'cobalagi', mobile_phone: '081299990888', password: pw });
  console.log(`   sign-up with its number: no period ${again.status}, after the cleanup ${later.status} (hash kept ${hashKept})`);
  if (again.status !== 422 || later.status !== 422 || hashKept !== 't') throw new Error('the banned number was unblocked');
  // the page says so
  const pageText = await (await fetch('http://localhost:19000/hapus-akun')).text();
  if (!pageText.includes('tidak bisa dipakai mendaftar lagi')) throw new Error('/hapus-akun does not mention banned accounts');
});

step('a notification target belongs to the session that registered it: signing out or the session being deleted removes it (API)', async () => {
  const psql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const signIn = async () => (await apiAs(null, 'POST', '/v1/seller/users/sign_in', { login: LOGIN, password: Buffer.from(PASSWORD).toString('base64') })).json?.data?.id_token;
  const sub = (token) => JSON.parse(Buffer.from(token.split('.')[1], 'base64url').toString()).sub;
  const target = (fid) => psql(`SELECT json_web_token_id FROM notification_targets WHERE firebase_installation_id = '${fid}'`);
  const first = await signIn();
  const second = await signIn();
  const saved = await apiAs(first, 'POST', '/v1/seller/notification_targets', { fid: 'fid-e2e-session-1' });
  const savedSession = target('fid-e2e-session-1');
  // the same device registered from another session moves to it
  await apiAs(second, 'POST', '/v1/seller/notification_targets', { fid: 'fid-e2e-session-1' });
  const movedSession = target('fid-e2e-session-1');
  await apiAs(first, 'POST', '/v1/seller/notification_targets', { fid: 'fid-e2e-session-2' });
  // signed out elsewhere: the first session's row is deleted
  psql(`DELETE FROM json_web_tokens WHERE id = '${sub(first)}'`);
  const afterDelete = [target('fid-e2e-session-1') !== '', target('fid-e2e-session-2') !== ''];
  const signedOut = await apiAs(second, 'DELETE', '/v1/seller/users/sign_out');
  const afterSignOut = target('fid-e2e-session-1');
  console.log(`   saved ${saved.status} to session ${savedSession === sub(first)}; moved ${movedSession === sub(second)}; after the first session was deleted ${JSON.stringify(afterDelete)}; sign-out ${signedOut.status}, left '${afterSignOut}'`);
  if (saved.status !== 201 || savedSession !== sub(first) || movedSession !== sub(second) || afterDelete[0] !== true || afterDelete[1] !== false ||
    signedOut.status >= 300 || afterSignOut !== '') throw new Error('a notification target does not follow its session');
});

step('dashboard: buyers, orders and profit of a period from the daily statistics (API + page)', async () => {
  const childProcess = await import('node:child_process');
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const backendDir = BACKEND_DIR;
  const sellerToken = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const out = {};
  const fail = (what) => {
    for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
    throw new Error(what);
  };
  // every day with orders, recomputed now (run also refreshes today and yesterday every 10 minutes)
  const rebuild = childProcess.spawnSync('./laukpauk', ['statistics', 'rebuild'], { cwd: backendDir, env: process.env, encoding: 'utf8', timeout: 120000 });
  out.rebuild = `exit ${rebuild.status} ${(/(\d+) days recomputed/.exec(rebuild.stdout + rebuild.stderr) ?? [])[1]} days`;
  if (rebuild.status !== 0) fail('statistics rebuild');
  // the same numbers straight from the orders (the tables' own columns), from the first order's day to today: an
  // order counts on the days it was placed, completed or cancelled (a test may have moved a completion earlier)
  const first = sql(`SELECT to_char(to_timestamp(min(created_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') FROM transactions`);
  const today = sql(`SELECT to_char(now() AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD')`);
  const firstNs = `(extract(epoch from ('${first}'::timestamp AT TIME ZONE 'Asia/Jakarta')) * 1e9)::bigint`;
  const [completed, grossSales, paid, deliveryCosts, paymentFees] = sql(`SELECT count(1), coalesce(sum(revised_shopping_cost), 0),
    coalesce(sum(revised_payment_amount + wallet_discount), 0), coalesce(sum(delivery_actual_cost), 0), coalesce(sum(payment_fee), 0)
    FROM transactions WHERE status = 7 AND completed_at >= ${firstNs}`).split('|').map(Number);
  const costOfGoods = Number(sql(`SELECT coalesce(sum(i.cost_price * i.revised_quantity), 0) FROM transaction_items i JOIN transactions t ON t.id = i.transaction_id
    WHERE t.status = 7 AND t.completed_at >= ${firstNs} AND NOT i.out_of_stock AND i.revised_quantity > 0`));
  const [created, buyers] = sql(`SELECT count(1), count(DISTINCT user_id) FROM transactions`).split('|').map(Number);
  const cancelled = Number(sql(`SELECT count(1) FROM transactions WHERE status = 8 AND cancelled_at >= ${firstNs}`));
  // when the orders' dates fall (a seeded order may carry dates outside the days it was placed)
  out.dates = sql(`SELECT to_char(to_timestamp(min(created_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI') || ' .. ' || to_char(to_timestamp(max(created_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI')
    || ' completed ' || coalesce(to_char(to_timestamp(min(completed_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD'), '-') || '..' || coalesce(to_char(to_timestamp(max(completed_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD'), '-')
    || ' cancelled ' || coalesce(to_char(to_timestamp(min(cancelled_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD'), '-') || '..' || coalesce(to_char(to_timestamp(max(cancelled_at) / 1e9) AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD'), '-') FROM transactions`);
  const newBuyers = Number(sql(`SELECT count(1) FROM users WHERE role = 'buyer' AND created_at >= ${firstNs}`));
  const r = await apiAs(sellerToken, 'GET', `/v1/seller/dashboard?period_start=${first}T00:00:00%2B07:00&period_end=${today}T23:59:59%2B07:00`);
  const d = r.json?.data;
  const t = d?.totals ?? {};
  out.period = `${r.status} ${d?.period_start}..${d?.period_end} ${d?.interval} previous ${d?.previous_period_start}..${d?.previous_period_end}`;
  out.orders = `created ${t.created_orders}/${created} completed ${t.completed_orders}/${completed} cancelled ${t.cancelled_orders}/${cancelled}`;
  out.buyers = `new ${t.new_buyers}/${newBuyers} ordering ${t.ordering_buyers}/${buyers} first ${t.first_time_buyers}`;
  out.money = `sales ${t.gross_sales}/${grossSales} revenue ${t.revenue}/${paid} cogs ${t.cost_of_goods}/${costOfGoods} net ${t.net_profit}/${paid - costOfGoods - deliveryCosts - paymentFees}`;
  if (r.status !== 200 || d.period_start !== first || d.period_end !== today) fail('dashboard period');
  if (t.created_orders !== created || t.completed_orders !== completed || t.cancelled_orders !== cancelled) fail('order counts');
  if (t.new_buyers !== newBuyers || t.ordering_buyers !== buyers || t.first_time_buyers !== buyers) fail('buyer counts');
  if (t.gross_sales !== grossSales || t.revenue !== paid || t.cost_of_goods !== costOfGoods
    || t.net_profit !== paid - costOfGoods - deliveryCosts - paymentFees || t.gross_profit !== grossSales - costOfGoods
    || t.discounts !== t.gross_sales + t.delivery_fees - t.revenue) fail('money');
  if (completed && d.average_order_value !== Math.trunc(paid / completed)) fail('average order value');
  // the series covers every day (or month) of the period and adds up to the totals
  const seriesRevenue = d.series.reduce((sum, s) => sum + s.revenue, 0);
  const seriesCreated = d.series.reduce((sum, s) => sum + s.created_orders, 0);
  out.series = `${d.series.length} points, revenue ${seriesRevenue}, created ${seriesCreated}, first ${d.series[0]?.date}`;
  if (seriesRevenue !== t.revenue || seriesCreated !== t.created_orders || d.series[0]?.date.slice(0, 7) !== first.slice(0, 7)) fail('series');
  // nothing before the first order: the previous period is all zeros
  if (Object.values(d.previous).some((v) => v !== 0)) fail('previous period');
  // best sellers: most orders first, at most the setting's count
  const best = d.best_selling_products;
  out.best = best.map((p) => `${p.product_name}:${p.orders}`).join(', ');
  if (best.some((p, i) => i > 0 && best[i - 1].orders < p.orders)) fail('best sellers order');
  const setting = (await apiAs(sellerToken, 'GET', '/v1/seller/setting')).json?.data;
  if (setting?.best_selling_products_count !== 10 || best.length > 10) fail('best_selling_products_count default');
  const tooMany = await apiAs(sellerToken, 'POST', '/v1/seller/setting', { ...setting, best_selling_products_count: 51 });
  const one = await apiAs(sellerToken, 'POST', '/v1/seller/setting', { ...setting, best_selling_products_count: 1 });
  const fewer = (await apiAs(sellerToken, 'GET', `/v1/seller/dashboard?period_start=${first}T00:00:00%2B07:00&period_end=${today}T23:59:59%2B07:00`)).json?.data;
  await apiAs(sellerToken, 'POST', '/v1/seller/setting', { ...setting });
  out.setting = `51 → ${tooMany.status} ${tooMany.json?.message}; 1 → ${one.status}, ${fewer?.best_selling_products?.length} listed`;
  if (tooMany.status !== 400 || one.status >= 300 || (best.length && fewer?.best_selling_products?.length !== 1)) fail('best_selling_products_count');
  // the period is checked
  const bad = async (query) => {
    const x = await apiAs(sellerToken, 'GET', `/v1/seller/dashboard?${query}`);
    return `${x.status} ${x.json?.message}`;
  };
  out.missing = await bad(`period_end=${today}T00:00:00%2B07:00`);
  out.reversed = await bad(`period_start=${today}T00:00:00%2B07:00&period_end=2020-01-01T00:00:00%2B07:00`);
  out.week = await bad(`period_start=${today}T00:00:00%2B07:00&period_end=${today}T00:00:00%2B07:00&interval=week`);
  out.tooLongByDay = await bad(`period_start=2024-01-01T00:00:00%2B07:00&period_end=${today}T00:00:00%2B07:00&interval=day`);
  out.buyerRefused = (await apiAs(null, 'GET', `/v1/seller/dashboard?period_start=${today}T00:00:00%2B07:00&period_end=${today}T00:00:00%2B07:00`)).status;
  if (out.missing !== '400 period_start: is invalid' || out.reversed !== '400 period_start: must not be after period_end'
    || out.week !== '400 interval: must be day or month' || !out.tooLongByDay.startsWith('400') || out.buyerRefused !== 401) fail('period checks');
  // the page: the period's numbers, the period buttons and the chart's metric
  await page.goto(APP + `#/dashboard?start=${first}&end=${today}`);
  await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
  const netText = await page.evaluate((v) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(v), t.net_profit);
  await page.locator('.card', { hasText: 'Laba bersih' }).first().getByText(netText, { exact: true }).waitFor();
  if (await page.locator('svg.dashboard-chart rect').count() !== d.series.length) fail('chart bars');
  await page.getByRole('button', { name: '7 hari' }).click();
  await page.waitForURL(/#\/dashboard\?period=7d/);
  await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
  await page.getByLabel('Data grafik').selectOption('net_profit');
  await page.waitForURL(/metric=net_profit/);
  await page.locator('svg.dashboard-chart[aria-label="Laba bersih"]').waitFor();
  out.page = `7 days: ${await page.locator('svg.dashboard-chart rect').count()} bars`;
  if (await page.locator('svg.dashboard-chart rect').count() !== 7) fail('7-day chart');
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
});

step('graceful stop: SIGTERM lets the running request finish, refuses new ones, stops the jobs and tasks, exits 0 (API)', async () => {
  const childProcess = await import('node:child_process');
  const http = await import('node:http');
  const backendDir = BACKEND_DIR;
  const out = {};
  const fail = (what) => {
    for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
    throw new Error(what);
  };
  // a fake Bot API answering after 2 s: the bot's reply keeps a webhook request running that long
  const fake = http.createServer((req, res) => {
    req.resume();
    req.on('end', () => setTimeout(() => {
      res.setHeader('Content-Type', 'application/json');
      res.end(JSON.stringify({ ok: true, result: { message_id: 1 } }));
    }, 2000));
  });
  await new Promise((resolve) => fake.listen(19011, resolve));
  const env = { ...process.env, PORT: '19007', SHUTDOWN_TIMEOUT: '10s', MESSAGING_CHANNEL: 'telegram', TELEGRAM_BASE_URL: 'http://localhost:19011',
    TELEGRAM_BOT_TOKEN: '123:e2e', TELEGRAM_BOT_USERNAME: 'laukpauk_e2e_bot', TELEGRAM_WEBHOOK_SECRET_TOKEN: 'e2e-secret' };
  const proc = childProcess.spawn('./laukpauk', ['run'], { cwd: backendDir, env, stdio: ['ignore', 'pipe', 'pipe'] });
  let log = '';
  proc.stdout.on('data', (d) => { log += d; });
  proc.stderr.on('data', (d) => { log += d; });
  const exited = new Promise((resolve) => proc.on('exit', (code, signal) => resolve({ code, signal, at: Date.now() })));
  try {
    const deadline = Date.now() + 60000;
    for (;;) {
      try { if ((await fetch('http://localhost:19007/ping')).ok) break; } catch {}
      if (proc.exitCode !== null || Date.now() > deadline) fail(`backend did not start: ${log.slice(-500)}`);
      await new Promise((r) => setTimeout(r, 500));
    }
    // one process: no prefork children
    out.children = childProcess.spawnSync('pgrep', ['-P', String(proc.pid)], { encoding: 'utf8' }).stdout.trim().split('\n').filter(Boolean).length;
    // a request that takes ~2 s, SIGTERM while it runs
    const started = Date.now();
    const running = fetch('http://localhost:19007/v1/telegram/webhook', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Telegram-Bot-Api-Secret-Token': 'e2e-secret' },
      body: JSON.stringify({ update_id: 1, message: { message_id: 1, from: { id: 9100 }, chat: { id: 9100, type: 'private' }, text: 'halo' } }),
    }).then((r) => ({ status: r.status, at: Date.now() }), (e) => ({ status: `error ${e.message}`, at: Date.now() }));
    await new Promise((r) => setTimeout(r, 500));
    proc.kill('SIGTERM');
    await new Promise((r) => setTimeout(r, 300));
    // stopping: no new connections
    out.newRequest = await fetch('http://localhost:19007/ping').then((r) => `${r.status}`, (e) => `refused (${e.cause?.code ?? e.message})`);
    const request = await running;
    const exit = await Promise.race([exited, new Promise((r) => setTimeout(() => r(null), 20000))]);
    out.runningRequest = `${request.status} after ${request.at - started} ms`;
    out.exit = exit ? `code ${exit.code} signal ${exit.signal}, ${exit.at - started} ms after the request started` : 'still running after 20 s';
    out.log = ['stopping: waiting up to 10s', 'http: stopped', 'cron: stopped', '"stopped"'].map((s) => `${s} ${log.includes(s)}`).join(', ');
    for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${v}`);
    if (!exit) {
      // where it hangs: a goroutine dump
      const before = log.length;
      proc.kill('SIGQUIT');
      await new Promise((r) => setTimeout(r, 2000));
      const dump = log.slice(before).split('\n\n').filter((g) => /laukpauk|franz-go/.test(g) && !/runtime\.gopark\n[^\n]*\n[^\n]*net\/http/.test(g));
      for (const g of dump.slice(0, 25)) console.log('   DUMP ' + g.split('\n').filter((l) => /goroutine|laukpauk\/|franz-go/.test(l)).slice(0, 12).join(' | '));
    }
    if (out.children !== 0) fail('prefork children');
    if (request.status !== 200 || request.at - started < 1800) fail('the running request was cut');
    if (!out.newRequest.startsWith('refused')) fail('a new request was taken while stopping');
    if (!exit || exit.code !== 0 || exit.at < request.at) fail('exit');
    if (!log.includes('http: stopped') || !log.includes('cron: stopped') || !log.includes('stopping: waiting up to 10s')) fail('stop log');
  } finally {
    if (proc.exitCode === null) proc.kill('SIGKILL');
    fake.close();
  }
});

// --- coverage: the routes no step above calls ---

const sellerToken = () => page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
const buyerToken = async (login = 'tamuref', password = 'rahasia123') =>
  (await apiAs(null, 'POST', '/v1/buyer/users/sign_in', { login, password: Buffer.from(password).toString('base64') })).json?.data?.id_token;
const uploadPhoto = async (token, table) => {
  const r = await fetch(`http://localhost:19000/v1/seller/photos/${table}`, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/png' }, body: readPhoto(PHOTO) });
  return (await r.json()).data?.filename;
};
const expect = (ok, what) => { if (!ok) throw new Error(what); };

step('delivery addresses: a buyer adds, reads, edits, picks the main one and deletes, distances by road (API)', async () => {
  // a fake Routes API (computeRouteMatrix): 3.5 km for any pin, 7 km once moved east of 98.7
  const { createServer } = await import('node:http');
  const asked = [];
  const routes = createServer((req, res) => {
    let body = '';
    req.on('data', (c) => { body += c; });
    req.on('end', () => {
      const b = JSON.parse(body);
      asked.push({ key: req.headers['x-goog-api-key'], mask: req.headers['x-goog-fieldmask'], body: b });
      const east = b.destinations[0].waypoint.location.latLng.longitude > 98.7;
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([{ originIndex: 0, destinationIndex: 0, distanceMeters: east ? 7000 : 3500, condition: 'ROUTE_EXISTS' }]));
    });
  });
  await new Promise((resolve) => routes.listen(18994, resolve));
  try {
    const token = await buyerToken();
    const add = (pin, label, main) => apiAs(token, 'POST', '/v1/buyer/delivery_addresses', { destination_latitude: pin[0], destination_longitude: pin[1], street_address: `Jl. ${label} No. 1, Medan`, street_address_note: '', label, main });
    const home = await add(['3.5952', '98.6722'], 'Rumah', true);
    const office = await add(['3.5800', '98.6650'], 'Kantor', false);
    expect(home.status === 201 && office.status === 201, `add: ${home.status} ${home.json?.message} / ${office.status} ${office.json?.message}`);
    expect(home.json.data.distance_km === 4, `3500 m rounds up to 4 km, got ${home.json.data.distance_km}`);
    expect(asked[0]?.key === 'x' && asked[0]?.mask === 'distanceMeters' && asked[0].body.travelMode === 'TWO_WHEELER', `routes call: ${JSON.stringify(asked[0])}`);
    const again = await add(['3.5952', '98.6722'], 'Lagi', false);
    expect(again.status === 422, `the same pin twice: ${again.status}`);

    const list = await apiAs(token, 'GET', '/v1/buyer/delivery_addresses');
    const ids = (list.json?.data?.rows ?? []).map((a) => a.id);
    expect(list.status === 200 && ids.includes(home.json.data.id) && ids.includes(office.json.data.id), `list: ${list.status} ${ids}`);
    const one = await apiAs(token, 'GET', `/v1/buyer/delivery_addresses/${office.json.data.id}`);
    expect(one.status === 200 && one.json.data.label === 'Kantor', `detail: ${one.status}`);

    const moved = await apiAs(token, 'PUT', `/v1/buyer/delivery_addresses/${office.json.data.id}`, { ...one.json.data, destination_longitude: '98.7100', label: 'Kantor Baru' });
    expect(moved.status === 200 && moved.json.data.distance_km === 7 && moved.json.data.label === 'Kantor Baru', `moved: ${moved.status} ${moved.json?.data?.distance_km}`);

    const main = await apiAs(token, 'PUT', `/v1/buyer/delivery_addresses/${office.json.data.id}/main`, {});
    const after = (await apiAs(token, 'GET', '/v1/buyer/delivery_addresses')).json.data.rows;
    const mains = after.filter((a) => a.main).map((a) => a.label);
    expect(main.status === 200 && mains.length === 1 && mains[0] === 'Kantor Baru', `main: ${main.status} ${mains}`);

    const stranger = await buyerToken('rina');
    const theirs = await apiAs(stranger, 'GET', `/v1/buyer/delivery_addresses/${office.json.data.id}`);
    expect(theirs.status === 404, `another buyer's address: ${theirs.status}`);

    const del = await apiAs(token, 'DELETE', `/v1/buyer/delivery_addresses/${home.json.data.id}`);
    const gone = await apiAs(token, 'GET', `/v1/buyer/delivery_addresses/${home.json.data.id}`);
    expect(del.status === 204 && gone.status === 404, `delete: ${del.status}, then ${gone.status}`);
    console.log(`   routes calls: ${asked.length}; main now ${mains}`);
  } finally {
    routes.close();
  }
}, { needs: ["referral: the referee gets referee_points when the transaction completes (API)"] });

step('a buyer\'s push target and signing out (API)', async () => {
  const token = await buyerToken();
  const saved = await apiAs(token, 'POST', '/v1/buyer/notification_targets', { fid: 'fid-e2e-buyer-1' });
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const stored = sql(`SELECT count(*) FROM notification_targets WHERE firebase_installation_id = 'fid-e2e-buyer-1'`);
  expect(saved.status === 201 && stored === '1', `save: ${saved.status} ${saved.json?.message}, rows ${stored}`);
  const removed = await apiAs(token, 'DELETE', '/v1/buyer/notification_targets/fid-e2e-buyer-1');
  const left = sql(`SELECT count(*) FROM notification_targets WHERE firebase_installation_id = 'fid-e2e-buyer-1'`);
  expect(removed.status === 204 && left === '0', `remove: ${removed.status} ${removed.json?.message}, rows ${left}`);
  const out = await apiAs(token, 'DELETE', '/v1/buyer/users/sign_out');
  const refused = await apiAs(token, 'GET', '/v1/buyer/users/me');
  expect(out.status === 204 && refused.status === 401, `sign out: ${out.status}, then ${refused.status}`);
}, { needs: ["referral: the referee gets referee_points when the transaction completes (API)"] });

step('a buyer changes their password: every session ends, this one too, and only the new password signs in (API)', async () => {
  const b64 = (s) => Buffer.from(s).toString('base64');
  const other = await buyerToken();
  const token = await buyerToken();
  const wrong = await apiAs(token, 'PUT', '/v1/buyer/users/password', { current_password: b64('salah-12345'), new_password: b64('baru-12345') });
  const changed = await apiAs(token, 'PUT', '/v1/buyer/users/password', { current_password: b64('rahasia123'), new_password: b64('baru-12345') });
  const stays = await apiAs(token, 'GET', '/v1/buyer/users/me');
  const ended = await apiAs(other, 'GET', '/v1/buyer/users/me');
  const oldOne = await buyerToken('tamuref', 'rahasia123');
  const newOne = await buyerToken('tamuref', 'baru-12345');
  const back = await apiAs(newOne, 'PUT', '/v1/buyer/users/password', { current_password: b64('baru-12345'), new_password: b64('rahasia123') });
  console.log(`   wrong ${wrong.status}, changed ${changed.status}, this ${stays.status}, other ${ended.status}, old password ${!!oldOne}, new ${!!newOne}, back ${back.status}`);
  expect(wrong.status === 422 && changed.status === 204 && stays.status === 401 && ended.status === 401 && !oldOne && newOne && back.status === 204, 'password change');
}, { needs: ["referral: the referee gets referee_points when the transaction completes (API)"] });

step('buyer lists and details: categories, recipes, orders, wallet, payouts and point caps (API)', async () => {
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const token = await buyerToken();
  const get = async (path, t = token) => {
    const r = await apiAs(t, 'GET', path);
    expect(r.status === 200, `GET ${path}: ${r.status} ${r.json?.message}`);
    return r.json.data;
  };
  const rowsOf = (data) => data?.rows ?? data ?? [];

  const categories = rowsOf(await get('/v1/buyer/product_categories', null));
  expect(categories.length > 0 && categories.every((c) => c.name && c.photo_url), `categories: ${categories.length}`);

  const recipes = rowsOf(await get('/v1/buyer/recipes', null));
  expect(recipes.length > 0, 'no recipes');
  const recipe = await get(`/v1/buyer/recipes/${recipes[0].id}`, null);
  expect(recipe.id === recipes[0].id && recipe.name === recipes[0].name, 'recipe detail');

  const orders = rowsOf(await get('/v1/buyer/transactions'));
  const mine = sql(`SELECT count(*) FROM transactions t JOIN users u ON u.id = t.user_id WHERE u.username = 'tamuref'`);
  expect(orders.length === Math.min(Number(mine), 10), `orders: ${orders.length} of ${mine}`);
  const order = await get(`/v1/buyer/transactions/${orders[0].id}`);
  const lines = Number(sql(`SELECT count(*) FROM transaction_items WHERE transaction_id = '${orders[0].id}'`));
  expect(order.id === orders[0].id && (order.items?.length ?? 0) === lines, `order detail: ${order.items?.length} of ${lines} lines`);
  const strangers = await apiAs(await buyerToken('rina'), 'GET', `/v1/buyer/transactions/${orders[0].id}`);
  expect(strangers.status === 404, `another buyer's order: ${strangers.status}`);

  const wallets = rowsOf(await get('/v1/buyer/wallets'));
  const balance = (await get('/v1/buyer/users/me')).wallet;
  const walletRows = sql(`SELECT count(*) FROM wallets w JOIN users u ON u.id = w.user_id WHERE u.username = 'tamuref'`);
  expect(wallets.length === Math.min(Number(walletRows), 10), `wallet rows: ${wallets.length} of ${walletRows}`);

  // a payout the payouts step left
  const payouts = rowsOf(await get('/v1/buyer/payouts'));
  expect(payouts.length > 0, 'no payouts');
  const payout = await get(`/v1/buyer/payouts/${payouts[0].id}`);
  expect(payout.id === payouts[0].id && payout.amount === payouts[0].amount, 'payout detail');
  const notTheirs = await apiAs(await buyerToken('rina'), 'GET', `/v1/buyer/payouts/${payouts[0].id}`);
  expect(notTheirs.status === 404, `another buyer's payout: ${notTheirs.status}`);

  const earning = rowsOf(await get('/v1/buyer/point_earning_caps'));
  const spending = rowsOf(await get('/v1/buyer/point_spending_caps'));
  const active = sql(`SELECT (SELECT count(*) FROM point_earning_caps WHERE record_status = 0) || '|' || (SELECT count(*) FROM point_spending_caps WHERE record_status = 0)`);
  expect(`${earning.length}|${spending.length}` === active, `point caps ${earning.length}|${spending.length}, active ${active}`);
  console.log(`   categories ${categories.length}, recipes ${recipes.length}, orders ${orders.length}, wallet ${wallets.length} rows (balance ${balance}), payouts ${payouts.length}, caps ${active}`);
}, { needs: ["photo entity: remaining checks (API)", "notifications API: drafts, photo, send", "referral: the referee gets referee_points when the transaction completes (API)", "recipes: adds a recipe with a photo, ingredients and steps", "payouts: a buyer asks, the seller rejects then transfers, and the wallet follows (API + UI)"] });

step('seller details: every list\'s first row opens by its id (API)', async () => {
  const token = await sellerToken();
  const found = [];
  // the banners step deleted its banners: one more, with an uploaded photo
  const banner = await apiAs(token, 'POST', '/v1/seller/banners', { name: 'Banner Cakupan', description: '', photo: await uploadPhoto(token, 'banners'), visible: true });
  expect(banner.status === 201, `banner: ${banner.status} ${banner.json?.message}`);
  // the synonyms and gifts steps deleted theirs
  const synonym = await apiAs(token, 'POST', '/v1/seller/search_synonyms', { words: ['terong', 'terung'] });
  expect(synonym.status === 201, `synonym: ${synonym.status} ${synonym.json?.message}`);
  const day = 86400000;
  const gift = await apiAs(token, 'POST', '/v1/seller/gifts', { name: 'Hadiah Cakupan', description: 'Untuk uji.', photo: await uploadPhoto(token, 'gifts'), minimum_purchase: 500000, quota: 1, valid_from: new Date(Date.now() + 30 * day).toISOString(), valid_until: new Date(Date.now() + 31 * day).toISOString() });
  expect(gift.status === 201, `gift: ${gift.status} ${gift.json?.message}`);
  for (const resource of ['banners', 'delivery_plans', 'gifts', 'payouts', 'point_earning_caps', 'point_spending_caps', 'points', 'search_synonyms']) {
    const list = await apiAs(token, 'GET', `/v1/seller/${resource}?limit=1`);
    const first = (list.json?.data?.rows ?? list.json?.data ?? [])[0];
    expect(list.status === 200 && first, `${resource}: ${list.status}, no row`);
    const one = await apiAs(token, 'GET', `/v1/seller/${resource}/${first.id}`);
    expect(one.status === 200 && one.json.data.id === first.id, `${resource}/${first.id}: ${one.status} ${one.json?.message}`);
    const missing = await apiAs(token, 'GET', `/v1/seller/${resource}/01a28efa-0000-7000-8000-000000000000`);
    expect(missing.status === 404, `${resource}: an unknown id answers ${missing.status}`);
    found.push(resource);
  }
  console.log(`   ${found.join(', ')}`);
}, { needs: ["payouts: a buyer asks, the seller rejects then transfers, and the wallet follows (API + UI)"] });

step('seller edits: a recipe\'s ingredient and step, a promotion item, a home section item; deletes a recipe and a product (API)', async () => {
  const token = await sellerToken();
  const sql = (q) => execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  // statuses as documented: 201 created (200 for a recipe item), 200 changed, 204 deleted
  const ok = (r, what, status = 200) => expect(r.status === status, `${what}: ${r.status} ${r.json?.message}`);

  // a recipe with two ingredients and two steps, of its own
  const variants = sql(`SELECT v.id FROM product_variants v JOIN products p ON p.id = v.product_id WHERE v.record_status = 0 AND p.record_status = 0 ORDER BY v.id LIMIT 2`).split('\n');
  const recipe = await apiAs(token, 'POST', '/v1/seller/recipes', { name: 'Resep Uji Cakupan', description: 'Untuk uji.', instagram_link: 'https://instagram.com/p/uji', facebook_link: 'https://facebook.com/uji', photo: await uploadPhoto(token, 'recipes'), visible: true });
  ok(recipe, 'recipe', 201);
  const recipeId = recipe.json.data.id;
  const items = [];
  for (const [i, v] of variants.entries()) {
    const item = await apiAs(token, 'POST', '/v1/seller/recipe_items', { recipe_id: recipeId, product_variant_id: v, quantity: i + 1, note: '' });
    ok(item, 'recipe item');
    items.push(item.json.data);
  }
  const guides = [];
  for (const text of ['Cuci bersih.', 'Masak.']) {
    const guide = await apiAs(token, 'POST', '/v1/seller/recipe_guides', { recipe_id: recipeId, instruction: text });
    ok(guide, 'recipe guide', 201);
    guides.push(guide.json.data);
  }
  const item = await apiAs(token, 'GET', `/v1/seller/recipe_items/${items[0].id}`);
  ok(item, 'recipe item detail');
  ok(await apiAs(token, 'PUT', `/v1/seller/recipe_items/${items[0].id}`, { ...item.json.data, product_ready_stock: undefined, quantity: 3, note: 'Iris tipis' }), 'recipe item edit');
  const edited = (await apiAs(token, 'GET', `/v1/seller/recipe_items/${items[0].id}`)).json.data;
  expect(edited.quantity === 3 && edited.note === 'Iris tipis', `edited ingredient: ${edited.quantity} ${edited.note}`);
  // buyers see the ready stock of the product, both after adding an ingredient and after changing one
  const shown = (await apiAs(null, 'GET', `/v1/buyer/recipes/${recipeId}`)).json.data.items;
  expect(shown.length === items.length, `buyers see ${shown.length} of ${items.length} ingredients`);
  for (const i of shown) {
    const ready = sql(`SELECT ready_stock FROM products WHERE id = '${i.product_id}'`) === 't';
    expect(i.product_ready_stock === ready, `${i.product_name}: ready stock ${i.product_ready_stock}, its product ${ready}`);
  }
  // and follow the product when it changes
  const productOf = `/v1/seller/products/${items[0].product_id}`;
  const whole = (await apiAs(token, 'GET', productOf)).json.data;
  for (const ready of [!whole.ready_stock, whole.ready_stock]) {
    ok(await apiAs(token, 'PUT', productOf, { ...whole, ready_stock: ready }), `product with ready stock ${ready}`);
    const now = (await apiAs(null, 'GET', `/v1/buyer/recipes/${recipeId}`)).json.data.items.find((i) => i.product_id === items[0].product_id);
    expect(now.product_ready_stock === ready, `the product's ready stock is ${ready}, its ingredient's ${now.product_ready_stock}`);
  }
  ok(await apiAs(token, 'GET', `/v1/seller/recipe_guides/${guides[0].id}`), 'recipe guide detail');
  ok(await apiAs(token, 'DELETE', `/v1/seller/recipe_guides/${guides[0].id}`), 'recipe guide delete', 204);
  const left = (await apiAs(token, 'GET', `/v1/seller/recipes/${recipeId}`)).json.data;
  expect(left.guides.length === 1 && left.guides[0].instruction === 'Masak.', `steps left: ${left.guides.map((g) => g.instruction)}`);
  ok(await apiAs(token, 'DELETE', `/v1/seller/recipes/${recipeId}`), 'recipe delete', 204);
  const buyerSees = await apiAs(null, 'GET', `/v1/buyer/recipes/${recipeId}`);
  expect(buyerSees.status === 404, `a deleted recipe answers buyers ${buyerSees.status}`);

  // a promotion item, two months ahead (no other promotion holds its variant then): change it, then delete it
  const day = (n) => new Date(Date.now() + n * 86400000).toISOString();
  const promotion = (await apiAs(token, 'POST', '/v1/seller/promotions', { promotion_type: 1, name: 'Promo Cakupan', description: 'Uji', effective_start_date: day(60), effective_end_date: day(61) })).json.data;
  const promoVariant = sql(`SELECT v.id FROM product_variants v JOIN products p ON p.id = v.product_id WHERE v.record_status = 0 AND p.record_status = 0 AND v.sale_price > 2000 LIMIT 1`);
  const added = await apiAs(token, 'POST', `/v1/seller/promotions/${promotion.id}/items`, { product_variant_id: promoVariant, promotion_discount: 1000, max_quantity_per_buyer: 2, total_quantity: 3, description: '' });
  ok(added, 'promotion item', 201);
  const promoItem = added.json.data;
  const changed = await apiAs(token, 'PUT', `/v1/seller/promotions/${promotion.id}/items/${promoItem.id}`, { ...promoItem, total_quantity: promoItem.total_quantity + 5, max_quantity_per_buyer: 1 });
  ok(changed, 'promotion item edit');
  expect(changed.json.data.total_quantity === promoItem.total_quantity + 5 && changed.json.data.max_quantity_per_buyer === 1, 'promotion item not changed');
  ok(await apiAs(token, 'DELETE', `/v1/seller/promotions/${promotion.id}/items/${promoItem.id}`), 'promotion item delete', 204);
  const afterPromo = (await apiAs(token, 'GET', `/v1/seller/promotions/${promotion.id}`)).json.data;
  expect(!afterPromo.items?.some((i) => i.id === promoItem.id), 'the deleted promotion item is still listed');

  // a home section's product item: hide it behind another product
  const [first, second] = sql(`SELECT id FROM products WHERE record_status = 0 AND ready_stock ORDER BY id LIMIT 2`).split('\n');
  const section = (await apiAs(token, 'POST', '/v1/seller/contents', { screen: 1, content_type: 0, title: 'Cakupan E2E', position: 5, visible: false })).json.data;
  const placed = await apiAs(token, 'POST', `/v1/seller/contents/${section.id}/items`, { product_id: first });
  ok(placed, 'section item', 201);
  const sectionItem = placed.json.data;
  const other = second;
  const swapped = await apiAs(token, 'PUT', `/v1/seller/contents/${section.id}/items/${sectionItem.id}`, { ...sectionItem, product_id: other });
  ok(swapped, 'section item edit');
  expect(swapped.json.data.product_id === other, 'section item not changed');

  // a product of its own, deleted: it leaves the seller's and buyers' lists
  const category = sql(`SELECT id FROM product_categories WHERE record_status = 0 LIMIT 1`);
  const product = await apiAs(token, 'POST', '/v1/seller/products', { name: 'Produk Hapus Uji', description: '', category_id: category, photo: await uploadPhoto(token, 'products'), ready_stock: false, visible: true });
  ok(product, 'product', 201);
  ok(await apiAs(token, 'DELETE', `/v1/seller/products/${product.json.data.id}`), 'product delete', 204);
  const sellerOne = await apiAs(token, 'GET', `/v1/seller/products/${product.json.data.id}`);
  const buyerOne = await apiAs(null, 'GET', `/v1/buyer/products/${product.json.data.id}`);
  const status = sql(`SELECT record_status FROM products WHERE id = '${product.json.data.id}'`);
  expect(buyerOne.status === 404 && status === '1', `deleted product: seller ${sellerOne.status}, buyer ${buyerOne.status}, record_status ${status}`);
}, { needs: ["buyer product search ranks by relevance, tolerates typos and sorts (API)"] });

step('WhatsApp webhook subscription check: echoes the challenge only with the verify token (API)', async () => {
  const check = async (token) => {
    const r = await fetch(`http://localhost:19000/whatsapp/v1/webhook?hub.mode=subscribe&hub.verify_token=${token}&hub.challenge=1158201444`);
    return `${r.status} ${await r.text()}`;
  };
  const right = await check('x');
  const wrong = await check('salah');
  console.log(`   right ${right}, wrong ${wrong.slice(0, 40)}`);
  expect(right === '200 1158201444' && wrong.startsWith('403'), 'subscription check');
});

step('a session the backend refuses ("missing or invalid API key") is cleared and Login shown; signing in returns to the page', async () => {
  const token = await page.evaluate(() => JSON.parse(localStorage.getItem('laukpauk.seller.session')).token);
  const { sub } = JSON.parse(Buffer.from(token.split('.')[1], 'base64url').toString());
  // signed out elsewhere: the token's row is gone
  execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `DELETE FROM json_web_tokens WHERE id = '${sub}'`]);
  const refused = await apiAs(token, 'GET', '/v1/seller/users/me');
  await page.goto(APP + '#/vouchers');
  await page.waitForURL(/#\/login\?next=%2Fvouchers/);
  await page.getByText('Sesi Anda sudah berakhir. Silakan masuk lagi.').waitFor();
  const state = await page.evaluate(() => ({
    stored: localStorage.getItem('laukpauk.seller.session'),
    topbarHidden: document.getElementById('topbar').classList.contains('d-none'),
    rawError: /missing or invalid/i.test(document.getElementById('toasts').innerText),
  }));
  console.log(`   refused: ${refused.status} ${refused.json?.message}; ${JSON.stringify(state)}`);
  if (refused.status !== 401 || state.stored !== null || !state.topbarHidden || state.rawError) throw new Error('the refused session was not cleared cleanly');
  await page.getByLabel('Username atau nomor HP').fill(LOGIN);
  await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
  await page.getByRole('button', { name: 'Masuk' }).click();
  await page.waitForURL(/#\/vouchers$/);
  await page.locator('#currentUser', { hasText: 'Ben' }).waitFor();
});

step('signs out', async () => {
  await page.getByRole('button', { name: 'Keluar' }).click();
  await page.waitForURL(/#\/login/);
  await page.goto(APP + '#/settings');
  await page.waitForURL(/#\/login\?next=%2Fsettings/);
});

const only = process.env.E2E_ONLY ? new RegExp(process.env.E2E_ONLY, 'i') : null;
const chosen = new Set(only ? steps.filter((s) => s.setup || only.test(s.name)).map((s) => s.name) : steps.map((s) => s.name));
for (let grew = true; grew;) {
  grew = false;
  for (const s of steps) {
    if (!chosen.has(s.name)) continue;
    for (const need of s.needs) {
      if (!steps.some((t) => t.name === need)) throw new Error(`step "${s.name}" needs an unknown step "${need}"`);
      if (!chosen.has(need)) { chosen.add(need); grew = true; }
    }
  }
}
if (only) console.log(`E2E_ONLY ${only}: ${chosen.size} of ${steps.length} steps`);
for (const s of steps) if (chosen.has(s.name)) await runStep(s);

await browser.close();
writeFileSync('problems.txt', problems.join('\n'));
writeFileSync('requests.txt', [...requested].sort().join('\n') + '\n');
writeFileSync('screens.txt', [...screens].sort().join('\n') + '\n');

console.log(`RESULT failures=${failures} problems=${problems.length}`);
process.exit(failures ? 1 : 0);
