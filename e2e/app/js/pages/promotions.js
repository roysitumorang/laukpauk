import { date, fromDate, number, rupiah, toDateInput } from '../format.js';
import { html } from '../ui.js';
import { crudPage, numberField } from './crud.js';

export const renderPromotions = crudPage({
  path: '/v1/seller/promotions',
  title: 'Promo',
  noun: 'Promo',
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
        <div class="col-sm-6">
          <label class="form-label" for="promoStartDate">Mulai tanggal</label>
          <input class="form-control" id="promoStartDate" name="effective_start_date" type="date" required value="${toDateInput(p?.effective_start_date)}">
          <div class="invalid-feedback">Wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="promoEndDate">Sampai tanggal</label>
          <input class="form-control" id="promoEndDate" name="effective_end_date" type="date" required value="${toDateInput(p?.effective_end_date)}">
          <div class="invalid-feedback">Wajib diisi, dan tidak sebelum tanggal mulai.</div>
        </div>
        <div class="col-12">
          <label class="form-label" for="promoDescription">Deskripsi</label>
          <textarea class="form-control" id="promoDescription" name="description" rows="2">${p?.description ?? ''}</textarea>
        </div>
      </div>`,
    onOpen: (form) => {
      const check = () => {
        const { effective_start_date: sd, effective_end_date: ed } = form.elements;
        ed.setCustomValidity(sd.value && ed.value && ed.value < sd.value ? 'sebelum tanggal mulai' : '');
      };
      form.addEventListener('input', check);
      check();
    },
    values: (form, values) => ({
      ...values,
      code: values.code.toUpperCase(),
      effective_start_date: fromDate(values.effective_start_date),
      effective_end_date: fromDate(values.effective_end_date, true),
    }),
  },
});
