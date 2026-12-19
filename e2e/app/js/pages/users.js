// Sellers and buyers. Any seller can see both and deactivate buyers; owners also add, edit and deactivate sellers.
import { api, ApiError } from '../api.js';
import { encodePassword, getSession } from '../auth.js';
import { startPush, stopPush } from '../push.js';
import { dateTime, number, phone } from '../format.js';
import { currentQuery, setQuery } from '../router.js';
import {
  $, confirmDialog, debounce, formModal, formValues, html, loading, mount, onPageClick, pageError, pagination, photo,
  raw, runAction, toast,
} from '../ui.js';

const PATH = '/v1/seller/users';

const STATUS = {
  active: { label: 'Aktif', badge: 'text-bg-success' },
  locked: { label: 'Terkunci', badge: 'text-bg-warning' },
  deactivated: { label: 'Nonaktif', badge: 'text-bg-secondary' },
  // a buyer who deleted their account: anonymized, kept for its orders; nothing to manage
  deleted: { label: 'Dihapus', badge: 'text-bg-dark' },
};

const isOwner = () => getSession()?.user?.user_level === 'owner';
// a locked account keeps status active, with locked_at set until it is unlocked
const statusOf = (u) => (u.status === 'active' && u.locked_at ? 'locked' : u.status);

export async function renderUsers(params, query, isCurrent) {
  loading();
  const role = query.get('role') === 'seller' ? 'seller' : 'buyer';
  const q = query.get('q') || '';
  const status = query.get('status') || '';
  const page = Number(query.get('page')) || 1;
  let data;
  try {
    data = await api.list(PATH, { role, q, status, page, limit: 25, sort_by: 'name' });
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderUsers(params, currentQuery(), isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const rows = data?.rows ?? [];
  const owner = isOwner();
  const me = getSession()?.user?.id;
  const sellers = role === 'seller';
  const canManage = (u) => (u.role === 'buyer' || owner) && u.id !== me && u.status !== 'deleted';

  const root = mount(html`
    <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
      <h1 class="h3 mb-0">Pengguna</h1>
      ${sellers && owner ? html`<button class="btn btn-success" id="addSeller" type="button"><i class="fa-solid fa-user-plus me-1"></i>Tambah penjual</button>` : ''}
    </div>
    <ul class="nav nav-tabs mb-3">
      <li class="nav-item"><a class="nav-link ${sellers ? '' : 'active'}" href="#/users?role=buyer">Pembeli</a></li>
      <li class="nav-item"><a class="nav-link ${sellers ? 'active' : ''}" href="#/users?role=seller">Penjual</a></li>
    </ul>
    <div class="card shadow-sm"><div class="card-body">
      <div class="d-flex flex-wrap gap-2 mb-3">
        <div class="input-group search-box">
          <span class="input-group-text"><i class="fa-solid fa-magnifying-glass"></i></span>
          <input class="form-control" id="search" type="search" placeholder="Cari nama, username, atau HP" value="${q}" aria-label="Cari pengguna">
        </div>
        <select class="form-select w-auto" id="statusFilter" aria-label="Status">
          <option value="">Semua status</option>
          ${Object.entries(STATUS).map(([value, s]) => html`<option value="${value}" ${value === status ? 'selected' : ''}>${s.label}</option>`)}
        </select>
      </div>
      ${rows.length === 0
        ? html`<p class="text-secondary text-center py-4 mb-0">${q || status ? 'Tidak ada pengguna yang cocok.' : `Belum ada ${sellers ? 'penjual' : 'pembeli'}.`}</p>`
        : html`<div class="table-responsive"><table class="table table-hover align-middle mb-3">
          <thead><tr>
            <th class="col-thumb"></th><th>Nama</th><th>Kontak</th>
            ${sellers ? html`<th>Level</th>` : html`<th class="amount">Poin</th><th class="amount">Dompet</th>`}
            <th>Status</th><th>Terakhir masuk</th><th class="table-actions"></th>
          </tr></thead>
          <tbody>${rows.map((u) => html`<tr>
            <td class="col-thumb">${photo(u.photo_url, u.name)}</td>
            <td><div class="fw-medium">${u.name}${u.id === me ? html` <span class="badge text-bg-light border">Anda</span>` : ''}</div>
              <div class="text-secondary small">${u.username ? `@${u.username}` : ''}</div></td>
            <td><div>${phone(u.mobile_phone)}${u.mobile_phone_confirmed_at || u.status === 'deleted' ? '' : html` <span class="badge text-bg-warning">Belum dikonfirmasi</span>`}</div></td>
            ${sellers
              ? html`<td>${u.user_level === 'owner' ? 'Pemilik' : 'Staf'}</td>`
              : html`<td class="amount">${number(u.points ?? 0)}</td><td class="amount">${number(u.wallet ?? 0)}</td>`}
            <td><span class="badge ${STATUS[statusOf(u)]?.badge ?? 'text-bg-light'}">${STATUS[statusOf(u)]?.label ?? u.status}</span></td>
            <td class="small text-secondary">${u.last_sign_in_at ? dateTime(u.last_sign_in_at) : '–'}</td>
            <td class="table-actions text-nowrap">
              ${sellers && owner ? html`
                <button class="btn btn-sm btn-outline-secondary" data-action="edit" data-id="${u.id}" type="button" aria-label="Ubah ${u.name}"><i class="fa-solid fa-pen"></i></button>
                <button class="btn btn-sm btn-outline-secondary" data-action="password" data-id="${u.id}" type="button" aria-label="Ganti kata sandi ${u.name}"><i class="fa-solid fa-key"></i></button>` : ''}
              ${canManage(u) && statusOf(u) === 'locked'
                ? html`<button class="btn btn-sm btn-outline-warning" data-action="unlock" data-id="${u.id}" type="button" aria-label="Buka kunci ${u.name}"><i class="fa-solid fa-lock-open"></i></button>` : ''}
              ${canManage(u) ? (u.status === 'active'
                ? html`<button class="btn btn-sm btn-outline-danger" data-action="deactivate" data-id="${u.id}" type="button" aria-label="Nonaktifkan ${u.name}"><i class="fa-solid fa-user-slash"></i></button>`
                : html`<button class="btn btn-sm btn-outline-success" data-action="activate" data-id="${u.id}" type="button" aria-label="Aktifkan ${u.name}"><i class="fa-solid fa-user-check"></i></button>`) : ''}
            </td></tr>`)}</tbody></table></div>`}
      <div id="pager">${pagination(data?.info)}</div>
    </div></div>`);

  const reload = () => renderUsers(params, currentQuery(), isCurrent);
  $('#search').addEventListener('input', debounce((event) => setQuery({ q: event.target.value.trim(), page: '' })));
  $('#statusFilter').addEventListener('change', (event) => setQuery({ status: event.target.value, page: '' }));
  onPageClick($('#pager'), (n) => setQuery({ page: n }));
  $('#addSeller')?.addEventListener('click', async () => {
    if (await sellerForm()) reload();
  });
  root.addEventListener('click', async (event) => {
    const button = event.target.closest('[data-action]');
    const user = button && rows.find((u) => u.id === button.dataset.id);
    if (!user) return;
    let changed;
    switch (button.dataset.action) {
      case 'edit': changed = await sellerForm(user); break;
      case 'password': changed = await passwordForm(user); break;
      case 'deactivate': changed = await deactivateForm(user); break;
      case 'activate':
        if (await confirmDialog({ title: 'Aktifkan pengguna?', body: html`<strong>${user.name}</strong> bisa masuk lagi.`, confirmText: 'Aktifkan', variant: 'success' })) {
          changed = (await runAction(button, () => api.put(`${PATH}/${user.id}/activate`), 'Pengguna diaktifkan.')) !== undefined;
        }
        break;
      case 'unlock':
        if (await confirmDialog({ title: 'Buka kunci akun?', body: html`<strong>${user.name}</strong> bisa masuk lagi tanpa menunggu kuncinya berakhir.`, confirmText: 'Buka kunci', variant: 'warning' })) {
          changed = (await runAction(button, () => api.put(`${PATH}/${user.id}/activate`), 'Kunci akun dibuka.')) !== undefined;
        }
        break;
      default:
    }
    if (changed) reload();
  });
}

function passwordFields(required, label = required ? 'Kata sandi' : 'Kata sandi baru') {
  return html`<div class="col-sm-6">
      <label class="form-label" for="userPassword">${label}</label>
      <input class="form-control" id="userPassword" name="password" type="password" minlength="8" autocomplete="new-password" ${required ? 'required' : ''}>
      <div class="invalid-feedback">Minimal 8 karakter.</div>
      ${required ? '' : html`<div class="form-text">Kosongkan jika tidak diganti.</div>`}
    </div>
    <div class="col-sm-6">
      <label class="form-label" for="userPassword2">Ulangi kata sandi</label>
      <input class="form-control" id="userPassword2" name="password_again" type="password" autocomplete="new-password" ${required ? 'required' : ''}>
      <div class="invalid-feedback">Kata sandi tidak sama.</div>
    </div>`;
}

function checkPasswordsMatch(form) {
  const check = () => form.password_again.setCustomValidity(form.password.value !== form.password_again.value ? 'beda' : '');
  form.addEventListener('input', check);
  check();
}

function sellerForm(user) {
  const editing = Boolean(user);
  return formModal({
    title: editing ? 'Ubah penjual' : 'Tambah penjual',
    size: 'modal-lg',
    body: html`<div class="row g-3">
      <div class="col-sm-6">
        <label class="form-label" for="userName">Nama</label>
        <input class="form-control" id="userName" name="name" required value="${user?.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="userUsername">Username</label>
        <input class="form-control" id="userUsername" name="username" required pattern="[^\\s@]+" autocapitalize="none" value="${user?.username ?? ''}">
        <div class="invalid-feedback">Wajib diisi, tanpa spasi atau @.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="userPhone">Nomor HP</label>
        <input class="form-control" id="userPhone" name="mobile_phone" type="tel" required value="${user?.mobile_phone ?? ''}">
        <div class="invalid-feedback">Nomor HP wajib diisi.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="userLevel">Level</label>
        <select class="form-select" id="userLevel" name="user_level" ${user?.id === getSession()?.user?.id ? 'disabled' : ''}>
          <option value="staff" ${user?.user_level !== 'owner' ? 'selected' : ''}>Staf</option>
          <option value="owner" ${user?.user_level === 'owner' ? 'selected' : ''}>Pemilik – bisa mengelola akun penjual</option>
        </select>
        ${user?.id === getSession()?.user?.id ? html`<div class="form-text">Anda tidak bisa mengubah level akun Anda sendiri.</div>` : ''}
      </div>
      ${passwordFields(!editing)}
      <div class="col-12">
        <label class="form-label" for="userPhoto">Foto ${editing ? html`<span class="text-secondary small">(kosongkan jika tidak diganti)</span>` : ''}</label>
        ${editing ? html`<div class="mb-2">${photo(user.photo_url, user.name, 'thumb-lg')}</div>` : raw('')}
        <input class="form-control" id="userPhoto" type="file" accept="image/jpeg,image/png,image/webp">
        <div class="form-text">JPG, PNG, atau WEBP, maksimal 4 MB.</div>
      </div>
    </div>`,
    onOpen: checkPasswordsMatch,
    onSubmit: async (form) => {
      const { password, password_again: _again, ...values } = formValues(form);
      if (form.user_level.disabled) values.user_level = user.user_level;
      if (password) values.password = encodePassword(password);
      const file = form.querySelector('#userPhoto').files[0] ?? null;
      values.photo = await api.photoFor('users', file, {
        current: editing ? user.photo : undefined,
        defaultKey: 'seller_default_photo',
      });
      const saved = editing ? await api.put(`${PATH}/${user.id}`, values) : await api.post(PATH, values);
      toast(editing ? 'Penjual diperbarui.' : 'Penjual ditambahkan.');
      return saved ?? true;
    },
  });
}

function passwordForm(user) {
  return formModal({
    title: 'Ganti kata sandi',
    body: html`<p class="mb-3">Untuk <strong>${user.name}</strong>.</p><div class="row g-3">${passwordFields(true, 'Kata sandi baru')}</div>`,
    onOpen: checkPasswordsMatch,
    onSubmit: async (form) => {
      const saved = await api.put(`${PATH}/${user.id}/password`, { new_password: encodePassword(form.password.value) });
      toast('Kata sandi diganti.');
      return saved ?? true;
    },
  });
}

// The signed-in seller's own name, username and photo (PUT /v1/seller/users/me): staff can edit theirs too. Resolves
// to the saved user, or undefined when cancelled.
export function ownProfileForm() {
  const user = getSession()?.user ?? {};
  return formModal({
    title: 'Profil Anda',
    body: html`<div class="row g-3">
      <div class="col-sm-6">
        <label class="form-label" for="profileName">Nama</label>
        <input class="form-control" id="profileName" name="name" required value="${user.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="profileUsername">Username</label>
        <input class="form-control" id="profileUsername" name="username" required pattern="[^\\s@]+" autocapitalize="none" value="${user.username ?? ''}">
        <div class="invalid-feedback">Wajib diisi, tanpa spasi atau @.</div>
      </div>
      <div class="col-12">
        <label class="form-label" for="profilePhoto">Foto <span class="text-secondary small">(kosongkan jika tidak diganti)</span></label>
        <div class="mb-2">${photo(user.photo_url, user.name, 'thumb-lg')}</div>
        <input class="form-control" id="profilePhoto" type="file" accept="image/jpeg,image/png,image/webp">
        <div class="form-text">JPG, PNG, atau WEBP, maksimal 4 MB.</div>
      </div>
    </div>`,
    onSubmit: async (form) => {
      const file = form.querySelector('#profilePhoto').files[0] ?? null;
      try {
        return await api.put(`${PATH}/me`, {
          name: form.name.value.trim(),
          username: form.username.value.trim(),
          photo: await api.photoFor('users', file, { current: user.photo }),
        });
      } catch (error) {
        if (error instanceof ApiError && error.message === 'username: already exists') {
          form.username.select();
          throw new ApiError(error.status, 'Username sudah dipakai.');
        }
        throw error;
      }
    },
  });
}

export function ownPasswordForm() {
  return formModal({
    title: 'Ganti kata sandi Anda',
    body: html`<div class="row g-3">
      <div class="col-12">
        <label class="form-label" for="currentPassword">Kata sandi sekarang</label>
        <input class="form-control" id="currentPassword" name="current_password" type="password" autocomplete="current-password" required>
        <div class="invalid-feedback">Kata sandi sekarang wajib diisi.</div>
      </div>
      ${passwordFields(true, 'Kata sandi baru')}
    </div>`,
    onOpen: checkPasswordsMatch,
    onSubmit: async (form) => {
      // a changed password deletes every JWT of the seller, so the push target goes while this one still works
      await stopPush();
      try {
        await api.put(`${PATH}/password`, {
          current_password: encodePassword(form.current_password.value),
          new_password: encodePassword(form.password.value),
        });
      } catch (error) {
        startPush();
        if (error instanceof ApiError && error.message === 'current_password: invalid') {
          form.current_password.select();
          throw new ApiError(error.status, 'Kata sandi sekarang salah.');
        }
        if (error instanceof ApiError && error.message === 'new_password: current password reuse prohibited') {
          form.password.select();
          throw new ApiError(error.status, 'Kata sandi baru harus berbeda dari kata sandi sekarang.');
        }
        throw error;
      }
      return true;
    },
  });
}

function deactivateForm(user) {
  return formModal({
    title: 'Nonaktifkan pengguna?',
    submitText: 'Nonaktifkan',
    body: html`<p><strong>${user.name}</strong> tidak bisa masuk lagi, dan sesi yang sedang berjalan langsung berakhir.</p>
      ${user.role === 'buyer' ? html`<p class="small text-secondary">Pesanan yang belum dibayar dibatalkan. Pesanan yang sudah dibayar tapi belum dikirim harus dibatalkan (dana dikembalikan) atau dikirim dulu.</p>` : ''}
      <label class="form-label" for="deactivationReason">Alasan</label>
      <textarea class="form-control" id="deactivationReason" name="reason" rows="2" required></textarea>
      <div class="invalid-feedback">Alasan wajib diisi.</div>`,
    onSubmit: async (form) => {
      let saved;
      try {
        saved = await api.put(`${PATH}/${user.id}/deactivate`, { reason: form.reason.value });
      } catch (error) {
        // a buyer's paid orders not shipped yet are settled first
        if (error.status === 409 && Array.isArray(error.data) && error.data.length) {
          throw new ApiError(409, `Selesaikan dulu pesanan yang sudah dibayar tapi belum dikirim (batalkan dengan pengembalian dana, atau kirim): ${error.data.map((t) => t.reference_number).join(', ')}.`);
        }
        throw error;
      }
      toast('Pengguna dinonaktifkan.');
      return saved ?? true;
    },
  });
}
