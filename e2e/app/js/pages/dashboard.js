// Dashboard: the store's buyers, orders and profit for a period (GET /v1/seller/dashboard), compared with the period
// of the same length just before. The backend recomputes the numbers every 10 minutes, so the newest orders show a
// little later ("Diperbarui …").
import { api } from '../api.js';
import { dateTime, fromDate, number, rupiah } from '../format.js';
import { currentQuery, navigate } from '../router.js';
import { $, $$, html, loading, mount, pageError, raw } from '../ui.js';

const pad = (n) => String(n).padStart(2, '0');
const ymd = (date) => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
const addDays = (date, days) => new Date(date.getFullYear(), date.getMonth(), date.getDate() + days);

// The period choices: each gives its first and last day (both included) for today.
const PERIODS = [
  { key: 'today', label: 'Hari ini', range: (t) => [t, t] },
  { key: '7d', label: '7 hari', range: (t) => [addDays(t, -6), t] },
  { key: '30d', label: '30 hari', range: (t) => [addDays(t, -29), t] },
  { key: 'month', label: 'Bulan ini', range: (t) => [new Date(t.getFullYear(), t.getMonth(), 1), t] },
  { key: 'last_month', label: 'Bulan lalu', range: (t) => [new Date(t.getFullYear(), t.getMonth() - 1, 1), new Date(t.getFullYear(), t.getMonth(), 0)] },
  { key: 'year', label: 'Tahun ini', range: (t) => [new Date(t.getFullYear(), 0, 1), t] },
];

// What the chart can show, from each day's (or month's) figures.
const METRICS = [
  { key: 'revenue', label: 'Pendapatan', money: true },
  { key: 'net_profit', label: 'Laba bersih', money: true },
  { key: 'completed_orders', label: 'Transaksi selesai' },
  { key: 'created_orders', label: 'Transaksi dibuat' },
  { key: 'new_buyers', label: 'Pembeli baru' },
];

// The period in the URL (?period=… or ?start=…&end=… for a custom one), as first and last day.
function periodOf(query) {
  const today = new Date();
  const t = new Date(today.getFullYear(), today.getMonth(), today.getDate());
  const start = query.get('start');
  const end = query.get('end');
  if (start && end && /^\d{4}-\d{2}-\d{2}$/.test(start) && /^\d{4}-\d{2}-\d{2}$/.test(end)) {
    return { key: 'custom', start, end };
  }
  const choice = PERIODS.find((p) => p.key === query.get('period')) ?? PERIODS[2];
  const [from, to] = choice.range(t);
  return { key: choice.key, start: ymd(from), end: ymd(to) };
}

// The change against the previous period, as a small coloured note ("▲ 12%"); a cost going up is bad news.
function change(current, previous, { lowerIsBetter = false } = {}) {
  if (!previous) {
    return current ? html`<span class="text-secondary small">baru</span>` : html`<span class="text-secondary small">–</span>`;
  }
  const pct = Math.round(((current - previous) / Math.abs(previous)) * 100);
  if (pct === 0) return html`<span class="text-secondary small">sama</span>`;
  const good = lowerIsBetter ? pct < 0 : pct > 0;
  return html`<span class="small ${good ? 'text-success' : 'text-danger'}">${raw(pct > 0 ? '▲' : '▼')} ${number(Math.abs(pct))}%</span>`;
}

function card(label, value, note, icon) {
  return html`<div class="col-6 col-lg-3">
    <div class="card h-100"><div class="card-body">
      <div class="text-secondary small"><i class="fa-solid ${raw(icon)} me-1"></i>${label}</div>
      <div class="fs-4 fw-semibold">${value}</div>
      <div>${note}</div>
    </div></div></div>`;
}

// A bar chart drawn as SVG: one bar per day (or month), its value on hover.
function chart(series, metric) {
  if (!series.length) return '';
  const values = series.map((s) => Number(s[metric.key]) || 0);
  const max = Math.max(...values, 0);
  const min = Math.min(...values, 0);
  const span = max - min || 1;
  const width = 800;
  const height = 220;
  const top = 10;
  const bottom = 24;
  const plot = height - top - bottom;
  const barWidth = width / series.length;
  const y = (v) => top + ((max - v) / span) * plot;
  const zero = y(0);
  const format = metric.money ? rupiah : number;
  // at most ~12 labels under the bars
  const every = Math.max(1, Math.ceil(series.length / 12));
  const bars = series.map((s, i) => {
    const v = values[i];
    const barTop = Math.min(y(v), zero);
    const barHeight = Math.max(Math.abs(zero - y(v)), v ? 1 : 0);
    const label = s.date.length > 7 ? s.date.slice(8) + '/' + s.date.slice(5, 7) : s.date.slice(5) + '/' + s.date.slice(2, 4);
    return html`<g>
      <rect x="${(i * barWidth + barWidth * 0.15).toFixed(1)}" y="${barTop.toFixed(1)}" width="${(barWidth * 0.7).toFixed(1)}" height="${barHeight.toFixed(1)}"
        class="${v < 0 ? 'bar-negative' : 'bar'}"><title>${s.date}: ${format(v)}</title></rect>
      ${i % every === 0 ? html`<text x="${(i * barWidth + barWidth / 2).toFixed(1)}" y="${height - 6}" text-anchor="middle" class="bar-label">${label}</text>` : ''}
    </g>`;
  });
  return html`<svg class="dashboard-chart" viewBox="0 0 ${width} ${height}" role="img" aria-label="${metric.label}">
    <line x1="0" x2="${width}" y1="${zero.toFixed(1)}" y2="${zero.toFixed(1)}" class="axis"></line>
    ${bars}
  </svg>
  <div class="d-flex justify-content-between text-secondary small"><span>Terendah ${format(min)}</span><span>Tertinggi ${format(max)}</span></div>`;
}

export async function renderDashboard(_params, query) {
  const period = periodOf(query);
  const metric = METRICS.find((m) => m.key === query.get('metric')) ?? METRICS[0];
  loading();
  let data;
  try {
    data = await api.get('/v1/seller/dashboard', {
      period_start: fromDate(period.start),
      period_end: fromDate(period.end, true),
    });
  } catch (error) {
    pageError(error, () => renderDashboard(_params, query));
    return;
  }
  const t = data.totals;
  const p = data.previous;
  const go = (values) => {
    const next = new URLSearchParams(values);
    if (metric.key !== METRICS[0].key) next.set('metric', metric.key);
    navigate('/dashboard?' + next.toString());
  };
  const root = mount(html`
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
      <h1 class="h4 mb-0">Dashboard</h1>
      <div class="text-secondary small">${data.updated_at ? html`Diperbarui ${dateTime(data.updated_at)} · setiap 10 menit` : 'Belum dihitung: angka muncul dalam 10 menit'}</div>
    </div>
    <div class="d-flex flex-wrap align-items-end gap-2 mb-3">
      <div class="btn-group flex-wrap" role="group" aria-label="Periode">
        ${PERIODS.map((x) => html`<button class="btn btn-sm ${x.key === period.key ? 'btn-success' : 'btn-outline-success'}" data-period="${x.key}" type="button">${x.label}</button>`)}
      </div>
      <form class="d-flex align-items-end gap-2" id="customPeriod">
        <div><label class="form-label small mb-0" for="periodStart">Dari</label>
          <input class="form-control form-control-sm" id="periodStart" type="date" value="${data.period_start}" required></div>
        <div><label class="form-label small mb-0" for="periodEnd">Sampai</label>
          <input class="form-control form-control-sm" id="periodEnd" type="date" value="${data.period_end}" required></div>
        <button class="btn btn-sm ${period.key === 'custom' ? 'btn-success' : 'btn-outline-success'}" type="submit">Terapkan</button>
      </form>
    </div>
    <p class="text-secondary small">Dibandingkan dengan ${data.previous_period_start} s.d. ${data.previous_period_end}. Uang dihitung dari transaksi yang selesai.</p>

    <h2 class="h6 text-secondary text-uppercase">Pembeli</h2>
    <div class="row g-3 mb-4">
      ${card('Pembeli baru', number(t.new_buyers), change(t.new_buyers, p.new_buyers), 'fa-user-plus')}
      ${card('Pembeli bertransaksi', number(t.ordering_buyers), change(t.ordering_buyers, p.ordering_buyers), 'fa-users')}
      ${card('Transaksi pertama', number(t.first_time_buyers), change(t.first_time_buyers, p.first_time_buyers), 'fa-star')}
      ${card('Rata-rata nilai pesanan', rupiah(data.average_order_value), html`<span class="text-secondary small">pendapatan ÷ transaksi selesai</span>`, 'fa-scale-balanced')}
    </div>

    <h2 class="h6 text-secondary text-uppercase">Transaksi</h2>
    <div class="row g-3 mb-4">
      ${card('Dibuat', number(t.created_orders), change(t.created_orders, p.created_orders), 'fa-cart-shopping')}
      ${card('Selesai', number(t.completed_orders), change(t.completed_orders, p.completed_orders), 'fa-circle-check')}
      ${card('Dibatalkan', number(t.cancelled_orders), change(t.cancelled_orders, p.cancelled_orders, { lowerIsBetter: true }), 'fa-ban')}
      ${card('Pendapatan', rupiah(t.revenue), change(t.revenue, p.revenue), 'fa-wallet')}
    </div>

    <h2 class="h6 text-secondary text-uppercase">Laba</h2>
    <div class="row g-3 mb-4">
      ${card('Penjualan', rupiah(t.gross_sales), change(t.gross_sales, p.gross_sales), 'fa-basket-shopping')}
      ${card('Modal', rupiah(t.cost_of_goods), change(t.cost_of_goods, p.cost_of_goods, { lowerIsBetter: true }), 'fa-boxes-stacked')}
      ${card('Laba kotor', rupiah(t.gross_profit), change(t.gross_profit, p.gross_profit), 'fa-chart-line')}
      ${card('Laba bersih', rupiah(t.net_profit), change(t.net_profit, p.net_profit), 'fa-sack-dollar')}
    </div>

    <div class="row g-3 mb-4">
      <div class="col-lg-8"><div class="card h-100"><div class="card-body">
        <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-2">
          <h2 class="h6 mb-0">Per ${data.interval === 'month' ? 'bulan' : 'hari'}</h2>
          <select class="form-select form-select-sm w-auto" id="metric" aria-label="Data grafik">
            ${METRICS.map((m) => html`<option value="${m.key}" ${m.key === metric.key ? raw('selected') : ''}>${m.label}</option>`)}
          </select>
        </div>
        ${chart(data.series, metric)}
      </div></div></div>
      <div class="col-lg-4"><div class="card h-100"><div class="card-body">
        <h2 class="h6">Rincian laba</h2>
        <table class="table table-sm mb-0"><tbody>
          <tr><td>Penjualan</td><td class="amount">${rupiah(t.gross_sales)}</td></tr>
          <tr><td>+ Ongkir dibayar pembeli</td><td class="amount">${rupiah(t.delivery_fees)}</td></tr>
          <tr><td>− Diskon (promo, voucher, poin)</td><td class="amount">${rupiah(t.discounts)}</td></tr>
          <tr class="fw-semibold"><td>= Pendapatan</td><td class="amount">${rupiah(t.revenue)}</td></tr>
          <tr><td>− Modal</td><td class="amount">${rupiah(t.cost_of_goods)}</td></tr>
          <tr><td>− Biaya kirim</td><td class="amount">${rupiah(t.delivery_costs)}</td></tr>
          <tr><td>− Biaya pembayaran</td><td class="amount">${rupiah(t.payment_fees)}</td></tr>
          <tr class="fw-semibold"><td>= Laba bersih</td><td class="amount">${rupiah(t.net_profit)}</td></tr>
        </tbody></table>
        <p class="text-secondary small mt-2 mb-0">Modal = harga modal varian × jumlah terjual, saat transaksi dibuat.</p>
      </div></div></div>
    </div>

    <div class="card mb-4"><div class="card-body">
      <h2 class="h6">Produk terlaris</h2>
      ${data.best_selling_products.length ? html`<div class="table-responsive"><table class="table table-sm align-middle mb-0">
        <thead><tr><th>#</th><th>Produk</th><th class="amount">Transaksi</th><th class="amount">Jumlah</th><th class="amount">Penjualan</th><th class="amount">Laba kotor</th></tr></thead>
        <tbody>${data.best_selling_products.map((x, i) => html`<tr>
          <td>${i + 1}</td>
          <td><a href="#/products/${x.product_id}">${x.product_name}</a></td>
          <td class="amount">${number(x.orders)}</td>
          <td class="amount">${number(x.quantity)}</td>
          <td class="amount">${rupiah(x.sales)}</td>
          <td class="amount">${rupiah(x.sales - x.cost_of_goods)}</td>
        </tr>`)}</tbody></table></div>`
    : html`<p class="text-secondary mb-0">Belum ada transaksi selesai pada periode ini.</p>`}
    </div></div>
  `);

  $$('[data-period]', root).forEach((button) => button.addEventListener('click', () => go({ period: button.dataset.period })));
  $('#customPeriod', root).addEventListener('submit', (event) => {
    event.preventDefault();
    const start = $('#periodStart', root).value;
    const end = $('#periodEnd', root).value;
    if (start && end) go(start <= end ? { start, end } : { start: end, end: start });
  });
  $('#metric', root).addEventListener('change', (event) => {
    const next = currentQuery();
    next.set('metric', event.target.value);
    navigate('/dashboard?' + next.toString());
  });
}
