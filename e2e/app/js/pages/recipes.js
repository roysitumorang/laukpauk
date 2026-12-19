import { html, photo } from '../ui.js';
import { crudPage } from './crud.js';

export const renderRecipes = crudPage({
  path: '/v1/seller/recipes',
  title: 'Resep',
  noun: 'Resep',
  sortBy: 'name',
  rowName: (r) => r.name,
  columns: [
    { label: '', className: 'col-thumb', cell: (r) => photo(r.photo_url, r.name) },
    {
      label: 'Nama',
      cell: (r) => html`<a class="fw-medium link-underline-opacity-0" href="#/recipes/${r.id}">${r.name}</a>
        <div class="text-secondary small text-truncate col-desc">${r.description}</div>`,
    },
    {
      label: 'Tautan',
      cell: (r) => html`<a href="${r.instagram_link}" target="_blank" rel="noopener" aria-label="Instagram ${r.name}"><i class="fa-brands fa-instagram fa-lg"></i></a>
        <a class="ms-2" href="${r.facebook_link}" target="_blank" rel="noopener" aria-label="Facebook ${r.name}"><i class="fa-brands fa-facebook fa-lg"></i></a>`,
    },
  ],
  form: {
    photo: { table: 'recipes', required: false, defaultKey: 'recipe_default_photo' },
    body: (r) => html`
      <div class="mb-3">
        <label class="form-label" for="recipeName">Nama</label>
        <input class="form-control" id="recipeName" name="name" required maxlength="255" value="${r?.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="mb-3">
        <label class="form-label" for="recipeDescription">Deskripsi</label>
        <textarea class="form-control" id="recipeDescription" name="description" rows="3">${r?.description ?? ''}</textarea>
      </div>
      <div class="mb-3">
        <label class="form-label" for="recipeInstagram">Tautan Instagram</label>
        <input class="form-control" id="recipeInstagram" name="instagram_link" type="url" required placeholder="https://instagram.com/…" value="${r?.instagram_link ?? ''}">
        <div class="invalid-feedback">Wajib diisi dengan alamat lengkap (https://…).</div>
      </div>
      <div>
        <label class="form-label" for="recipeFacebook">Tautan Facebook</label>
        <input class="form-control" id="recipeFacebook" name="facebook_link" type="url" required placeholder="https://facebook.com/…" value="${r?.facebook_link ?? ''}">
        <div class="invalid-feedback">Wajib diisi dengan alamat lengkap (https://…).</div>
      </div>`,
  },
});
