// Points buyers have received (shopping or referral points) or spent on a transaction. Read-only: sellers don't give points by hand.
import { dateTime, number, phone } from '../format.js';
import { html } from '../ui.js';
import { crudPage } from './crud.js';

const TYPES = [
  { value: 1, label: 'Poin belanja' },
  { value: 0, label: 'Poin referal' },
  { value: 2, label: 'Dipakai belanja' },
  { value: 3, label: 'Dikembalikan (batal)' },
];

export const renderBuyerPoints = crudPage({
  path: '/v1/seller/points',
  title: 'Riwayat Poin',
  noun: 'Poin',
  readOnly: true,
  rowName: (p) => `${p.buyer_name} ${number(p.amount)} poin`,
  columns: [
    { label: 'Pembeli', cell: (p) => html`<div class="fw-medium">${p.buyer_name}</div><div class="text-secondary small">${phone(p.buyer_mobile_phone)}</div>` },
    { label: 'Jenis', cell: (p) => TYPES.find((t) => t.value === p.point_type)?.label ?? p.point_type },
    { label: 'Poin', className: 'amount', cell: (p) => html`<span class="fw-medium">${number(p.amount)}</span>` },
    {
      label: 'Keterangan',
      cell: (p) => html`${p.description}${p.transaction_reference_number ? html`<div class="text-secondary small">Transaksi ${p.transaction_reference_number}</div>` : ''}`,
    },
    { label: 'Tanggal', cell: (p) => html`<span class="small text-secondary">${dateTime(p.created_at)}</span>` },
  ],
});
