// Buyers' payouts: wallet money they asked to move to their bank account. The seller transfers it, then approves it
// with the bank's reference, or rejects it with a reason (the amount goes back to the buyer's wallet).
import { api } from '../api.js';
import { dateTime, phone, rupiah } from '../format.js';
import { formModal, html, toast } from '../ui.js';
import { crudPage } from './crud.js';

const PATH = '/v1/seller/payouts';
const STATUSES = [
  { value: 0, label: 'Menunggu', badge: 'warning' },
  { value: 1, label: 'Ditransfer', badge: 'success' },
  { value: 2, label: 'Ditolak', badge: 'secondary' },
];
const statusOf = (query) => (['0', '1', '2'].includes(query.get('status')) ? Number(query.get('status')) : 0);
const statusBadge = (p) => {
  const s = STATUSES.find((x) => x.value === p.status);
  return html`<span class="badge text-bg-${s?.badge ?? 'secondary'}">${s?.label ?? p.status}</span>`;
};

export const renderPayouts = crudPage({
  path: PATH,
  title: 'Penarikan Dompet',
  noun: 'Penarikan',
  readOnly: true,
  search: false,
  listQuery: (query) => ({ status: statusOf(query) }),
  header: (query) => {
    const current = statusOf(query);
    return html`<ul class="nav nav-tabs mb-3">${STATUSES.map((s) => html`
      <li class="nav-item"><a class="nav-link ${s.value === current ? 'active' : ''}" href="#/payouts?status=${s.value}">${s.label}</a></li>`)}</ul>`;
  },
  rowName: (p) => `penarikan ${p.buyer_name} ${rupiah(p.amount)}`,
  columns: [
    { label: 'Pembeli', cell: (p) => html`<div class="fw-medium">${p.buyer_name}</div><div class="text-secondary small">${phone(p.buyer_mobile_phone)}</div>` },
    { label: 'Jumlah', className: 'amount', cell: (p) => html`<span class="fw-medium">${rupiah(p.amount)}</span>` },
    {
      label: 'Rekening tujuan',
      cell: (p) => html`<div>${p.bank_name} ${p.bank_account_number}</div><div class="text-secondary small">a.n. ${p.bank_account_holder}</div>
        ${p.note ? html`<div class="small"><i class="fa-regular fa-comment me-1"></i>${p.note}</div>` : ''}`,
    },
    {
      label: 'Status',
      cell: (p) => html`${statusBadge(p)}
        ${p.transfer_reference ? html`<div class="text-secondary small">Ref. ${p.transfer_reference}</div>` : ''}
        ${p.rejection_reason ? html`<div class="text-secondary small">${p.rejection_reason}</div>` : ''}`,
    },
    {
      label: 'Tanggal',
      cell: (p) => html`<span class="small text-secondary">${dateTime(p.created_at)}${p.reviewed_at ? html`<br>Ditinjau ${dateTime(p.reviewed_at)}` : ''}</span>`,
    },
  ],
  rowActions: (p) => (p.status === 0 ? html`
    <button class="btn btn-sm btn-success" data-action="approve" data-id="${p.id}" type="button">Sudah ditransfer</button>
    <button class="btn btn-sm btn-outline-danger" data-action="reject" data-id="${p.id}" type="button">Tolak</button>` : ''),
  onAction: async (action, p) => {
    if (action === 'approve') {
      const saved = await formModal({
        title: 'Sudah ditransfer?',
        submitText: 'Sudah ditransfer',
        body: html`
          <p>Transfer <strong>${rupiah(p.amount)}</strong> ke ${p.bank_name} <strong>${p.bank_account_number}</strong>
            a.n. ${p.bank_account_holder}, lalu isi nomor referensi dari bank.</p>
          <label class="form-label" for="transfer_reference">Nomor referensi transfer</label>
          <input class="form-control" id="transfer_reference" name="transfer_reference" required>
          <div class="invalid-feedback">Wajib diisi.</div>`,
        onSubmit: (form) => api.put(`${PATH}/${p.id}/approve`, { transfer_reference: form.elements.transfer_reference.value.trim() }),
      });
      if (saved) toast('Penarikan ditandai sudah ditransfer.');
      return Boolean(saved);
    }
    if (action === 'reject') {
      const saved = await formModal({
        title: 'Tolak penarikan?',
        submitText: 'Tolak',
        body: html`
          <p>${rupiah(p.amount)} dikembalikan ke dompet ${p.buyer_name}.</p>
          <label class="form-label" for="rejection_reason">Alasan</label>
          <textarea class="form-control" id="rejection_reason" name="rejection_reason" rows="2" required></textarea>
          <div class="invalid-feedback">Wajib diisi.</div>`,
        onSubmit: (form) => api.put(`${PATH}/${p.id}/reject`, { rejection_reason: form.elements.rejection_reason.value.trim() }),
      });
      if (saved) toast('Penarikan ditolak.');
      return Boolean(saved);
    }
    return false;
  },
});
