import { readFileSync as readPhoto } from 'node:fs';
// End-to-end test of the seller app against a real backend: drives every page in headless Chromium.
import { chromium } from 'playwright';
import { execFileSync } from 'node:child_process';
import { writeFileSync, mkdirSync } from 'node:fs';

const APP = 'http://localhost:8080/';

// message codes are stored as helper.Encrypt(code): base64 of nonce | AES-GCM ciphertext | tag, keyed by ENCRYPTION_SECRET_KEY
const { createDecipheriv } = await import('node:crypto');
const decryptCode = (b64) => {
  if (!b64) return '';
  const raw = Buffer.from(b64, 'base64');
  const d = createDecipheriv('aes-256-gcm', Buffer.from('0123456789abcdef0123456789abcdef'), raw.subarray(0, 12));
  d.setAuthTag(raw.subarray(raw.length - 16));
  return Buffer.concat([d.update(raw.subarray(12, raw.length - 16)), d.final()]).toString();
};

const LOGIN = 'bigben';
const PASSWORD = 'secret-password';
const PHOTO = process.env.PHOTO_FILE;
mkdirSync('shots', { recursive: true });

const problems = [];
let failures = 0;
const pushLogs = [];
const browser = await chromium.launch({ channel: 'chromium' });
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

async function step(name, fn) {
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

await step('redirects to login when signed out', async () => {
  await page.goto(APP + '#/products');
  await page.waitForURL(/#\/login\?next=%2Fproducts/);
  await page.getByRole('heading', { name: 'Laukpauk Seller' }).waitFor();
  await shot('01-login');
});

await step('rejects a wrong password', async () => {
  await page.getByLabel('Username, email, atau nomor HP').fill(LOGIN);
  await page.getByLabel('Password', { exact: true }).fill('wrong');
  await page.getByRole('button', { name: 'Masuk' }).click();
  await page.locator('#loginError .alert').waitFor();
});

await step('signs in and returns to the page asked for', async () => {
  await page.getByLabel('Password', { exact: true }).fill(PASSWORD);
  await page.getByRole('button', { name: 'Masuk' }).click();
  await page.waitForURL(/#\/products$/);
  await page.getByRole('heading', { name: 'Produk' }).waitFor();
  await page.locator('#currentUser', { hasText: 'Ben' }).waitFor();
});

await step('photo entity: remaining checks (API)', async () => {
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
  const file = `${process.env.GITHUB_WORKSPACE}/backend/images/${r.f2}`;
  if (existsSync(file)) console.log(`   stored upload is ${rf(file).subarray(8, 12).toString('latin1') === 'WEBP' ? 'webp' : 'NOT webp'}`);
});

await step('creates a category with a photo', async () => {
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
});

await step('creates a category without a photo', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah kategori' }).click();
  await modal().getByLabel('Nama').fill('Buah');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori ditambahkan.');
  await page.locator('td', { hasText: 'Buah' }).waitFor();
});

await step('validates a category name', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tambah kategori' }).click();
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'Nama wajib diisi.' }).waitFor({ state: 'visible' });
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
});

await step('edits a category', async () => {
  await page.getByRole('button', { name: 'Ubah Buah' }).click();
  await modal().getByLabel('Deskripsi').fill('Buah lokal');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori diperbarui.');
  await page.locator('td', { hasText: 'Buah lokal' }).waitFor();
});

await step('rejects a category photo that is not an image', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Buah' }).click();
  await modal().locator('input[type=file]').setInputFiles({ name: 'notes.png', mimeType: 'image/png', buffer: Buffer.from('not an image') });
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.alert', { hasText: 'photo: invalid JPG/PNG/WEBP file' }).waitFor();
  await modal().getByRole('button', { name: 'Batal' }).click();
  await modal().waitFor({ state: 'detached' });
});

await step('replaces a category photo', async () => {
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
  // the static handler keeps files open for up to 10s; skip the browser cache too
  await page.waitForTimeout(11000);
  const gone = await page.evaluate((url) => fetch(url, { cache: 'no-store' }).then((r) => r.status), before);
  console.log(`   old photo now answers ${gone}`);
  // photos are soft-deleted now; the old file stays on disk
});

await step('searches categories', async () => {
  await page.getByLabel('Cari kategori').fill('Say');
  await page.waitForURL(/q=Say/);
  await page.locator('tbody tr').first().waitFor();
  const rows = await page.locator('tbody tr').count();
  if (rows !== 1) throw new Error(`expected 1 row, got ${rows}`);
  await shot('02-categories');
});

let productUrl;
await step('creates a product with a photo and opens it', async () => {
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
});

await step('adds variants', async () => {
  await page.getByRole('button', { name: 'Tambah varian' }).click();
  await modal().getByLabel('Satuan').fill('ikat');
  await modal().getByLabel('Berat (gram)').fill('250');
  await modal().getByLabel('Harga dasar (Rp)').fill('3000');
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
  await modal().getByLabel('Harga dasar (Rp)').fill('12000');
  await modal().getByLabel('Harga jual (Rp)').fill('15000');
  await modal().getByLabel('Jenis diskon').selectOption({ label: 'Persen (%)' });
  await modal().getByLabel('Besar diskon').fill('10');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Varian ditambahkan.');
  await page.locator('td', { hasText: '10%' }).waitFor();
  await shot('03-product');
});

await step('rejects a selling price below the base price', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah varian kg' }).click();
  await modal().getByLabel('Harga jual (Rp)').fill('1000');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await modal().locator('.invalid-feedback', { hasText: 'tidak kurang dari harga dasar' }).waitFor({ state: 'visible' });
  await modal().getByLabel('Harga jual (Rp)').fill('16000');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Varian diperbarui.');
});

await step('deletes a variant', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus varian kg' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Varian dihapus.');
  await page.locator('td', { hasText: '10%' }).waitFor({ state: 'detached' });
});

await step('edits the product without a new photo', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah' }).first().click();
  await modal().getByLabel('Sematkan di beranda').check();
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Produk diperbarui.');
  await page.locator('h1 .fa-thumbtack').waitFor();
  const src = await page.locator('.card img.thumb-lg').getAttribute('src').catch(() => null);
  console.log(`   product photo after edit: ${src}`);
});

await step('lists products with prices', async () => {
  await catalog('Produk');
  const row = page.locator('tr', { hasText: 'Bayam' });
  await row.waitFor();
  console.log(`   row: ${(await row.innerText()).replace(/\s+/g, ' ')}`);
  if (!/Rp/.test(await row.innerText())) throw new Error('no starting price shown');
  await shot('04-products');
});

await step('saves settings', async () => {
  await page.locator('#topbar').getByRole('link', { name: 'Pengaturan', exact: true }).click();
  await page.getByRole('heading', { name: 'Pengaturan' }).waitFor();
  await shot('05-settings');
  await page.getByLabel('Ongkos kirim per km').fill('2750');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
  await page.reload();
  await page.getByLabel('Ongkos kirim per km').waitFor();
  const value = await page.getByLabel('Ongkos kirim per km').inputValue();
  if (value !== '2750') throw new Error(`delivery cost per km is ${value} after reload`);
});

await step('settings: referral slots must add up', async () => {
  await closeToasts();
  const enabled = page.getByLabel('Poin referal aktif');
  if (!(await enabled.isChecked())) await enabled.check();
  await page.getByLabel('Jumlah poin referal').fill('10000');
  await page.getByLabel('Pembagian poin per transaksi').fill('5000, 3000');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await page.locator('#slotsFeedback', { hasText: 'Totalnya harus sama' }).waitFor({ state: 'visible' });
  await page.getByLabel('Pembagian poin per transaksi').fill('5000, 3000, 2000');
  await page.getByRole('button', { name: 'Simpan pengaturan' }).click();
  await toast('Pengaturan disimpan.');
});

await step('settings: changes a default photo', async () => {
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

await step('seeds transactions', async () => {
  if (process.env.DB_KIND === 'mariadb') {
    execFileSync('sh', ['-c', 'mariadb -h 127.0.0.1 -u root -proot laukpauk < seed-mariadb.sql'], { stdio: 'inherit' });
  } else {
    execFileSync('psql', [process.env.DB_WRITE_URL, '-q', '-f', 'seed.sql'], { stdio: 'inherit' });
  }
});

await step('lists transactions and filters by status', async () => {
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

await step('processes a transaction with a revision', async () => {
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
  const refund = await page.locator('dt', { hasText: 'Dikembalikan ke pembeli' }).locator('xpath=following-sibling::dd[1]').innerText();
  console.log(`   revised total ${total}, refund ${refund}`);
  if (!/16\.000/.test(total) || !/5\.000/.test(refund)) throw new Error(`expected revised total Rp16.000 and refund Rp5.000, got ${total} / ${refund}`);
});

await step('ships a transaction', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Kirim pesanan' }).click();
  await modal().getByLabel('Ongkos kirim aktual (Rp)').fill('7000');
  await modal().getByRole('button', { name: 'Kirim' }).click();
  await toast('Pesanan dikirim.');
  await page.locator('.badge', { hasText: 'Dikirim' }).waitFor();
});

await step('completes a transaction', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Tandai selesai' }).click();
  await modal().getByRole('button', { name: 'Tandai selesai' }).click();
  await toast('Pesanan selesai.');
  await page.locator('.badge', { hasText: 'Selesai' }).waitFor();
  await shot('08-transaction-completed');
});

await step('approves a cancellation', async () => {
  await page.goto(APP + '#/transactions');
  await page.getByRole('link', { name: 'LP26334002E2E2' }).click();
  await page.locator('text=Salah pesan').waitFor();
  await page.getByRole('button', { name: 'Setujui pembatalan' }).click();
  await modal().getByRole('button', { name: 'Setujui pembatalan' }).click();
  await toast('Pembatalan disetujui.');
  await page.locator('.badge', { hasText: 'Dibatalkan pembeli' }).waitFor();
});

await step('deletes a category', async () => {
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

await step('banners: needs a photo, adds, hides, edits, replaces the photo', async () => {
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

await step('banners: deletes', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus Panen Raya Desember' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Banner dihapus.');
  await page.locator('tr', { hasText: 'Panen Raya Desember' }).waitFor({ state: 'detached' });
});

await step('vouchers: validates, adds with a photo, rejects a duplicate code, edits, deletes', async () => {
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
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Voucher ditambahkan.');
  const row = page.locator('tr', { hasText: 'HEMAT10' });
  await row.waitFor();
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
  await modal().getByLabel('Potongan', { exact: true }).fill('15000');
  await modal().getByLabel('Setiap hari mulai pukul').fill('06:00');
  await modal().getByLabel('Sampai pukul').fill('20:00');
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Voucher diperbarui.');
  await page.waitForFunction(() => [...document.querySelectorAll('tr')].find((tr) => tr.textContent.includes('HEMAT10'))?.textContent.includes('15.000'), null, { timeout: 5000 }).catch(() => {});
  const edited = (await page.locator('tr', { hasText: 'HEMAT10' }).innerText()).replace(/\u00a0/g, ' ');
  if (!edited.includes('Rp 15.000') || !edited.includes('06.00') || !edited.includes('20.00')) throw new Error(`edit not shown: ${edited.replace(/\s+/g, ' ')}`);
  await shot('11-vouchers');
  await closeToasts();
  await page.getByRole('button', { name: 'Hapus HEMAT10' }).click();
  await modal().getByRole('button', { name: 'Hapus' }).click();
  await toast('Voucher dihapus.');
  await page.locator('tr', { hasText: 'HEMAT10' }).waitFor({ state: 'detached' });
});

await step('promotions: adds, edits, deletes', async () => {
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
  await step(`${menu}: validates the range, adds, edits, deletes`, async () => {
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

await step('delivery plans: rejects an overlap, needs a delivery day, replaces a plan, edits it', async () => {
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

await step('recipes API: upload, then create and replace with the filename', async () => {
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

await step('notifications API: drafts, photo, send', async () => {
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
const apiAs = (token, method, path, body) => page.evaluate(async ({ token, method, path, body }) => {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  const r = await fetch(`http://localhost:19000${path}`, { method, headers, body: body ? JSON.stringify(body) : undefined });
  return { status: r.status, json: await r.json().catch(() => null) };
}, { token, method, path, body });

await step('users: deactivates and reactivates a buyer', async () => {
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
});

await step('users: an owner adds, edits and deactivates a staff seller', async () => {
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
  const staffAdds = await apiAs(staffToken, 'POST', '/v1/seller/users', { name: 'X', username: 'x', mobile_phone: '081299990003', user_level: 'staff', password: Buffer.from('rahasia123').toString('base64') });
  console.log(`   staff adding a seller: ${staffAdds.status}`);
  if (staffAdds.status !== 403) throw new Error(`staff could add a seller: ${staffAdds.status}`);
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Sari Staf' }).click();
  await modal().getByLabel('Nama').fill('Sari Kasir');
  await modal().getByLabel('Email').fill('sari@example.com');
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
});

await step('changes the signed-in seller\'s own password and signs in again', async () => {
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

await step('recipes: adds a recipe with a photo, ingredients and steps', async () => {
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

await step('notifications: writes a draft with a photo and sends it', async () => {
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
});

await step('points: the history is read-only', async () => {
  await promo('Riwayat poin');
  await page.getByRole('heading', { name: 'Riwayat Poin' }).waitFor();
  await page.getByText('Belum ada poin.').waitFor();
  if (await page.getByRole('button', { name: /Tambah|Beri poin/ }).count()) throw new Error('points can still be added');
  const create = await apiAs(JSON.parse(await page.evaluate(() => localStorage.getItem('laukpauk.seller.session'))).token,
    'POST', '/v1/seller/points', { point_type: 1, user_id: '00000000-0000-4000-8000-000000000000', amount: 5, description: 'x' });
  console.log(`   POST /v1/seller/points: ${create.status}`);
  if (create.status < 400) throw new Error('the API still accepts points from sellers');
});

await step('works on a phone-sized screen', async () => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(APP + '#/transactions');
  await page.getByRole('button', { name: 'Menu' }).click();
  await catalog('Produk');
  await page.getByRole('heading', { name: 'Produk' }).waitFor();
  await page.locator('#mainNav.show').waitFor({ state: 'detached' }).catch(() => {});
  await shot('09-mobile-products');
  await page.setViewportSize({ width: 1280, height: 900 });
});

await step('shows not found for unknown pages', async () => {
  await page.goto(APP + '#/nope');
  await page.getByRole('heading', { name: 'Halaman tidak ditemukan' }).waitFor();
});

await step('settings: buyer and seller defaults move the right users', async () => {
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


await step('settings: product default moves variants and recipe items', async () => {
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
});

await step('photos: a broken JPG gets a 400', async () => {
  const res = await page.evaluate(async () => {
    const token = JSON.parse(localStorage.getItem('laukpauk.seller.session')).token;
    const body = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01]);
    const r = await fetch('http://localhost:19000/v1/seller/photos/products', { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/jpeg' }, body });
    return [r.status, (await r.json().catch(() => null))?.message];
  });
  console.log(`   broken jpg: ${JSON.stringify(res)}`);
  const tmps = execFileSync('sh', ['-c', 'find "${GITHUB_WORKSPACE:-.}" -path "*images*" -name "*.tmp" | wc -l']).toString().trim();
  console.log(`   leftover .tmp files: ${tmps}`);
  if (res[0] !== 400 || res[1] !== "photo: invalid JPG/PNG/WEBP file") throw new Error(`broken jpg: ${res}`);
});

await step('loads no assets from outside', async () => {
  await page.reload();
  await page.waitForLoadState('networkidle');
  const res = await page.evaluate(() => {
    const entries = performance.getEntriesByType('resource').map((e) => e.name);
    const external = entries.filter((u) => !/^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?\//.test(u));
    const fonts = [...document.fonts].filter((f) => f.status === 'loaded').map((f) => f.family);
    const icon = document.querySelector('.fa-solid, .fas, [class*="fa-"]');
    return { total: entries.length, external, fonts: [...new Set(fonts)], iconFont: icon ? getComputedStyle(icon, '::before').fontFamily : null, bootstrap: typeof window.bootstrap };
  });
  console.log(`   assets: ${JSON.stringify(res)}`);
  if (res.external.length || res.bootstrap !== 'object' || !res.fonts.some((f) => /Font Awesome/.test(f))) throw new Error('external assets or missing vendor files');
});

await step('push: registers the service worker and sends the FID', async () => {
  await page.reload();
  await page.waitForTimeout(8000);
  const res = await page.evaluate(async () => {
    const regs = await navigator.serviceWorker.getRegistrations();
    return { permission: Notification.permission, workers: regs.map((r) => (r.active || r.installing || r.waiting)?.scriptURL?.split('?')[0]), fid: localStorage.getItem('laukpauk.seller.fid') };
  });
  const targets = execFileSync('psql', [process.env.DB_WRITE_URL, '-At', '-c', `SELECT u.role, count(*) FROM notification_targets t JOIN users u ON u.id = t.user_id GROUP BY 1`]).toString().trim().replace(/\n/g, ' ; ');
  console.log(`   push: ${JSON.stringify(res)}; targets: ${targets}; logs: ${JSON.stringify(pushLogs.slice(-3))}`);
  if (!/seller\|1/.test(targets)) throw new Error('FID from getId not saved');
  if (!res.workers.some((u) => u?.endsWith('/firebase-messaging-sw.js'))) throw new Error('service worker not registered');
  const session = await page.evaluate(() => localStorage.getItem('laukpauk.seller.session'));
  const base = new URL(page.url()).origin + '/';
  const persistent = await chromium.launchPersistentContext('/tmp/pw-push-profile', { channel: 'chromium', permissions: ['notifications'] });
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
    if (!fid || posted.some((f) => f !== fid) || !rows.includes('seller|t') || !logs.some((l) => /200 .*fcmregistrations/.test(l))) throw new Error('FID not registered or not saved');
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

await step('account locking after too many failed sign-ins', async () => {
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
  out.sellerRow = sql(`SELECT failed_attempts, locked_at IS NOT NULL, octet_length(unlock_token), unlock_token ~ '^[0-9a-f]{64}$' FROM users WHERE username = 'sari'`);
  out.sellerUnlockSms = sql(`SELECT count(*) FROM messages WHERE user_id = '${staffId}' AND message_type = 'unlock'`);
  const right = await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerRightWhileLocked = `${right.status} ${right.message}`;
  const activate = await api('PUT', `/v1/seller/users/${staffId}/activate`, null, owner);
  out.ownerActivate = `${activate.status} ${activate.message}`;
  const afterActivate = await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerAfterActivate = `${afterActivate.status} ${afterActivate.message}`;

  const signUp = await api('POST', '/v1/buyer/users', { name: 'Kunci Pembeli', username: 'kuncibeli', mobile_phone: '081299990078', password: b64('rahasia123') });
  out.buyerSignUp = `${signUp.status} ${signUp.message}`;
  out.buyerConfirmToken = sql(`SELECT mobile_phone_confirmation_token ~ '^[0-9a-f]{64}$' FROM users WHERE username = 'kuncibeli'`);
  const buyerIn = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.buyerSignIn = `${buyerIn.status} ${buyerIn.message}`;
  const sellerViaBuyer = await api('POST', '/v1/buyer/users/sign_in', { login: 'sari', password: b64('baru12345') });
  out.sellerViaBuyerEndpoint = `${sellerViaBuyer.status} ${sellerViaBuyer.message}`;
  const buyerToken = buyerIn.json?.data?.id_token;
  if (buyerToken) {
    const otp = decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'mobile_phone_confirmation' ORDER BY created_at LIMIT 1`));
    const confirm = await api('POST', '/v1/buyer/users/mobile_phone/confirm', { token: b64(otp) }, buyerToken);
    out.buyerConfirm = `${confirm.status} ${confirm.message}`;
  }
  out.buyerAttempts = [];
  for (let i = 1; i <= 6; i++) {
    const r = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('salah-' + i) });
    out.buyerAttempts.push(`${i}: ${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`);
  }
  out.buyerRow = sql(`SELECT failed_attempts, locked_at IS NOT NULL, unlock_token ~ '^[0-9a-f]{64}$' FROM users WHERE username = 'kuncibeli'`);
  out.buyerUnlockSms = sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'unlock'`);
  const buyerRight = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.buyerRightWhileLocked = `${buyerRight.status} ${buyerRight.message}`;
  sql(`UPDATE users SET locked_at = 1 WHERE username = 'kuncibeli'`);
  out.expiredLockWrongPasswords = [];
  for (let i = 7; i <= 14; i++) {
    const r = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('salah-' + i) });
    out.expiredLockWrongPasswords.push(`${i}: ${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`);
  }
  out.afterExpiredWrong = sql(`SELECT failed_attempts, locked_at > 1 FROM users WHERE username = 'kuncibeli'`);
  out.unlockSmsAfterExpiry = sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'unlock'`);
  sql(`UPDATE users SET locked_at = 1 WHERE username = 'kuncibeli'`);
  const expiredRight = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.expiredLockRightPassword = `${expiredRight.status} ${expiredRight.message}${expiredRight.json?.data?.id_token ? ' [GOT A JWT]' : ''}`;
  out.afterExpiredRight = sql(`SELECT failed_attempts, locked_at IS NULL, unlock_token IS NULL FROM users WHERE username = 'kuncibeli'`);
  for (let i = 1; i <= 4; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('serial-' + i) });
  out.beforeBurst = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const burst = await Promise.all(Array.from({ length: 16 }, (_, i) => api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64(i % 4 === 3 ? 'rahasia123' : 'burst-' + i) })));
  const tally = {};
  for (const r of burst) { const k = `${r.status} ${r.message}${r.json?.data?.id_token ? ' [GOT A JWT]' : ''}`; tally[k] = (tally[k] ?? 0) + 1; }
  out.burstResults = Object.entries(tally).map(([k, n]) => `${n}x ${k}`);
  out.afterBurst = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  const lockedList = await api('GET', '/v1/seller/users?status=locked&role=buyer', null, owner);
  out.lockedFilter = `${lockedList.status} ${(lockedList.json?.data?.rows ?? []).map((u) => u.username).join(',')}`;
  const smsCode = () => decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'unlock' ORDER BY created_at DESC LIMIT 1`));
  out.unlockMessageStored = sql(`SELECT message_type, body ~ '^[0-9]{6}$', length(body) > 6 FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'unlock' ORDER BY created_at DESC LIMIT 1`);
  // WhatsApp is unreachable here, so the consumer marks the message failed instead of retrying it
  const unlockMessageId = sql(`SELECT id FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'kuncibeli') AND message_type = 'unlock' ORDER BY created_at DESC LIMIT 1`);
  for (let i = 0; i < 30 && sql(`SELECT coalesce(delivery_status, '') FROM messages WHERE id = '${unlockMessageId}'`) === ''; i++) await new Promise((r) => setTimeout(r, 500));
  out.sendFailedStatus = sql(`SELECT delivery_status, provider_message_id IS NULL, sent_at IS NULL FROM messages WHERE id = '${unlockMessageId}'`);
  // webhook statuses only move forward: delivered then a late sent stays delivered, failed always applies
  const { createHmac } = await import('node:crypto');
  sql(`UPDATE messages SET delivery_status = 'accepted', provider_message_id = 'wamid.E2E' WHERE id = '${unlockMessageId}'`);
  const hook = async (status, secret = 'x') => {
    const body = JSON.stringify({ object: 'whatsapp_business_account', entry: [{ id: '1', changes: [{ field: 'messages', value: { messaging_product: 'whatsapp', statuses: [{ id: 'wamid.E2E', status, timestamp: '1', recipient_id: '6281' }] } }] }] });
    const r = await fetch('http://localhost:19000/whatsapp/v1/webhook', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Hub-Signature-256': 'sha256=' + createHmac('sha256', secret).update(body).digest('hex') }, body });
    return `${r.status}:` + sql(`SELECT delivery_status FROM messages WHERE id = '${unlockMessageId}'`);
  };
  out.webhookStatuses = [await hook('delivered'), await hook('sent'), await hook('read', 'wrong-secret'), await hook('read'), await hook('failed'), await hook('delivered')].join(' ');
  const code = smsCode();
  const wrongCode = await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', token: b64(code === '000000' ? '111111' : '000000') });
  out.unlockWrongCode = `${wrongCode.status} ${wrongCode.message}`;
  const rightCode = await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', token: b64(code) });
  out.unlockRightCode = `${rightCode.status} ${rightCode.message}`;
  out.afterUnlock = sql(`SELECT failed_attempts, locked_at IS NULL, unlock_token IS NULL FROM users WHERE username = 'kuncibeli'`);
  const afterUnlockIn = await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') });
  out.signInAfterUnlock = `${afterUnlockIn.status} ${afterUnlockIn.message}${afterUnlockIn.json?.data?.id_token ? ' [GOT A JWT]' : ''}`;
  const reused = await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', token: b64(code) });
  out.unlockCodeReused = `${reused.status} ${reused.message}`;
  for (let i = 1; i <= 5; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('again-' + i) });
  const code2 = smsCode();
  out.burnAttempts = [];
  for (let i = 1; i <= 5; i++) {
    const r = await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', token: b64(String((Number(code2) + i) % 1000000).padStart(6, '0')) });
    out.burnAttempts.push(`${i}: ${r.status} ${r.message}`);
  }
  out.afterBurn = sql(`SELECT failed_attempts, locked_at IS NOT NULL, unlock_token IS NULL FROM users WHERE username = 'kuncibeli'`);
  const burnedRight = await api('POST', '/v1/buyer/users/unlock', { login: 'kuncibeli', token: b64(code2) });
  out.rightCodeAfterBurn = `${burnedRight.status} ${burnedRight.message}`;
  const unknownLogin = await api('POST', '/v1/buyer/users/unlock', { login: 'nobody-here', token: b64('123456') });
  out.unlockUnknownLogin = `${unknownLogin.status} ${unknownLogin.message}`;
  const buyerId = sql(`SELECT id FROM users WHERE username = 'kuncibeli'`);
  const ownerUnlocksBuyer = await api('PUT', `/v1/seller/users/${buyerId}/activate`, null, owner);
  out.ownerActivatesLockedBuyer = `${ownerUnlocksBuyer.status} ${ownerUnlocksBuyer.message}`;
  const activateAgain = await api('PUT', `/v1/seller/users/${buyerId}/activate`, null, owner);
  out.activateUnlockedBuyer = `${activateAgain.status} ${activateAgain.message}`;
  const buyerToken2 = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).json?.data?.id_token;
  sql(`UPDATE users SET mobile_phone_confirmation_token = NULL, mobile_phone_confirmed_at = NULL WHERE username = 'kuncibeli'`);
  const noToken = await api('POST', '/v1/buyer/users/mobile_phone/confirm', { token: b64('123456') }, buyerToken2);
  out.confirmWithoutToken = `${noToken.status} ${noToken.message}`;
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${Array.isArray(v) ? '\n      ' + v.join('\n      ') : v}`);
});

await step('password reset with a WhatsApp code', async () => {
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
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const out = {};
  const who = `(SELECT id FROM users WHERE username = 'kuncibeli')`;
  const codes = () => sql(`SELECT count(*) FROM messages WHERE user_id = ${who} AND message_type = 'password_reset'`);
  const lastCode = () => decryptCode(sql(`SELECT body FROM messages WHERE user_id = ${who} AND message_type = 'password_reset' ORDER BY created_at DESC LIMIT 1`));
  const ask = async (login, role = 'buyer') => { const r = await api('POST', `/v1/${role}/users/password_reset`, { login }); return `${r.status} ${r.message}`; };
  const reset = async (login, token, password, role = 'buyer') => { const r = await api('POST', `/v1/${role}/users/password_reset/confirm`, { login, token: b64(token), password: b64(password) }); return `${r.status} ${r.message}`; };

  out.unknownLogin = await ask('nobody-here');
  out.noBody = (await api('POST', '/v1/buyer/users/password_reset', {})).status;
  out.request = await ask('kuncibeli');
  out.stored = sql(`SELECT password_reset_token ~ '^[0-9a-f]{64}$', password_reset_sent_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  out.messagesAfterRequest = codes();
  out.messageStored = sql(`SELECT body ~ '^[0-9]{6}$', length(body) > 6 FROM messages WHERE user_id = ${who} AND message_type = 'password_reset' ORDER BY created_at DESC LIMIT 1`);
  out.requestAgainAtOnce = `${await ask('kuncibeli')} -> ${codes()} messages`;
  await sleep(2200);
  out.requestAfterInterval = `${await ask('kuncibeli')} -> ${codes()} messages`;
  const code = lastCode();
  const tokenBefore = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).json?.data?.id_token;
  out.wrongCode = await reset('kuncibeli', code === '000000' ? '111111' : '000000', 'lupa-lagi-123');
  out.failedAfterWrong = sql(`SELECT failed_attempts FROM users WHERE username = 'kuncibeli'`);
  out.shortPassword = await reset('kuncibeli', code, 'pendek');
  out.viaSellerEndpoint = await reset('kuncibeli', code, 'lupa-lagi-123', 'seller');
  out.rightCode = await reset('kuncibeli', code, 'lupa-lagi-123');
  out.afterReset = sql(`SELECT failed_attempts, password_reset_token IS NULL, password_changed_at IS NOT NULL, (SELECT count(*) FROM json_web_tokens WHERE user_id = users.id) FROM users WHERE username = 'kuncibeli'`);
  out.oldJwt = (await api('GET', '/v1/buyer/users/me', null, tokenBefore)).status;
  out.oldPassword = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).status;
  out.newPassword = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('lupa-lagi-123') })).status;
  out.codeReused = await reset('kuncibeli', code, 'lagi-lagi-123');

  // an expired code fails, even the right one
  await sleep(2200);
  await ask('kuncibeli');
  const code2 = lastCode();
  sql(`UPDATE users SET password_reset_sent_at = password_reset_sent_at - 16 * 60 * 1000000000::bigint WHERE username = 'kuncibeli'`);
  out.expiredCode = await reset('kuncibeli', code2, 'kedaluwarsa-1');

  // a locked account: the reset unlocks it; wrong codes past 2 x max discard the code
  for (let i = 1; i <= 5; i++) await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('kunci-' + i) });
  out.lockedBefore = sql(`SELECT failed_attempts, locked_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
  await sleep(2200);
  out.requestWhileLocked = await ask('kuncibeli');
  const code3 = lastCode();
  out.burn = [];
  for (let i = 1; i <= 5; i++) out.burn.push(await reset('kuncibeli', String((Number(code3) + i) % 1000000).padStart(6, '0'), 'buka-kunci-123'));
  out.afterBurn = sql(`SELECT failed_attempts, password_reset_token IS NULL FROM users WHERE username = 'kuncibeli'`);
  out.rightAfterBurn = await reset('kuncibeli', code3, 'buka-kunci-123');
  await sleep(2200);
  await ask('kuncibeli');
  out.resetUnlocks = await reset('kuncibeli', lastCode(), 'rahasia123');
  out.afterUnlockReset = sql(`SELECT failed_attempts, locked_at IS NULL, unlock_token IS NULL FROM users WHERE username = 'kuncibeli'`);
  out.signInAfter = (await api('POST', '/v1/buyer/users/sign_in', { login: 'kuncibeli', password: b64('rahasia123') })).status;

  // sellers: same flow on their own endpoint; a buyer endpoint doesn't reach a seller
  out.sellerViaBuyer = `${await ask('sari')} -> ${sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'password_reset'`)} messages`;
  out.sellerRequest = await ask('sari', 'seller');
  const sellerCode = decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'password_reset' ORDER BY created_at DESC LIMIT 1`));
  out.sellerReset = await reset('sari', sellerCode, 'baru12345', 'seller');
  out.sellerSignIn = (await api('POST', '/v1/seller/users/sign_in', { login: 'sari', password: b64('baru12345') })).status;
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${Array.isArray(v) ? '\n      ' + v.join('\n      ') : v}`);
});

await step('sign-in with a WhatsApp code when otp_required_for_login is on', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => { try { return run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q], { stdio: ['ignore', 'pipe', 'pipe'] }).toString().trim(); } catch (e) { return 'SQL ERROR ' + String(e.stderr ?? e.message).slice(0, 200); } };
  const b64 = (s) => Buffer.from(s).toString('base64');
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const signIn = async (login, password, otp, role = 'buyer') => {
    const body = { login, password: b64(password) };
    if (otp !== undefined) body.otp = b64(otp);
    const r = await fetch(`http://localhost:19000/v1/${role}/users/sign_in`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    const json = await r.json().catch(() => null);
    return `${r.status} ${json?.message ?? ''}${json?.data?.id_token ? ' +jwt' : ''}`.trim();
  };
  const user = (name) => `(SELECT id FROM users WHERE username = '${name}')`;
  const codes = (name) => sql(`SELECT count(*) FROM messages WHERE user_id = ${user(name)} AND message_type = 'login'`);
  const lastCode = (name) => decryptCode(sql(`SELECT body FROM messages WHERE user_id = ${user(name)} AND message_type = 'login' ORDER BY created_at DESC LIMIT 1`));
  const other = (code) => code === '000000' ? '111111' : '000000';
  const out = {};
  out.settingOff = await signIn('kuncibeli', 'rahasia123');
  out.settingOn = sql(`UPDATE setting SET otp_required_for_login = true`);
  try {
    sql(`UPDATE users SET mobile_phone_confirmed_at = NULL WHERE username = 'kuncibeli'`);
    out.passwordOnly = `${await signIn('kuncibeli', 'rahasia123')} -> ${codes('kuncibeli')} codes`;
    out.stored = sql(`SELECT otp_secret ~ '^[0-9a-f]{64}$', round((otp_expired_at - extract(epoch from now()) * 1e9) / 60e9) FROM users WHERE username = 'kuncibeli'`);
    out.againAtOnce = `${await signIn('kuncibeli', 'rahasia123')} -> ${codes('kuncibeli')} codes`;
    const code = lastCode('kuncibeli');
    out.wrongPasswordRightCode = await signIn('kuncibeli', 'salah-salah', code);
    out.wrongCode = await signIn('kuncibeli', 'rahasia123', other(code));
    out.failedAttempts = sql(`SELECT failed_attempts FROM users WHERE username = 'kuncibeli'`);
    out.passwordAloneKeepsCount = `${await signIn('kuncibeli', 'rahasia123')} -> failed ${sql(`SELECT failed_attempts FROM users WHERE username = 'kuncibeli'`)}`;
    out.rightCode = await signIn('kuncibeli', 'rahasia123', code);
    out.afterRightCode = sql(`SELECT failed_attempts, otp_secret IS NULL, otp_expired_at IS NULL, mobile_phone_confirmed_at IS NOT NULL FROM users WHERE username = 'kuncibeli'`);
    out.codeReused = await signIn('kuncibeli', 'rahasia123', code);
    await sleep(2200);
    out.newCode = `${await signIn('kuncibeli', 'rahasia123')} -> ${codes('kuncibeli')} codes`;
    const expired = lastCode('kuncibeli');
    sql(`UPDATE users SET otp_expired_at = otp_expired_at - 6 * 60 * 1000000000::bigint WHERE username = 'kuncibeli'`);
    out.expiredCode = await signIn('kuncibeli', 'rahasia123', expired);
    out.expiredAsksAgain = `${await signIn('kuncibeli', 'rahasia123')} -> ${codes('kuncibeli')} codes`;
    // wrong codes lock the account like wrong passwords (failed_attempts is 2 here)
    const pending = lastCode('kuncibeli');
    out.guesses = [];
    for (let i = 1; i <= 3; i++) out.guesses.push(await signIn('kuncibeli', 'rahasia123', String((Number(pending) + i) % 1000000).padStart(6, '0')));
    out.locked = sql(`SELECT failed_attempts, locked_at IS NOT NULL, unlock_token IS NOT NULL, otp_secret IS NULL FROM users WHERE username = 'kuncibeli'`);
    out.lockMessages = sql(`SELECT message_type, body FROM messages WHERE user_id = ${user('kuncibeli')} AND created_at >= (SELECT locked_at FROM users WHERE username = 'kuncibeli') ORDER BY message_type`).replace(/\n/g, ' ; ');
    await sleep(1500);
    out.warningStatus = sql(`SELECT delivery_status FROM messages WHERE user_id = ${user('kuncibeli')} AND message_type = 'account_locked' ORDER BY created_at DESC LIMIT 1`);
    out.rightCodeWhileLocked = await signIn('kuncibeli', 'rahasia123', pending);
    const unlockCode = decryptCode(sql(`SELECT body FROM messages WHERE user_id = ${user('kuncibeli')} AND message_type = 'unlock' ORDER BY created_at DESC LIMIT 1`));
    const unlocked = await fetch('http://localhost:19000/v1/buyer/users/unlock', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ login: 'kuncibeli', token: b64(unlockCode) }) });
    out.unlock = unlocked.status;
    await sleep(2200);
    await signIn('kuncibeli', 'rahasia123');
    out.afterUnlock = await signIn('kuncibeli', 'rahasia123', lastCode('kuncibeli'));
    // sellers, the owner included
    out.sellerStaff = await signIn('sari', 'baru12345', undefined, 'seller');
    out.sellerStaffCode = await signIn('sari', 'baru12345', lastCode('sari'), 'seller');
    out.sellerOwner = await signIn(LOGIN, PASSWORD, undefined, 'seller');
    out.sellerOwnerCode = await signIn(LOGIN, PASSWORD, lastCode(LOGIN), 'seller');
    out.buyerEndpointForSeller = await signIn('sari', 'baru12345', undefined, 'buyer');
  } finally {
    sql(`UPDATE setting SET otp_required_for_login = false`);
  }
  out.settingOffAgain = await signIn('kuncibeli', 'rahasia123', '999999');
  for (const [k, v] of Object.entries(out)) console.log(`   ${k}: ${Array.isArray(v) ? v.join(' | ') : v}`);
});

await step('users: shows a locked buyer and unlocks it', async () => {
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
});

await step('login: a locked seller unlocks with the texted code', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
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
    await p.getByRole('link', { name: 'Masukkan kode dari WhatsApp' }).click();
    await p.waitForURL(/#\/unlock\?login=sari/);
    if (await p.locator('#login').inputValue() !== 'sari') throw new Error('the login is not carried over');
    const boxes = p.locator('.code-box');
    await boxes.first().waitFor();
    if (await boxes.count() !== 6) throw new Error('expected 6 code boxes');
    const code = decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'unlock' ORDER BY created_at DESC LIMIT 1`));
    const wrong = code === '000000' ? '111111' : '000000';
    await p.getByRole('button', { name: 'Buka kunci' }).click();
    await p.locator('.code-feedback', { hasText: 'Isi ke-6 digit kode.' }).waitFor({ state: 'visible' });
    await boxes.first().focus();
    await p.keyboard.type(wrong);
    const typed = await boxes.evaluateAll((els) => els.map((el) => el.value).join(''));
    if (typed !== wrong) throw new Error(`typing did not move through the boxes: ${typed}`);
    await p.keyboard.press('Backspace');
    await p.keyboard.press('Backspace');
    const afterBack = await boxes.evaluateAll((els) => els.map((el) => el.value).join(''));
    if (afterBack !== wrong.slice(0, 4)) throw new Error(`backspace did not go back: ${afterBack}`);
    await p.keyboard.type(wrong.slice(4));
    await p.getByRole('button', { name: 'Buka kunci' }).click();
    await p.locator('#unlockError', { hasText: 'Kode salah' }).waitFor();
    await boxes.nth(2).fill(code);
    const pasted = await boxes.evaluateAll((els) => els.map((el) => el.value).join(''));
    console.log(`   six digits filled from box 3: ${JSON.stringify(pasted)}`);
    await boxes.first().fill(code);
    const filled = await boxes.evaluateAll((els) => els.map((el) => el.value).join(''));
    if (filled !== code) throw new Error(`a whole code in the first box did not spread: ${filled}`);
    if (await p.locator('.code-feedback').isVisible()) throw new Error('the missing-digits note is still shown');
    await p.screenshot({ path: 'shots/22b-unlock.png' });
    await p.getByRole('button', { name: 'Buka kunci' }).click();
    await p.waitForURL(/#\/login\?login=sari/);
    await p.locator('.toast', { hasText: 'Kunci akun dibuka. Silakan masuk.' }).waitFor();
    await p.locator('#loginForm').waitFor();
    if (await p.locator('#login').inputValue() !== 'sari') throw new Error('the login is not filled in after unlocking');
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    await p.locator('#topbar').waitFor({ state: 'visible' });
  } finally {
    await ctx.close();
  }
});

await step('login: a seller resets a forgotten password with a WhatsApp code', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const lastCode = () => decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'password_reset' ORDER BY created_at DESC LIMIT 1`));
  const sent = () => Number(sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'password_reset'`));
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  try {
    await new Promise((r) => setTimeout(r, 2200));
    await p.goto(APP + '#/login');
    await p.locator('#login').fill('sari');
    await p.getByRole('link', { name: 'Lupa password?' }).click();
    await p.waitForURL(/#\/password_reset\?login=sari/);
    if (await p.locator('#login').inputValue() !== 'sari') throw new Error('the login is not carried over');
    await p.screenshot({ path: 'shots/23a-password-reset-request.png' });
    const before = sent();
    await p.getByRole('button', { name: 'Kirim kode' }).click();
    await p.locator('#resetForm').waitFor({ state: 'visible' });
    if (await p.locator('#resetLogin').textContent() !== 'sari') throw new Error('the reset form does not name the account');
    for (let i = 0; i < 20 && sent() === before; i++) await p.waitForTimeout(250);
    if (sent() !== before + 1) throw new Error('no password reset message was created');
    const resend = p.locator('#resend');
    if (!(await resend.isDisabled()) || !/Kirim ulang kode dalam \d+ detik/.test(await resend.textContent())) throw new Error(`resend is not counting down: ${await resend.textContent()}`);
    const code = lastCode();
    const boxes = p.locator('.code-box');
    const save = p.getByRole('button', { name: 'Simpan password baru' });
    await save.click();
    await p.locator('.code-feedback', { hasText: 'Isi ke-6 digit kode.' }).waitFor({ state: 'visible' });
    await boxes.first().fill(code === '000000' ? '111111' : '000000');
    await p.locator('#password').fill('pendek');
    await p.locator('#passwordConfirmation').fill('pendek');
    await save.click();
    if (!(await p.locator('#password').evaluate((el) => el.matches(':invalid')))) throw new Error('a short password passes');
    await p.locator('#password').fill('baru12345');
    await p.locator('#passwordConfirmation').fill('baru1234x');
    await save.click();
    if (!(await p.locator('#passwordConfirmation').evaluate((el) => el.matches(':invalid')))) throw new Error('a mismatched confirmation passes');
    await p.locator('#passwordConfirmation').fill('baru12345');
    await save.click();
    await p.locator('#resetError', { hasText: 'Kode salah' }).waitFor();
    const cleared = await boxes.evaluateAll((els) => els.map((el) => el.value).join(''));
    if (cleared !== '') throw new Error(`the boxes are not cleared after a wrong code: ${cleared}`);
    await boxes.first().fill(code);
    await p.screenshot({ path: 'shots/23b-password-reset.png' });
    await save.click();
    await p.waitForURL(/#\/login\?login=sari/);
    await p.locator('.toast', { hasText: 'Password diganti. Silakan masuk dengan password baru.' }).waitFor();
    await p.locator('#password').fill('baru12345');
    await p.getByRole('button', { name: /Masuk/ }).click();
    await p.locator('#topbar').waitFor({ state: 'visible' });
  } finally {
    await ctx.close();
  }
});

await step('login: a WhatsApp code is asked when the setting is on', async () => {
  const { execFileSync: run } = await import('node:child_process');
  const sql = (q) => run('psql', [process.env.DB_WRITE_URL, '-At', '-c', q]).toString().trim();
  const lastCode = () => decryptCode(sql(`SELECT body FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'login' ORDER BY created_at DESC LIMIT 1`));
  const codes = () => Number(sql(`SELECT count(*) FROM messages WHERE user_id = (SELECT id FROM users WHERE username = 'sari') AND message_type = 'login'`));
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
    await new Promise((r) => setTimeout(r, 2200));
    await p.goto(APP + '#/login');
    await p.locator('#login').fill('sari');
    await p.locator('#password').fill('baru12345');
    const before = codes();
    await p.getByRole('button', { name: /Masuk/ }).first().click();
    await p.locator('#otpForm').waitFor({ state: 'visible' });
    if (await p.locator('#loginForm').isVisible()) throw new Error('the password form is still shown');
    if (await p.locator('#otpLogin').textContent() !== 'sari') throw new Error('the code form does not name the account');
    for (let i = 0; i < 20 && codes() === before; i++) await p.waitForTimeout(250);
    if (codes() !== before + 1) throw new Error('no login message was created');
    if (!(await p.locator('#resendOtp').isDisabled())) throw new Error('resend is not counting down');
    const code = lastCode();
    const boxes = p.locator('#otpForm .code-box');
    const enter = p.locator('#otpForm').getByRole('button', { name: /Masuk/ });
    await enter.click();
    await p.locator('#otpForm .code-feedback', { hasText: 'Isi ke-6 digit kode.' }).waitFor({ state: 'visible' });
    await boxes.first().fill(code === '000000' ? '111111' : '000000');
    await enter.click();
    await p.locator('#loginError', { hasText: 'Kode salah, sudah dipakai, atau kedaluwarsa' }).waitFor();
    if (!(await p.locator('#otpForm').isVisible())) throw new Error('a wrong code left the code form');
    await boxes.first().fill(code);
    await p.screenshot({ path: 'shots/24-login-otp.png' });
    await enter.click();
    await p.locator('#topbar').waitFor({ state: 'visible' });
    if (sql(`SELECT failed_attempts, otp_secret IS NULL FROM users WHERE username = 'sari'`) !== '0|t') throw new Error('the sign-in did not reset the code');
  } finally {
    await ctx.close();
    sql(`UPDATE setting SET otp_required_for_login = false`);
  }
});

await step('signs out', async () => {
  await page.getByRole('button', { name: 'Keluar' }).click();
  await page.waitForURL(/#\/login/);
  await page.goto(APP + '#/settings');
  await page.waitForURL(/#\/login\?next=%2Fsettings/);
});

await browser.close();
// screenshots go through the log as base64: the artifact store is not reachable from where they are reviewed
const { readdirSync, readFileSync } = await import('node:fs');
for (const file of readdirSync('shots')) {
  const b64 = readFileSync(`shots/${file}`).toString('base64');
  for (let i = 0; i < b64.length; i += 4000) console.log(`SHOT:${file}:${i / 4000}:${b64.slice(i, i + 4000)}`);
}
writeFileSync('problems.txt', problems.join('\n'));

console.log(`RESULT failures=${failures} problems=${problems.length}`);
process.exit(failures ? 1 : 0);
