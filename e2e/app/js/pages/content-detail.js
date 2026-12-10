// A home or search screen section's items: products (once each; out-of-stock ones are hidden in the app), or banner
// pictures, each opening one of what the section links to (or nothing in particular).
import { api } from '../api.js';
import {
  $, confirmDialog, fileOf, formModal, html, loading, mount, pageError, photo, runAction, toast,
} from '../ui.js';
import { CONTENT_LINKS, CONTENT_TYPES, SCREENS } from './contents.js';

const PATH = '/v1/seller/contents';

// What a banners section's link can open: where to list them and how each is named.
const TARGETS = {
  products: { path: '/v1/seller/products', query: { sort_by: 'name' }, name: (r) => r.name },
  recipes: { path: '/v1/seller/recipes', query: {}, name: (r) => r.name },
  promotions: { path: '/v1/seller/promotions', query: { promotion_type: 1 }, name: (r) => r.name },
  vouchers: { path: '/v1/seller/vouchers', query: {}, name: (r) => (r.code ? `${r.name} (${r.code})` : r.name) },
};

async function loadAll(path, query = {}) {
  const all = [];
  for (let page = 1; ; page++) {
    const data = await api.list(path, { ...query, page, limit: 100 });
    all.push(...(data?.rows ?? []));
    if (!data?.info || page >= data.info.pages) return all;
  }
}

export async function renderContentDetail(params, query, isCurrent) {
  loading();
  let content;
  let targets = [];
  try {
    content = await api.get(`${PATH}/${encodeURIComponent(params.id)}`);
    const target = TARGETS[content?.link];
    if (target) targets = await loadAll(target.path, target.query).catch(() => []);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderContentDetail(params, query, isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const items = content.items ?? [];
  const banners = content.content_type === 1;
  const targetName = (id) => {
    const t = targets.find((r) => r.id === id);
    return t ? TARGETS[content.link].name(t) : '';
  };

  const root = mount(html`
    <a class="btn btn-link px-0 mb-2" href="#/contents${content.screen ? `?screen=${content.screen}` : ''}"><i class="fa-solid fa-arrow-left me-1"></i>Konten ${SCREENS[content.screen]}</a>
    <div class="card shadow-sm mb-3"><div class="card-body">
      <h1 class="h3 mb-1">${content.title}</h1>
      <div class="text-secondary">${SCREENS[content.screen]} · urutan ${content.position} · ${CONTENT_TYPES[content.content_type]}${banners ? ` membuka ${CONTENT_LINKS[content.link] ?? content.link}` : ''}
        · <span class="badge ${content.visible ? 'text-bg-success' : 'text-bg-secondary'}">${content.visible ? 'Tampil' : 'Disembunyikan'}</span></div>
    </div></div>
    <div class="card shadow-sm"><div class="card-body">
      <div class="d-flex justify-content-between align-items-center mb-3">
        <h2 class="h5 mb-0">${banners ? 'Gambar' : 'Produk'}</h2>
        <button class="btn btn-sm btn-success" id="addItem" type="button"><i class="fa-solid fa-plus me-1"></i>${banners ? 'Tambah gambar' : 'Tambah produk'}</button>
      </div>
      ${items.length === 0 ? html`<p class="text-secondary mb-0">Belum ada isi di bagian ini.</p>` : html`<div class="table-responsive"><table class="table align-middle mb-0" id="contentItems">
        <tbody>${items.map((it) => html`<tr>
          <td class="${banners ? 'col-banner' : 'col-thumb'}">${banners ? photo(it.photo, it.caption, 'thumb-wide') : photo(it.product?.photo, it.product?.name)}</td>
          <td>${banners
            ? html`<div class="fw-medium">${it.caption || '–'}</div><div class="text-secondary small">${it.link_id ? `membuka ${targetName(it.link_id) || 'yang sudah dihapus'}` : 'tidak membuka apa pun'}</div>`
            : html`<div class="fw-medium">${it.product?.name ?? 'Produk dihapus'}</div><div class="text-secondary small">${it.product && !it.product.ready_stock ? 'stok habis · ' : ''}${it.caption}</div>`}</td>
          <td class="table-actions text-nowrap">
            <button class="btn btn-sm btn-outline-secondary" data-edit="${it.id}" type="button" aria-label="Ubah ${it.product?.name ?? it.caption}"><i class="fa-solid fa-pen"></i></button>
            <button class="btn btn-sm btn-outline-danger" data-delete="${it.id}" type="button" aria-label="Hapus ${it.product?.name ?? it.caption}"><i class="fa-solid fa-trash"></i></button>
          </td></tr>`)}</tbody></table></div>`}
    </div></div>`);

  const reload = () => renderContentDetail(params, query, isCurrent);
  const form = (item) => (banners ? bannerForm(content, targets, item) : productForm(content, item));
  $('#addItem').addEventListener('click', async () => { if (await form()) reload(); });
  root.addEventListener('click', async (event) => {
    const b = event.target.closest('[data-edit],[data-delete]');
    if (!b) return;
    const item = items.find((it) => it.id === (b.dataset.edit || b.dataset.delete));
    if (!item) return;
    let changed;
    if (b.dataset.edit) changed = await form(item);
    else if (await confirmDialog({ title: 'Hapus dari bagian ini?', body: html`<strong>${item.product?.name ?? item.caption}</strong> dikeluarkan dari ${content.title}.`, confirmText: 'Hapus' })) {
      changed = (await runAction(b, () => api.del(`${PATH}/${content.id}/items/${item.id}`), 'Dikeluarkan dari bagian ini.')) !== undefined;
    }
    if (changed) reload();
  });
}

const captionField = (item, label = 'Keterangan') => html`<div class="col-12">
  <label class="form-label" for="itemCaption">${label}</label>
  <input class="form-control" id="itemCaption" name="caption" maxlength="255" value="${item?.caption ?? ''}">
</div>`;

async function save(content, item, body) {
  const saved = item
    ? await api.put(`${PATH}/${content.id}/items/${item.id}`, body)
    : await api.post(`${PATH}/${content.id}/items`, body);
  toast(item ? 'Isi diperbarui.' : 'Ditambahkan ke bagian ini.');
  return saved ?? true;
}

function productForm(content, item) {
  return formModal({
    title: item ? 'Ubah produk' : 'Tambah produk',
    body: html`<div class="row g-3">
      <div class="col-12">
        <label class="form-label" for="itemProduct">Produk</label>
        <select class="form-select" id="itemProduct" name="product_id" required><option value="">Memuat produk…</option></select>
        <div class="invalid-feedback">Pilih produk.</div>
      </div>
      ${captionField(item)}
    </div>`,
    onOpen: async (f) => {
      const select = f.querySelector('#itemProduct');
      try {
        const products = await loadAll('/v1/seller/products', { sort_by: 'name' });
        select.innerHTML = html`<option value="">Pilih produk</option>${products.map((p) => html`<option value="${p.id}" ${p.id === item?.product_id ? 'selected' : ''}>${p.name}${p.ready_stock ? '' : ' (stok habis)'}</option>`)}`.toString();
      } catch {
        select.innerHTML = '<option value="">Gagal memuat produk</option>';
      }
    },
    onSubmit: (f) => save(content, item, { product_id: f.product_id.value, caption: f.caption.value.trim() }),
  });
}

function bannerForm(content, targets, item) {
  const name = TARGETS[content.link]?.name ?? ((r) => r.name);
  return formModal({
    title: item ? 'Ubah gambar' : 'Tambah gambar',
    body: html`<div class="row g-3">
      <div class="col-12">
        <label class="form-label" for="itemPhoto">Gambar ${item ? html`<span class="text-secondary small">(kosongkan jika tidak diganti)</span>` : ''}</label>
        ${item ? html`<div class="mb-2">${photo(item.photo, item.caption, 'thumb-wide')}</div>` : ''}
        <input class="form-control" id="itemPhoto" name="photo" type="file" accept="image/jpeg,image/png,image/webp" ${item ? '' : 'required'}>
        <div class="invalid-feedback">Gambar wajib dipilih.</div>
        <div class="form-text">JPG, PNG, atau WEBP, maksimal 4 MB.</div>
      </div>
      <div class="col-12">
        <label class="form-label" for="itemLink">Membuka ${CONTENT_LINKS[content.link] ?? ''}</label>
        <select class="form-select" id="itemLink" name="link_id">
          <option value="">Tidak membuka apa pun</option>
          ${targets.map((t) => html`<option value="${t.id}" ${t.id === item?.link_id ? 'selected' : ''}>${name(t)}</option>`)}
        </select>
      </div>
      ${captionField(item)}
    </div>`,
    onSubmit: async (f) => {
      const current = item?.photo ? decodeURIComponent(item.photo.split('/').pop()) : undefined;
      const filename = await api.photoFor('content_items', fileOf(f), { current });
      return save(content, item, { photo: filename, link_id: f.link_id.value || null, caption: f.caption.value.trim() });
    },
  });
}
