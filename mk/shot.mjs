import { chromium } from 'playwright';
const pages = ['backend-sessions-create', 'backend-home-index', 'backend-products-create', 'frontend-sessions-create', 'frontend-home-index', 'backend-users-create', 'backend-messages-index', 'backend-messages-show', 'backend-messages-create', 'backend-orders-index', 'frontend-coverage_areas-index'];
const browser = await chromium.launch();
for (const [w, h, tag] of [[1366, 900, 'desktop'], [390, 844, 'mobile']]) {
  const page = await browser.newPage({ viewport: { width: w, height: h } });
  page.on('console', m => console.log(`CONSOLE ${tag}:`, m.type(), m.text()));
  page.on('pageerror', e => console.log(`PAGEERROR ${tag}:`, e.message));
  page.on('requestfailed', r => console.log(`REQFAIL ${tag}:`, r.url()));
  page.on('response', r => { if (r.status() >= 400) console.log(`HTTP ${r.status()} ${tag}:`, r.url()); });
  for (const p of pages) {
    if (tag === 'mobile' && !p.includes('home') && !p.includes('users-create')) continue;
    await page.goto(`http://127.0.0.1:8000/_render/${p}.html`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(800);
    await page.screenshot({ path: `shots/${tag}-${p}.png`, fullPage: true });
  }
  await page.close();
}
await browser.close();
