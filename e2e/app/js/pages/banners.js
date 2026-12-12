import { api } from '../api.js';
import { html, photo, runAction } from '../ui.js';
import { crudPage } from './crud.js';

const PATH = '/v1/seller/banners';

export const renderBanners = crudPage({
  path: PATH,
  title: 'Banner',
  noun: 'Banner',
  rowName: (b) => b.name,
  columns: [
    { label: '', className: 'col-banner', cell: (b) => photo(b.photo_url, b.name, 'thumb-wide') },
    { label: 'Nama', cell: (b) => html`<span class="fw-medium">${b.name}</span>` },
    { label: 'Deskripsi', cell: (b) => html`<span class="text-secondary small">${b.description}</span>` },
    {
      label: 'Tampil',
      cell: (b) => html`<span class="badge ${b.visible ? 'text-bg-success' : 'text-bg-secondary'}">${b.visible ? 'Tampil' : 'Disembunyikan'}</span>`,
    },
  ],
  rowActions: (b) => html`<button class="btn btn-sm btn-outline-secondary" data-action="switch" data-id="${b.id}" type="button"
    aria-label="${b.visible ? 'Sembunyikan' : 'Tampilkan'} ${b.name}" title="${b.visible ? 'Sembunyikan' : 'Tampilkan'}">
    <i class="fa-solid ${b.visible ? 'fa-eye-slash' : 'fa-eye'}"></i></button>`,
  onAction: async (action, b, button) => {
    if (action !== 'switch') return false;
    const result = await runAction(button, () => api.put(`${PATH}/${b.id}/switch`), b.visible ? 'Banner disembunyikan.' : 'Banner ditampilkan.');
    return result !== undefined;
  },
  form: {
    photo: { table: 'banners', required: true, defaultKey: 'banner_default_photo' },
    body: (b) => html`
      <div class="mb-3">
        <label class="form-label" for="bannerName">Nama</label>
        <input class="form-control" id="bannerName" name="name" required maxlength="255" value="${b?.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="mb-3">
        <label class="form-label" for="bannerDescription">Deskripsi</label>
        <textarea class="form-control" id="bannerDescription" name="description" rows="2">${b?.description ?? ''}</textarea>
      </div>
      ${b ? '' : html`<div class="form-check form-switch">
        <input class="form-check-input" id="bannerVisible" name="visible" type="checkbox" role="switch" checked>
        <label class="form-check-label" for="bannerVisible">Tampilkan di aplikasi</label>
      </div>`}`,
  },
});
