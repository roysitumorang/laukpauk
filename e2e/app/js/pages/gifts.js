import { dateTime, fromDatetimeLocal, number, rupiah, toDatetimeLocal } from '../format.js';
import { html, photo } from '../ui.js';
import { crudPage, numberField } from './crud.js';

// Hadiah (legacy gift): while "Hadiah aktif" is on in Pengaturan, a cart reaching a gift's minimal belanja within its
// dates gets the oldest such gift, which goes with the order.
export const renderGifts = crudPage({
  path: '/v1/seller/gifts',
  title: 'Hadiah',
  noun: 'Hadiah',
  rowName: (g) => g.name,
  columns: [
    { label: '', className: 'col-thumb', cell: (g) => photo(g.photo_url, g.name) },
    { label: 'Hadiah', cell: (g) => html`<div class="fw-medium">${g.name}</div><div class="text-secondary small">${g.description}</div>` },
    { label: 'Minimal belanja', className: 'amount', cell: (g) => rupiah(g.minimum_purchase) },
    { label: 'Kuota', className: 'amount', cell: (g) => number(g.quota) },
    { label: 'Berlaku', cell: (g) => html`${dateTime(g.valid_from)}<div class="text-secondary small">s.d. ${dateTime(g.valid_until)}</div>` },
  ],
  form: {
    photo: { table: 'gifts', required: false },
    body: (g) => html`
      <div class="row g-3">
        <div class="col-12">
          <label class="form-label" for="giftName">Nama</label>
          <input class="form-control" id="giftName" name="name" required maxlength="255" value="${g?.name ?? ''}">
          <div class="invalid-feedback">Nama wajib diisi.</div>
        </div>
        ${numberField({ name: 'minimum_purchase', label: 'Minimal belanja', prefix: 'Rp', min: 1, value: g?.minimum_purchase, feedback: 'Minimal Rp1.', col: 'col-sm-6' })}
        ${numberField({ name: 'quota', label: 'Kuota', min: 1, value: g?.quota ?? 1, feedback: 'Minimal 1.', col: 'col-sm-6' })}
        <div class="col-sm-6">
          <label class="form-label" for="giftValidFrom">Berlaku mulai</label>
          <input class="form-control" id="giftValidFrom" name="valid_from" type="datetime-local" required value="${toDatetimeLocal(g?.valid_from)}">
          <div class="invalid-feedback">Wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="giftValidUntil">Berlaku sampai</label>
          <input class="form-control" id="giftValidUntil" name="valid_until" type="datetime-local" required value="${toDatetimeLocal(g?.valid_until)}">
          <div class="invalid-feedback">Wajib diisi, dan setelah waktu mulai.</div>
        </div>
        <div class="col-12">
          <label class="form-label" for="giftDescription">Deskripsi</label>
          <textarea class="form-control" id="giftDescription" name="description" rows="2" required>${g?.description ?? ''}</textarea>
          <div class="invalid-feedback">Deskripsi wajib diisi.</div>
        </div>
      </div>`,
    onOpen: (form) => {
      const check = () => {
        const { valid_from: from, valid_until: until } = form.elements;
        until.setCustomValidity(from.value && until.value && until.value <= from.value ? 'tidak setelah waktu mulai' : '');
      };
      form.addEventListener('input', check);
      check();
    },
    values: (form, values) => ({
      ...values,
      valid_from: fromDatetimeLocal(values.valid_from),
      valid_until: fromDatetimeLocal(values.valid_until),
    }),
  },
});
