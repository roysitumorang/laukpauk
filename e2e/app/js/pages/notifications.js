// Push notifications from sellers to buyers: written as drafts (with an optional photo), then sent.
import { api } from '../api.js';
import { dateTime, phone } from '../format.js';
import { html, photo, runAction, confirmDialog } from '../ui.js';
import { buyerPickerField, buyerLabel, wireBuyerPicker } from './buyer-picker.js';
import { crudPage } from './crud.js';

const PATH = '/v1/seller/notifications';

const status = (n) => {
  if (!n.queued_at) return html`<span class="badge text-bg-secondary">Draf</span>`;
  if (n.sent_at) return html`<span class="badge text-bg-success">Terkirim</span><div class="text-secondary small">${dateTime(n.sent_at)}</div>`;
  return html`<span class="badge text-bg-info">Dikirim</span><div class="text-secondary small">${dateTime(n.queued_at)}</div>`;
};

export const renderNotifications = crudPage({
  path: PATH,
  listPath: `${PATH}/outbox`,
  listQuery: (query) => ({ status: query.get('status') === 'queued' ? 'queued' : 'draft' }),
  header: (query) => {
    const queued = query.get('status') === 'queued';
    return html`<ul class="nav nav-tabs mb-3">
      <li class="nav-item"><a class="nav-link ${queued ? '' : 'active'}" href="#/notifications">Draf</a></li>
      <li class="nav-item"><a class="nav-link ${queued ? 'active' : ''}" href="#/notifications?status=queued">Sudah dikirim</a></li>
    </ul>`;
  },
  title: 'Notifikasi',
  noun: 'Notifikasi',
  addLabel: 'Tulis notifikasi',
  rowName: (n) => n.subject,
  editable: (n) => !n.queued_at,
  columns: [
    { label: '', className: 'col-thumb', cell: (n) => (n.photo_url ? photo(n.photo_url, n.subject) : '') },
    { label: 'Pesan', cell: (n) => html`<div class="fw-medium">${n.subject}</div><div class="text-secondary small">${n.body}</div>` },
    { label: 'Untuk', cell: (n) => (n.recipient ? html`${n.recipient.name}<div class="text-secondary small">${phone(n.recipient.mobile_phone)}</div>` : '–') },
    { label: 'Status', cell: status },
  ],
  rowActions: (n) => (n.queued_at ? '' : html`<button class="btn btn-sm btn-outline-success" data-action="send" data-id="${n.id}" type="button" aria-label="Kirim ${n.subject}">
    <i class="fa-solid fa-paper-plane"></i></button>`),
  onAction: async (action, n, button) => {
    if (action !== 'send') return false;
    const ok = await confirmDialog({
      title: 'Kirim notifikasi?',
      body: html`<strong>${n.subject}</strong> dikirim ke ${n.recipient?.name ?? 'pembeli'}. Setelah dikirim, notifikasi tidak bisa diubah.`,
      confirmText: 'Kirim',
      variant: 'success',
    });
    return ok && (await runAction(button, () => api.put(`${PATH}/${n.id}/send`), 'Notifikasi dikirim.')) !== undefined;
  },
  form: {
    photo: { table: 'notifications', required: false },
    body: (n) => html`<div class="row g-3">
      ${buyerPickerField({ label: 'Kepada', selected: n?.recipient })}
      <div class="col-12">
        <label class="form-label" for="notifSubject">Judul</label>
        <input class="form-control" id="notifSubject" name="subject" required maxlength="255" value="${n?.subject ?? ''}">
        <div class="invalid-feedback">Judul wajib diisi.</div>
      </div>
      <div class="col-12">
        <label class="form-label" for="notifBody">Isi</label>
        <textarea class="form-control" id="notifBody" name="body" rows="3">${n?.body ?? ''}</textarea>
      </div>
    </div>`,
    onOpen: (form) => wireBuyerPicker(form),
  },
});

export { buyerLabel };
