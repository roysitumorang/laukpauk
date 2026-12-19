import { api } from '../api.js';
import { reloadOnEvents } from '../events.js';
import { dateTime, fromDate, number, phone, rupiah } from '../format.js';
import { currentQuery, navigate, setQuery } from '../router.js';
import {
  $, $$, confirmDialog, debounce, formModal, html, loading, mount, onPageClick, pageError, pagination, photo, raw,
  runAction, toast,
} from '../ui.js';

const PATH = '/v1/seller/transactions';
// models.VoucherType on the backend: 0 is the delivery cost, 1 the shopping cost.
const VOUCHER_DELIVERY = 0;

// models.TransactionStatus on the backend.
export const STATUS = {
  PENDING: 0,
  PAID: 1,
  CANCELLATION_REQUESTED: 2, // sub status only
  PROCESSED: 3,
  SHIPPED: 4,
  RECEIVED: 5, // sub status only
  COMPLAINED: 6, // sub status only
  COMPLETED: 7,
  CANCELLED: 8,
};

const STATUS_LABELS = {
  [STATUS.PENDING]: ['Menunggu pembayaran', 'warning'],
  [STATUS.PAID]: ['Dibayar', 'primary'],
  [STATUS.CANCELLATION_REQUESTED]: ['Pembatalan diajukan', 'danger'],
  [STATUS.PROCESSED]: ['Diproses', 'info'],
  [STATUS.SHIPPED]: ['Dikirim', 'info'],
  [STATUS.RECEIVED]: ['Diterima pembeli', 'success'],
  [STATUS.COMPLAINED]: ['Dikomplain', 'danger'],
  [STATUS.COMPLETED]: ['Selesai', 'success'],
  [STATUS.CANCELLED]: ['Dibatalkan', 'secondary'],
};

const FILTERS = [
  ['', 'Semua'],
  [STATUS.PENDING, 'Belum dibayar'],
  [STATUS.PAID, 'Perlu diproses'],
  [STATUS.PROCESSED, 'Siap dikirim'],
  [STATUS.SHIPPED, 'Dikirim'],
  [STATUS.COMPLETED, 'Selesai'],
  [STATUS.CANCELLED, 'Dibatalkan'],
];

function statusBadge(status) {
  const [label, variant] = STATUS_LABELS[status] ?? [`Status ${status}`, 'secondary'];
  return html`<span class="badge text-bg-${raw(variant)}">${label}</span>`;
}

// The status, plus the sub status when it says more (a cancellation request, a receipt, a complaint).
export function statusBadges(t) {
  const extra = t.sub_status !== t.status && [STATUS.CANCELLATION_REQUESTED, STATUS.RECEIVED, STATUS.COMPLAINED].includes(t.sub_status);
  return html`${statusBadge(t.status)}${extra ? html` ${statusBadge(t.sub_status)}` : ''}`;
}

const isRevised = (t) => t.status >= STATUS.PROCESSED && t.status !== STATUS.CANCELLED;
const totalOf = (t) => (isRevised(t) ? t.revised_payment_amount : t.payment_amount);

export async function renderTransactions(_params, query, isCurrent) {
  loading();
  const q = query.get('q') || '';
  const status = query.get('status') ?? '';
  const from = query.get('from') || '';
  const to = query.get('to') || '';
  const page = Number(query.get('page')) || 1;
  let data;
  try {
    data = await api.list(PATH, {
      q,
      status,
      page,
      limit: 25,
      sort_by: 'id:desc',
      created_at_start: fromDate(from),
      created_at_end: fromDate(to, true),
    });
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderTransactions(_params, currentQuery(), isCurrent));
    return;
  }
  if (!isCurrent()) return;
  // a new or changed order shows at once
  reloadOnEvents(isCurrent, () => renderTransactions(_params, currentQuery(), isCurrent));
  const rows = data?.rows ?? [];
  const filtered = q || status !== '' || from || to;

  const root = mount(html`
    <h1 class="h3 mb-3">Transaksi</h1>
    <ul class="nav nav-pills mb-3 flex-nowrap overflow-auto">
      ${FILTERS.map(([value, label]) => html`<li class="nav-item">
        <a class="nav-link text-nowrap ${String(value) === status ? 'active' : ''}" href="#" data-status="${value}">${label}</a></li>`)}
    </ul>
    <div class="card shadow-sm">
      <div class="card-body">
        <form class="row g-2 mb-3" id="filters">
          <div class="col-md-5">
            <div class="input-group">
              <span class="input-group-text"><i class="fa-solid fa-magnifying-glass"></i></span>
              <input class="form-control" name="q" type="search" placeholder="Cari nomor transaksi atau penerima" value="${q}" aria-label="Cari transaksi">
            </div>
          </div>
          <div class="col-6 col-md-3">
            <div class="input-group"><span class="input-group-text">Dari</span>
              <input class="form-control" name="from" type="date" value="${from}" aria-label="Dari tanggal"></div>
          </div>
          <div class="col-6 col-md-3">
            <div class="input-group"><span class="input-group-text">Sampai</span>
              <input class="form-control" name="to" type="date" value="${to}" aria-label="Sampai tanggal"></div>
          </div>
          <div class="col-md-1 d-grid">
            <button class="btn btn-outline-secondary" type="button" id="resetFilters" title="Hapus filter" ${filtered ? '' : 'disabled'}>
              <i class="fa-solid fa-filter-circle-xmark"></i><span class="d-md-none ms-1">Hapus filter</span></button>
          </div>
        </form>
        ${rows.length === 0
          ? html`<p class="text-secondary text-center py-4 mb-0">${filtered ? 'Tidak ada transaksi yang cocok.' : 'Belum ada transaksi.'}</p>`
          : html`<div class="table-responsive"><table class="table table-hover mb-3">
            <thead><tr><th>Nomor</th><th>Dibuat</th><th>Penerima</th><th>Pengiriman</th><th class="amount">Total</th><th>Status</th></tr></thead>
            <tbody>${rows.map((t) => html`<tr class="cursor-pointer" data-open="${t.id}">
              <td><a class="fw-medium text-decoration-none" href="#/transactions/${t.id}">${t.reference_number}</a></td>
              <td class="text-nowrap small">${dateTime(t.created_at)}</td>
              <td>${t.recipient_name}<div class="text-secondary small">${phone(t.recipient_mobile_phone)}</div></td>
              <td class="text-nowrap small">${dateTime(t.delivery_datetime)}</td>
              <td class="amount">${rupiah(totalOf(t))}</td>
              <td>${statusBadges(t)}</td></tr>`)}</tbody></table></div>`}
        <div id="pager">${pagination(data?.info)}</div>
      </div>
    </div>`);

  const filters = $('#filters');
  filters.addEventListener('submit', (event) => event.preventDefault());
  filters.q.addEventListener('input', debounce(() => setQuery({ q: filters.q.value.trim(), page: '' })));
  for (const input of [filters.from, filters.to]) {
    input.addEventListener('change', () => setQuery({ [input.name]: input.value, page: '' }));
  }
  $('#resetFilters').addEventListener('click', () => navigate('/transactions'));
  onPageClick($('#pager'), (n) => setQuery({ page: n }));
  root.addEventListener('click', (event) => {
    const tab = event.target.closest('[data-status]');
    if (tab) {
      event.preventDefault();
      setQuery({ status: tab.dataset.status, page: '' });
      return;
    }
    const row = event.target.closest('[data-open]');
    if (row && !event.target.closest('a')) navigate(`/transactions/${row.dataset.open}`);
  });
}

function breakdownRow(label, value, { minus = false, strong = false } = {}) {
  return html`<dt class="col-7 ${strong ? 'fw-semibold text-body' : ''}">${label}</dt>
    <dd class="col-5 mb-1 ${strong ? 'fw-semibold' : ''}">${minus ? '−' : ''}${rupiah(value)}</dd>`;
}

function timeline(t) {
  const events = [
    ['Dibuat', t.created_at],
    ['Dibayar', t.paid_at],
    ['Pembatalan diajukan', t.cancellation_requested_at],
    ['Dibatalkan', t.cancelled_at],
    ['Diproses', t.processed_at],
    ['Dikirim', t.shipped_at],
    [t.sub_status === STATUS.COMPLAINED ? 'Dikomplain' : 'Diterima pembeli', t.received_at],
    ['Selesai', t.completed_at],
  ].filter(([, at]) => at);
  return html`<ul class="list-unstyled small mb-0">${events.map(([label, at]) => html`<li class="d-flex justify-content-between gap-3 mb-1">
    <span class="text-secondary">${label}</span><span>${dateTime(at)}</span></li>`)}</ul>`;
}

export async function renderTransaction({ id }, _query, isCurrent) {
  loading();
  let t;
  try {
    t = await api.get(`${PATH}/${encodeURIComponent(id)}`);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderTransaction({ id }, _query, isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const items = t.items ?? [];
  const revised = isRevised(t);
  const reload = () => renderTransaction({ id }, _query, isCurrent);
  // the buyer paid, asked to cancel, received or complained: shown at once
  reloadOnEvents(isCurrent, reload, (data) => data?.id === id);

  const actions = [];
  if (t.sub_status === STATUS.CANCELLATION_REQUESTED) {
    actions.push(html`<button class="btn btn-danger" data-action="cancel" type="button"><i class="fa-solid fa-ban me-1"></i>Setujui pembatalan</button>`);
  } else if (t.status === STATUS.PAID) {
    actions.push(html`<button class="btn btn-success" data-action="process" type="button"><i class="fa-solid fa-box-open me-1"></i>Proses pesanan</button>`);
  } else if (t.status === STATUS.PROCESSED) {
    actions.push(html`<button class="btn btn-success" data-action="ship" type="button"><i class="fa-solid fa-truck me-1"></i>Kirim pesanan</button>`);
  } else if (t.status === STATUS.SHIPPED) {
    // a complaint is settled by phone; then the seller completes or cancels the order
    if (t.sub_status === STATUS.COMPLAINED) {
      actions.push(html`<button class="btn btn-outline-danger" data-action="cancel" type="button"><i class="fa-solid fa-ban me-1"></i>Batalkan pesanan</button>`);
    }
    actions.push(html`<button class="btn btn-success" data-action="complete" type="button"><i class="fa-solid fa-circle-check me-1"></i>Tandai selesai</button>`);
  }

  const root = mount(html`
    <nav aria-label="breadcrumb"><ol class="breadcrumb">
      <li class="breadcrumb-item"><a href="#/transactions">Transaksi</a></li>
      <li class="breadcrumb-item active" aria-current="page">${t.reference_number}</li></ol></nav>
    <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
      <div>
        <h1 class="h3 mb-1">${t.reference_number}</h1>
        <div>${statusBadges(t)}</div>
      </div>
      <div class="d-flex flex-wrap gap-2">
        <button class="btn btn-outline-secondary" data-action="invoice" type="button"><i class="fa-solid fa-file-invoice me-1"></i>Invoice</button>
        ${actions}
      </div>
    </div>
    ${t.sub_status === STATUS.CANCELLATION_REQUESTED || t.cancellation_reason
      ? html`<div class="alert alert-warning"><strong>Alasan pembatalan:</strong> ${t.cancellation_reason || '–'}</div>` : ''}
    ${t.complaint ? html`<div class="alert alert-danger"><strong>Komplain pembeli:</strong> ${t.complaint}
      ${t.sub_status === STATUS.COMPLAINED ? html`<div class="small mt-1">Hubungi pembeli di ${t.recipient_mobile_phone || 'nomornya'}, lalu tandai selesai atau batalkan pesanan.</div>` : ''}</div>` : ''}
    <div class="row g-4">
      <div class="col-lg-8">
        <div class="card shadow-sm mb-4">
          <div class="card-header bg-body"><h2 class="h5 mb-0">Barang</h2></div>
          <div class="table-responsive"><table class="table mb-0">
            <thead><tr><th class="col-thumb"></th><th>Produk</th><th class="amount">Harga</th><th class="amount">Jumlah</th><th class="amount">Subtotal</th></tr></thead>
            <tbody>${items.map((item) => {
              const changed = revised && item.revised_quantity !== item.quantity;
              return html`<tr>
                <td>${photo(item.product_photo_url, item.product_name)}</td>
                <td><div class="fw-medium">${item.product_name}</div>
                  <div class="text-secondary small">${item.stock_unit}</div>
                  ${item.buyer_note ? html`<div class="small"><i class="fa-regular fa-comment me-1"></i>${item.buyer_note}</div>` : ''}
                  ${item.revision_note ? html`<div class="small text-danger"><i class="fa-solid fa-pen-to-square me-1"></i>${item.revision_note}</div>` : ''}
                  ${item.out_of_stock ? html`<span class="badge text-bg-danger">Stok habis</span>` : ''}</td>
                <td class="amount">${rupiah(item.selling_price)}</td>
                <td class="amount">${changed ? html`<s class="text-secondary">${number(item.quantity)}</s> ${number(item.revised_quantity)}` : number(item.quantity)}</td>
                <td class="amount">${changed ? html`<s class="text-secondary small">${rupiah(item.subtotal)}</s><br>${rupiah(item.revised_subtotal)}` : rupiah(item.subtotal)}</td>
              </tr>`;
            })}</tbody></table></div>
        </div>
        <div class="card shadow-sm">
          <div class="card-header bg-body"><h2 class="h5 mb-0">Rincian pembayaran</h2></div>
          <div class="card-body"><dl class="row breakdown mb-0">
            ${breakdownRow('Total belanja', t.shopping_cost)}
            ${t.promotion_discount ? breakdownRow(`Promo ${t.promotion_code ?? ''}`, t.promotion_discount, { minus: true }) : ''}
            ${t.voucher_discount ? breakdownRow(t.voucher_type === VOUCHER_DELIVERY ? 'Voucher ongkir' : 'Voucher belanja', t.voucher_discount, { minus: true }) : ''}
            ${t.points_discount ? breakdownRow('Poin', t.points_discount, { minus: true }) : ''}
            ${t.wallet_discount ? breakdownRow('Dompet', t.wallet_discount, { minus: true }) : ''}
            ${breakdownRow('Ongkos kirim', t.delivery_estimated_cost)}
            ${breakdownRow('Total dibayar', t.payment_amount, { strong: true })}
            ${revised && t.revised_payment_amount !== t.payment_amount ? breakdownRow('Total setelah revisi', t.revised_payment_amount, { strong: true }) : ''}
            ${t.revision_refund ? breakdownRow('Selisih revisi ke dompet pembeli', t.revision_refund) : ''}
            ${t.cancellation_refund ? breakdownRow('Dikembalikan ke dompet pembeli', t.cancellation_refund) : ''}
            ${t.points_refund ? html`<dt class="col-7">Poin dikembalikan</dt><dd class="col-5 mb-1">${number(t.points_refund)}</dd>` : ''}
          </dl>
          <p class="small text-secondary mb-0 mt-2">${t.payment_channel_name ? html`Pembayaran: ${t.payment_channel_name}` : ''}
            ${t.payment_status !== null && t.payment_status !== undefined ? html` · ${PAYMENT_STATUSES[t.payment_status] ?? t.payment_status}` : ''}
            ${t.payment_gateway !== null && t.payment_gateway !== undefined ? html` · lewat ${PAYMENT_GATEWAYS[t.payment_gateway] ?? t.payment_gateway}` : ''}
            ${t.payment_code && t.payment_type === 0 ? html`<br>Kode pembayaran: <span class="font-monospace">${t.payment_code}</span>` : ''}
            ${t.paid_at ? html`<br>Dibayar ${dateTime(t.paid_at)}` : ''}
            ${t.payment_fee ? html` · biaya gateway ${rupiah(t.payment_fee)}` : ''}
            ${t.payment_failure_reason ? html`<br>Gagal: ${t.payment_failure_reason}` : ''}</p>
          ${latePayment(t)}</div>
        </div>
      </div>
      <div class="col-lg-4">
        <div class="card shadow-sm mb-4">
          <div class="card-header bg-body"><h2 class="h5 mb-0">Pengiriman</h2></div>
          <div class="card-body small">
            <p class="mb-2"><i class="fa-solid fa-user me-2 text-secondary"></i>${t.recipient_name}<br>
              <i class="fa-solid fa-phone me-2 text-secondary"></i>${phone(t.recipient_mobile_phone)}</p>
            <p class="mb-2"><i class="fa-solid fa-location-dot me-2 text-secondary"></i>${t.delivery_street_address}
              ${t.delivery_street_address_note ? html`<br><span class="text-secondary">${t.delivery_street_address_note}</span>` : ''}</p>
            <p class="mb-2"><i class="fa-solid fa-clock me-2 text-secondary"></i>${dateTime(t.delivery_datetime)}</p>
            <p class="mb-2"><i class="fa-solid fa-route me-2 text-secondary"></i>${number(t.delivery_distance_km)} km ·
              ongkir aktual ${rupiah(t.delivery_actual_cost)}</p>
            ${t.delivery_instruction ? html`<p class="mb-2"><i class="fa-solid fa-circle-info me-2 text-secondary"></i>${t.delivery_instruction}</p>` : ''}
            ${t.buyer_note ? html`<p class="mb-0"><i class="fa-regular fa-comment me-2 text-secondary"></i>${t.buyer_note}</p>` : ''}
          </div>
        </div>
        ${t.gift_name ? html`<div class="card shadow-sm mb-4">
          <div class="card-header bg-body"><h2 class="h5 mb-0">Hadiah</h2></div>
          <div class="card-body small d-flex gap-3 align-items-start">
            ${t.gift_photo_url ? photo(t.gift_photo_url, t.gift_name) : html`<i class="fa-solid fa-gift fa-2x text-secondary"></i>`}
            <div><div class="fw-medium">${t.gift_name}</div><div class="text-secondary">${t.gift_description ?? ''}</div>
              <div class="mt-1">Sertakan hadiah ini di pesanan.</div></div>
          </div>
        </div>` : ''}
        <div class="card shadow-sm">
          <div class="card-header bg-body"><h2 class="h5 mb-0">Riwayat</h2></div>
          <div class="card-body">${timeline(t)}</div>
        </div>
      </div>
    </div>`);

  for (const button of $$('[data-action]', root)) {
    button.addEventListener('click', async () => {
      const done = await ACTIONS[button.dataset.action](t, button);
      if (done) reload();
    });
  }
}

// transactions.payment_status and payment_gateway
const PAYMENT_STATUSES = { 0: 'menunggu pembayaran', 1: 'lunas', 2: 'gagal', 3: 'kedaluwarsa', 4: 'dibatalkan' };
// A payment that came after the order was cancelled (paid_at after cancelled_at, e.g. through a payment link that
// couldn't be closed): given back to an active buyer's wallet by the backend, otherwise refunded outside the app.
function latePayment(t) {
  if (t.status !== 8 || !t.paid_at || !t.cancelled_at || Date.parse(t.paid_at) <= Date.parse(t.cancelled_at)) return '';
  return t.cancellation_refund >= t.payment_amount
    ? html`<div class="alert alert-info small py-2 mt-2 mb-0">Pembayaran masuk setelah pesanan dibatalkan, dan sudah dikembalikan ke dompet pembeli.</div>`
    : html`<div class="alert alert-warning small py-2 mt-2 mb-0">Pembayaran masuk setelah pesanan dibatalkan, dan akun pembeli tidak aktif. Kembalikan ${rupiah(t.payment_amount)} ke pembeli di luar aplikasi.</div>`;
}

const PAYMENT_GATEWAYS = { 0: 'Xendit', 1: 'Kasera Pay', 2: 'DOKU' };

const ACTIONS = {
  // the order's invoice page, in a new tab: the request needs the session's token, so the page is fetched here and
  // written into a tab opened at once (opened after the request, it would be blocked as a popup)
  async invoice(t, button) {
    const tab = window.open('', '_blank');
    const page = await runAction(button, () => api.page(`${PATH}/${t.id}/invoice`));
    if (page === undefined) {
      tab?.close();
    } else if (!tab) {
      toast('Izinkan pop-up untuk membuka invoice.', 'warning');
    } else {
      tab.document.open();
      tab.document.write(page);
      tab.document.close();
    }
    return false;
  },

  async cancel(t, button) {
    // a buyer's cancellation request, or a complained order the seller cancels after talking to the buyer
    const complained = t.sub_status === STATUS.COMPLAINED;
    const ok = await confirmDialog({
      title: complained ? 'Batalkan pesanan?' : 'Setujui pembatalan?',
      body: html`Transaksi <strong>${t.reference_number}</strong> dibatalkan dan pembayaran pembeli dikembalikan.`,
      confirmText: complained ? 'Batalkan pesanan' : 'Setujui pembatalan',
    });
    return ok && (await runAction(button, () => api.put(`${PATH}/${t.id}/cancel`), complained ? 'Pesanan dibatalkan.' : 'Pembatalan disetujui.')) !== undefined;
  },

  async process(t) {
    const items = t.items ?? [];
    const saved = await formModal({
      title: 'Proses pesanan',
      size: 'modal-lg',
      submitText: 'Proses',
      body: html`<p class="text-secondary small">Kurangi jumlah barang yang tidak bisa dipenuhi, isi 0 jika stok habis,
          dan tulis alasannya. Selisih harga dikembalikan ke pembeli.</p>
        <div class="table-responsive"><table class="table align-middle mb-0">
          <thead><tr><th>Produk</th><th class="col-qty">Jumlah</th><th>Catatan revisi</th></tr></thead>
          <tbody>${items.map((item, i) => html`<tr>
            <td><div class="fw-medium">${item.product_name}</div><div class="text-secondary small">${item.stock_unit} · dipesan ${number(item.quantity)}</div></td>
            <td><input class="form-control" type="number" name="quantity_${i}" min="0" max="${item.quantity}" step="1" required value="${item.quantity}" aria-label="Jumlah ${item.product_name}">
              <div class="invalid-feedback">0–${number(item.quantity)}</div></td>
            <td><input class="form-control" name="note_${i}" maxlength="255" aria-label="Catatan revisi ${item.product_name}" placeholder="mis. stok tinggal 1">
              <div class="invalid-feedback">Wajib diisi jika jumlah dikurangi.</div></td></tr>`)}</tbody></table></div>`,
      onOpen: (form) => {
        const check = () => items.forEach((item, i) => {
          const quantity = Number(form[`quantity_${i}`].value);
          const note = form[`note_${i}`];
          note.required = quantity < item.quantity;
          note.setCustomValidity(note.required && !note.value.trim() ? 'wajib' : '');
        });
        form.addEventListener('input', check);
        check();
      },
      onSubmit: async (form) => {
        const revision = {
          items: items.map((item, i) => ({
            id: item.id,
            quantity: Number(form[`quantity_${i}`].value),
            revision_note: form[`note_${i}`].value.trim(),
          })),
        };
        const result = await api.put(`${PATH}/${t.id}/process`, revision);
        toast('Pesanan diproses.');
        return result ?? true;
      },
    });
    return Boolean(saved);
  },

  async ship(t) {
    const saved = await formModal({
      title: 'Kirim pesanan',
      submitText: 'Kirim',
      body: html`<label class="form-label" for="deliveryActualCost">Ongkos kirim aktual (Rp)</label>
        <input class="form-control" id="deliveryActualCost" name="delivery_actual_cost" type="number" min="0" step="1" required value="${t.delivery_actual_cost}">
        <div class="form-text">Perkiraan ongkir untuk pesanan ini ${rupiah(t.delivery_estimated_cost)}.</div>`,
      onSubmit: async (form) => {
        const result = await api.put(`${PATH}/${t.id}/ship`, { delivery_actual_cost: Number(form.delivery_actual_cost.value) });
        toast('Pesanan dikirim.');
        return result ?? true;
      },
    });
    return Boolean(saved);
  },

  async complete(t, button) {
    const ok = await confirmDialog({
      title: 'Tandai selesai?',
      body: html`Pesanan <strong>${t.reference_number}</strong> sudah diterima pembeli.`,
      confirmText: 'Tandai selesai',
      variant: 'success',
    });
    return ok && (await runAction(button, () => api.put(`${PATH}/${t.id}/complete`), 'Pesanan selesai.')) !== undefined;
  },
};
