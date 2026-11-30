// End-to-end test of the seller app against a real backend: drives every page in headless Chromium.
import { chromium } from 'playwright';
import { execFileSync } from 'node:child_process';
import { writeFileSync, mkdirSync } from 'node:fs';

const APP = 'http://localhost:8080/';
const LOGIN = 'bigben';
const PASSWORD = 'secret-password';
const PHOTO = process.env.PHOTO_FILE;
mkdirSync('shots', { recursive: true });

const problems = [];
let failures = 0;
const browser = await chromium.launch();
const context = await browser.newContext({ viewport: { width: 1280, height: 900 }, timezoneId: 'Asia/Jakarta', locale: 'id-ID' });
const page = await context.newPage();
page.setDefaultTimeout(10000);
page.on('console', (m) => { if (m.type() === 'error' || m.type() === 'warning') problems.push(`console.${m.type()}: ${m.text()}`); });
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

await step('creates a category with a photo', async () => {
  await page.locator('#topbar').getByRole('link', { name: 'Kategori', exact: true }).click();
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

await step('keeps the category when its photo is not an image', async () => {
  await closeToasts();
  await page.getByRole('button', { name: 'Ubah Buah' }).click();
  await modal().locator('input[type=file]').setInputFiles({ name: 'notes.png', mimeType: 'image/png', buffer: Buffer.from('not an image') });
  await modal().getByRole('button', { name: 'Simpan' }).click();
  await toast('Kategori disimpan, tetapi foto gagal diunggah: photo: invalid JPG/PNG/WEBP file');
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
  if (gone === 200) throw new Error('old photo was not removed');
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
  await page.locator('#topbar').getByRole('link', { name: 'Produk', exact: true }).click();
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
  await page.locator('#topbar').getByRole('link', { name: 'Produk', exact: true }).click();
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

await step('works on a phone-sized screen', async () => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(APP + '#/transactions');
  await page.getByRole('button', { name: 'Menu' }).click();
  await page.locator('#topbar').getByRole('link', { name: 'Produk', exact: true }).click();
  await page.getByRole('heading', { name: 'Produk' }).waitFor();
  await page.locator('#mainNav.show').waitFor({ state: 'detached' }).catch(() => {});
  await shot('09-mobile-products');
  await page.setViewportSize({ width: 1280, height: 900 });
});

await step('shows not found for unknown pages', async () => {
  await page.goto(APP + '#/nope');
  await page.getByRole('heading', { name: 'Halaman tidak ditemukan' }).waitFor();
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
