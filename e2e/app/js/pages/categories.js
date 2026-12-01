import { api } from '../api.js';
import { currentQuery, setQuery } from '../router.js';
import {
  $, confirmDialog, debounce, fileOf, formModal, formValues, html, loading, mount, onPageClick,
  pageError, pagination, photo, raw, runAction, toast,
} from '../ui.js';

const PATH = '/v1/seller/product_categories';

let defaultPhotoName;
async function defaultPhoto() {
  defaultPhotoName ??= (await api.get('/v1/seller/setting', undefined))?.product_category_default_photo;
  return defaultPhotoName;
}

export async function renderCategories(_params, query, isCurrent) {
  loading();
  const q = query.get('q') || '';
  const page = Number(query.get('page')) || 1;
  let data;
  try {
    data = await api.list(PATH, { q, page, limit: 25, sort_by: 'name' });
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderCategories(_params, currentQuery(), isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const rows = data?.rows ?? [];

  const root = mount(html`
    <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
      <h1 class="h3 mb-0">Kategori Produk</h1>
      <button class="btn btn-success" id="addCategory" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah kategori</button>
    </div>
    <div class="card shadow-sm">
      <div class="card-body">
        <div class="input-group mb-3 search-box">
          <span class="input-group-text"><i class="fa-solid fa-magnifying-glass"></i></span>
          <input class="form-control" id="search" type="search" placeholder="Cari kategori" value="${q}" aria-label="Cari kategori">
        </div>
        ${rows.length === 0
          ? html`<p class="text-secondary text-center py-4 mb-0">${q ? 'Tidak ada kategori yang cocok.' : 'Belum ada kategori.'}</p>`
          : html`<div class="table-responsive"><table class="table table-hover mb-3">
            <thead><tr><th class="col-thumb"></th><th>Nama</th><th>Deskripsi</th><th class="table-actions"></th></tr></thead>
            <tbody>${rows.map((c) => html`<tr>
              <td>${photo(c.photo, c.name)}</td>
              <td class="fw-medium">${c.name}</td>
              <td class="text-secondary small">${c.description}</td>
              <td class="table-actions">
                <button class="btn btn-sm btn-outline-secondary" data-edit="${c.id}" type="button" aria-label="Ubah ${c.name}"><i class="fa-solid fa-pen"></i></button>
                <button class="btn btn-sm btn-outline-danger" data-delete="${c.id}" type="button" aria-label="Hapus ${c.name}"><i class="fa-solid fa-trash"></i></button>
              </td></tr>`)}</tbody></table></div>`}
        <div id="pager">${pagination(data?.info)}</div>
      </div>
    </div>`);

  const reload = () => renderCategories(_params, currentQuery(), isCurrent);
  $('#search').addEventListener('input', debounce((event) => setQuery({ q: event.target.value.trim(), page: '' })));
  onPageClick($('#pager'), (n) => setQuery({ page: n }));
  $('#addCategory').addEventListener('click', async () => {
    if (await categoryForm()) reload();
  });
  root.addEventListener('click', async (event) => {
    const edit = event.target.closest('[data-edit]');
    const del = event.target.closest('[data-delete]');
    if (edit) {
      const category = rows.find((c) => c.id === edit.dataset.edit);
      if (await categoryForm(category)) reload();
    } else if (del) {
      const category = rows.find((c) => c.id === del.dataset.delete);
      const ok = await confirmDialog({
        title: 'Hapus kategori?',
        body: html`Kategori <strong>${category.name}</strong> akan dihapus.`,
        confirmText: 'Hapus',
      });
      if (ok && (await runAction(del, () => api.del(`${PATH}/${category.id}`), 'Kategori dihapus.')) !== undefined) reload();
    }
  });
}

export function categoryForm(category) {
  const editing = Boolean(category);
  return formModal({
    title: editing ? 'Ubah kategori' : 'Tambah kategori',
    body: html`
      <div class="mb-3">
        <label class="form-label" for="categoryName">Nama</label>
        <input class="form-control" id="categoryName" name="name" required maxlength="255" value="${category?.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="mb-3">
        <label class="form-label" for="categoryDescription">Deskripsi</label>
        <textarea class="form-control" id="categoryDescription" name="description" rows="3">${category?.description ?? ''}</textarea>
      </div>
      <div class="mb-1">
        <label class="form-label" for="categoryPhoto">Foto ${editing ? html`<span class="text-secondary small">(kosongkan jika tidak diganti)</span>` : ''}</label>
        <div class="d-flex align-items-center gap-3">
          ${editing ? photo(category.photo, category.name) : raw('')}
          <input class="form-control" id="categoryPhoto" name="photo" type="file" accept="image/jpeg,image/png,image/webp">
        </div>
        <div class="form-text">JPG, PNG, atau WEBP.</div>
      </div>`,
    onSubmit: async (form) => {
      // the photo is uploaded first; the category is then saved with its filename (or the current or default one)
      const file = fileOf(form);
      let photo = editing ? category.photo : await defaultPhoto();
      if (file) photo = (await api.uploadPhoto('product_categories', file)).filename;
      const body = { ...formValues(form), photo };
      const saved = editing ? await api.put(`${PATH}/${category.id}`, body) : await api.post(PATH, body);
      toast(editing ? 'Kategori diperbarui.' : 'Kategori ditambahkan.');
      return saved ?? true;
    },
  });
}

