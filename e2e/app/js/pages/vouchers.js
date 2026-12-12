import { date, fromDate, fromTime, number, rupiah, timeOfDay, toDateInput, toTimeInput } from '../format.js';
import { html, photo } from '../ui.js';
import { crudPage, numberField } from './crud.js';

export const VOUCHER_TYPES = [
  { value: 0, label: 'Ongkos kirim' },
  { value: 1, label: 'Belanja' },
];

export const TARGET_AUDIENCES = [
  { value: 0, label: 'Semua pembeli' },
  { value: 1, label: 'Pembeli baru' },
  { value: 2, label: 'Pelanggan setia' },
  { value: 3, label: 'Belanja lebih awal' },
  { value: 4, label: 'Pembeli tidak aktif' },
];

const labelOf = (list, value) => list.find((item) => item.value === value)?.label ?? value;

const options = (list, selected) => list.map((item) => html`<option value="${item.value}" ${item.value === selected ? 'selected' : ''}>${item.label}</option>`);

export const renderVouchers = crudPage({
  path: '/v1/seller/vouchers',
  title: 'Voucher',
  noun: 'Voucher',
  rowName: (v) => v.code ?? v.name,
  columns: [
    { label: '', className: 'col-thumb', cell: (v) => photo(v.photo_url, v.name) },
    {
      label: 'Voucher',
      cell: (v) => html`<div class="fw-medium">${v.name}</div><span class="badge text-bg-light border font-monospace">${v.code}</span>`,
    },
    {
      label: 'Jenis',
      cell: (v) => html`${labelOf(VOUCHER_TYPES, v.voucher_type)}<div class="text-secondary small">${labelOf(TARGET_AUDIENCES, v.target_audience)}</div>`,
    },
    {
      label: 'Potongan',
      className: 'amount',
      cell: (v) => html`${rupiah(v.discount)}<div class="text-secondary small">min. belanja ${rupiah(v.minimum_purchase)}</div>`,
    },
    { label: 'Kuota/pembeli', className: 'amount', cell: (v) => number(v.quota_per_buyer) },
    {
      label: 'Berlaku',
      cell: (v) => html`${date(v.effective_start_date)} – ${date(v.effective_end_date)}
        <div class="text-secondary small">pukul ${timeOfDay(v.effective_start_time)} – ${timeOfDay(v.effective_end_time)}</div>`,
    },
  ],
  form: {
    size: 'modal-lg',
    photo: { table: 'vouchers', required: false, defaultKey: 'voucher_default_photo' },
    body: (v) => html`
      <div class="row g-3">
        <div class="col-sm-6">
          <label class="form-label" for="voucherCode">Kode</label>
          <input class="form-control text-uppercase font-monospace" id="voucherCode" name="code" required maxlength="50" pattern="[A-Za-z0-9\\-]+" value="${v?.code ?? ''}">
          <div class="invalid-feedback">Wajib diisi, hanya huruf, angka, dan tanda hubung.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherName">Nama</label>
          <input class="form-control" id="voucherName" name="name" required maxlength="255" value="${v?.name ?? ''}">
          <div class="invalid-feedback">Nama wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherType">Potongan untuk</label>
          <select class="form-select" id="voucherType" name="voucher_type">${options(VOUCHER_TYPES, v?.voucher_type ?? 1)}</select>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherAudience">Untuk pembeli</label>
          <select class="form-select" id="voucherAudience" name="target_audience">${options(TARGET_AUDIENCES, v?.target_audience ?? 0)}</select>
        </div>
        ${numberField({ name: 'discount', label: 'Potongan', prefix: 'Rp', min: 1, value: v?.discount, feedback: 'Minimal Rp1.', col: 'col-sm-4' })}
        ${numberField({ name: 'minimum_purchase', label: 'Minimal belanja', prefix: 'Rp', min: 1, value: v?.minimum_purchase, feedback: 'Minimal Rp1.', col: 'col-sm-4' })}
        ${numberField({ name: 'quota_per_buyer', label: 'Kuota per pembeli', min: 1, value: v?.quota_per_buyer ?? 1, feedback: 'Minimal 1.', col: 'col-sm-4' })}
        <div class="col-sm-6">
          <label class="form-label" for="voucherStartDate">Mulai tanggal</label>
          <input class="form-control" id="voucherStartDate" name="effective_start_date" type="date" required value="${toDateInput(v?.effective_start_date)}">
          <div class="invalid-feedback">Wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherEndDate">Sampai tanggal</label>
          <input class="form-control" id="voucherEndDate" name="effective_end_date" type="date" required value="${toDateInput(v?.effective_end_date)}">
          <div class="invalid-feedback">Wajib diisi, dan tidak sebelum tanggal mulai.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherStartTime">Setiap hari mulai pukul</label>
          <input class="form-control" id="voucherStartTime" name="effective_start_time" type="time" required value="${v ? toTimeInput(v.effective_start_time) : '00:00'}">
          <div class="invalid-feedback">Wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="voucherEndTime">Sampai pukul</label>
          <input class="form-control" id="voucherEndTime" name="effective_end_time" type="time" required value="${v ? toTimeInput(v.effective_end_time) : '23:59'}">
          <div class="invalid-feedback">Wajib diisi, dan setelah jam mulai.</div>
        </div>
        <div class="col-12">
          <label class="form-label" for="voucherDescription">Deskripsi</label>
          <textarea class="form-control" id="voucherDescription" name="description" rows="2">${v?.description ?? ''}</textarea>
        </div>
      </div>`,
    onOpen: (form) => {
      const check = () => {
        const { effective_start_date: sd, effective_end_date: ed, effective_start_time: st, effective_end_time: et } = form.elements;
        ed.setCustomValidity(sd.value && ed.value && ed.value < sd.value ? 'sebelum tanggal mulai' : '');
        et.setCustomValidity(st.value && et.value && et.value <= st.value ? 'tidak setelah jam mulai' : '');
      };
      form.addEventListener('input', check);
      check();
    },
    values: (form, values) => ({
      ...values,
      code: values.code.toUpperCase(),
      voucher_type: Number(values.voucher_type),
      target_audience: Number(values.target_audience),
      effective_start_date: fromDate(values.effective_start_date),
      effective_end_date: fromDate(values.effective_end_date, true),
      effective_start_time: fromTime(values.effective_start_time),
      effective_end_time: fromTime(values.effective_end_time),
    }),
  },
});
