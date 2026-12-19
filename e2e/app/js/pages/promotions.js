// Promotions: codes buyers type at checkout (an order discount) and product promotions (items priced below their
// variants, shown in the app's Promo tab; their items are set on #/promotions/:id).
import { date, fromDate, number, rupiah, toDateInput } from '../format.js';
import { html } from '../ui.js';
import { crudPage, numberField } from './crud.js';

const PATH = '/v1/seller/promotions';
const isProduct = (query) => query.get('type') === 'product';
const tabs = (query) => html`<ul class="nav nav-tabs mb-3">
  <li class="nav-item"><a class="nav-link ${isProduct(query) ? '' : 'active'}" href="#/promotions">Kode promo</a></li>
  <li class="nav-item"><a class="nav-link ${isProduct(query) ? 'active' : ''}" href="#/promotions?type=product">Promo produk</a></li>
</ul>`;
const dateFields = (p) => html`
  <div class="col-sm-6">
    <label class="form-label" for="promoStartDate">Mulai tanggal</label>
    <input class="form-control" id="promoStartDate" name="effective_start_date" type="date" required value="${toDateInput(p?.effective_start_date)}">
    <div class="invalid-feedback">Wajib diisi.</div>
  </div>
  <div class="col-sm-6">
    <label class="form-label" for="promoEndDate">Sampai tanggal</label>
    <input class="form-control" id="promoEndDate" name="effective_end_date" type="date" required value="${toDateInput(p?.effective_end_date)}">
    <div class="invalid-feedback">Wajib diisi, dan tidak sebelum tanggal mulai.</div>
  </div>`;
const checkDates = (form) => {
  const check = () => {
    const { effective_start_date: sd, effective_end_date: ed } = form.elements;
    ed.setCustomValidity(sd.value && ed.value && ed.value < sd.value ? 'sebelum tanggal mulai' : '');
  };
  form.addEventListener('input', check);
  check();
};

// Product promotions: name, dates, description; "Atur produk" opens its items.
const renderProductPromotions = crudPage({
  path: PATH,
  title: 'Promo',
  noun: 'Promo produk',
  listQuery: () => ({ promotion_type: 1 }),
  header: tabs,
  rowName: (p) => p.name,
  columns: [
    { label: 'Promo', cell: (p) => html`<a class="fw-medium" href="#/promotions/${p.id}">${p.name}</a>` },
    { label: 'Berlaku', cell: (p) => html`${date(p.effective_start_date)} – ${date(p.effective_end_date)}` },
    { label: 'Deskripsi', cell: (p) => html`<span class="text-secondary small">${p.description}</span>` },
  ],
  rowActions: (p) => html`<a class="btn btn-sm btn-success" href="#/promotions/${p.id}"><i class="fa-solid fa-tags me-1"></i>Atur produk</a>`,
  form: {
    body: (p) => html`
      <div class="row g-3">
        <div class="col-12">
          <label class="form-label" for="promoName">Nama</label>
          <input class="form-control" id="promoName" name="name" required maxlength="255" value="${p?.name ?? ''}">
          <div class="invalid-feedback">Nama wajib diisi.</div>
        </div>
        ${dateFields(p)}
        <div class="col-12">
          <label class="form-label" for="promoDescription">Deskripsi</label>
          <textarea class="form-control" id="promoDescription" name="description" rows="2">${p?.description ?? ''}</textarea>
        </div>
      </div>`,
    onOpen: checkDates,
    values: (form, values) => ({
      ...values,
      promotion_type: 1,
      effective_start_date: fromDate(values.effective_start_date),
      effective_end_date: fromDate(values.effective_end_date, true),
    }),
  },
});

export function renderPromotions(params, query, isCurrent) {
  return (isProduct(query) ? renderProductPromotions : renderCodePromotions)(params, query, isCurrent);
}

const renderCodePromotions = crudPage({
  path: PATH,
  title: 'Promo',
  noun: 'Promo',
  listQuery: () => ({ promotion_type: 0 }),
  header: tabs,
  rowName: (p) => p.code ?? p.name,
  columns: [
    {
      label: 'Promo',
      cell: (p) => html`<div class="fw-medium">${p.name}</div><span class="badge text-bg-light border font-monospace">${p.code}</span>`,
    },
    { label: 'Potongan', className: 'amount', cell: (p) => rupiah(p.discount) },
    { label: 'Kuota/pembeli', className: 'amount', cell: (p) => number(p.quota_per_buyer) },
    { label: 'Berlaku', cell: (p) => html`${date(p.effective_start_date)} – ${date(p.effective_end_date)}` },
    { label: 'Deskripsi', cell: (p) => html`<span class="text-secondary small">${p.description}</span>` },
  ],
  form: {
    body: (p) => html`
      <div class="row g-3">
        <div class="col-sm-6">
          <label class="form-label" for="promoCode">Kode</label>
          <input class="form-control text-uppercase font-monospace" id="promoCode" name="code" required maxlength="50" pattern="[A-Za-z0-9\\-]+" value="${p?.code ?? ''}">
          <div class="invalid-feedback">Wajib diisi, hanya huruf, angka, dan tanda hubung.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="promoName">Nama</label>
          <input class="form-control" id="promoName" name="name" required maxlength="255" value="${p?.name ?? ''}">
          <div class="invalid-feedback">Nama wajib diisi.</div>
        </div>
        ${numberField({ name: 'discount', label: 'Potongan belanja', prefix: 'Rp', min: 1, value: p?.discount, feedback: 'Minimal Rp1.' })}
        ${numberField({ name: 'quota_per_buyer', label: 'Kuota per pembeli', min: 1, value: p?.quota_per_buyer ?? 1, feedback: 'Minimal 1.' })}
        ${dateFields(p)}
        <div class="col-12">
          <label class="form-label" for="promoDescription">Deskripsi</label>
          <textarea class="form-control" id="promoDescription" name="description" rows="2">${p?.description ?? ''}</textarea>
        </div>
      </div>`,
    onOpen: checkDates,
    values: (form, values) => ({
      ...values,
      promotion_type: 0,
      code: values.code.toUpperCase(),
      effective_start_date: fromDate(values.effective_start_date),
      effective_end_date: fromDate(values.effective_end_date, true),
    }),
  },
});
