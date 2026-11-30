// The ledger of points given to buyers by hand (referral or reward points).
import { dateTime, number } from '../format.js';
import { html } from '../ui.js';
import { crudPage, numberField } from './crud.js';
import { buyerPickerField, wireBuyerPicker } from './buyer-picker.js';

const TYPES = [
  { value: 1, label: 'Poin belanja' },
  { value: 0, label: 'Poin referal' },
];

export const renderBuyerPoints = crudPage({
  path: '/v1/seller/points',
  title: 'Riwayat Poin',
  noun: 'Poin',
  addLabel: 'Beri poin',
  rowName: (p) => `${p.buyer_name} ${number(p.amount)} poin`,
  columns: [
    { label: 'Pembeli', cell: (p) => html`<div class="fw-medium">${p.buyer_name}</div><div class="text-secondary small">${p.buyer_mobile_phone}</div>` },
    { label: 'Jenis', cell: (p) => TYPES.find((t) => t.value === p.point_type)?.label ?? p.point_type },
    { label: 'Poin', className: 'amount', cell: (p) => html`<span class="fw-medium">${number(p.amount)}</span>` },
    {
      label: 'Keterangan',
      cell: (p) => html`${p.description}${p.transaction_reference_number ? html`<div class="text-secondary small">Transaksi ${p.transaction_reference_number}</div>` : ''}`,
    },
    { label: 'Tanggal', cell: (p) => html`<span class="small text-secondary">${dateTime(p.created_at)}</span>` },
  ],
  form: {
    body: (p) => html`<div class="row g-3">
      ${buyerPickerField({ selected: p ? { id: p.user_id, name: p.buyer_name, username: p.buyer_username, mobile_phone: p.buyer_mobile_phone } : null })}
      <div class="col-sm-6">
        <label class="form-label" for="pointType">Jenis</label>
        <select class="form-select" id="pointType" name="point_type">
          ${TYPES.map((t) => html`<option value="${t.value}" ${t.value === (p?.point_type ?? 1) ? 'selected' : ''}>${t.label}</option>`)}
        </select>
      </div>
      ${numberField({ name: 'amount', label: 'Jumlah poin', min: 1, value: p?.amount, feedback: 'Minimal 1 poin.' })}
      <div class="col-12">
        <label class="form-label" for="pointDescription">Keterangan</label>
        <input class="form-control" id="pointDescription" name="description" required value="${p?.description ?? ''}">
        <div class="invalid-feedback">Keterangan wajib diisi.</div>
      </div>
    </div>`,
    onOpen: (form) => wireBuyerPicker(form),
    values: (form, values) => ({ ...values, point_type: Number(values.point_type) }),
  },
});
