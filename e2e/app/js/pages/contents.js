// Home and search screen sections (legacy Konten): products sections list products, banners sections list pictures
// that open what the section links to. The items are set on #/contents/:id.
import { html } from '../ui.js';
import { crudPage, numberField } from './crud.js';

const PATH = '/v1/seller/contents';
export const SCREENS = { 0: 'Beranda', 1: 'Pencarian' };
export const CONTENT_TYPES = { 0: 'Produk', 1: 'Banner' };
export const CONTENT_LINKS = { products: 'Produk', recipes: 'Resep', promotions: 'Promo produk', vouchers: 'Voucher' };

const screenOf = (query) => (query.get('screen') === '1' ? 1 : 0);
const tabs = (query) => html`<ul class="nav nav-tabs mb-3">
  ${Object.entries(SCREENS).map(([value, label]) => html`<li class="nav-item">
    <a class="nav-link ${Number(value) === screenOf(query) ? 'active' : ''}" href="#/contents${value === '0' ? '' : `?screen=${value}`}">${label}</a></li>`)}
</ul>`;
const options = (map, selected) => Object.entries(map).map(([value, label]) => html`<option value="${value}" ${String(selected) === value ? 'selected' : ''}>${label}</option>`);

let screen = 0;

const page = crudPage({
  path: PATH,
  title: 'Konten aplikasi',
  noun: 'Bagian',
  listQuery: (query) => ({ screen: screenOf(query) }),
  header: tabs,
  rowName: (c) => c.title,
  columns: [
    { label: 'Urutan', className: 'amount', cell: (c) => c.position },
    { label: 'Judul', cell: (c) => html`<a class="fw-medium" href="#/contents/${c.id}">${c.title}</a>` },
    {
      label: 'Isi',
      cell: (c) => html`${CONTENT_TYPES[c.content_type]}${c.link ? html`<div class="text-secondary small">membuka ${CONTENT_LINKS[c.link] ?? c.link}</div>` : ''}`,
    },
    {
      label: 'Tampil',
      cell: (c) => html`<span class="badge ${c.visible ? 'text-bg-success' : 'text-bg-secondary'}">${c.visible ? 'Tampil' : 'Disembunyikan'}</span>`,
    },
  ],
  rowActions: (c) => html`<a class="btn btn-sm btn-success" href="#/contents/${c.id}"><i class="fa-solid fa-list me-1"></i>Atur isi</a>`,
  form: {
    body: (c) => html`
      <div class="row g-3">
        <div class="col-12">
          <label class="form-label" for="contentTitle">Judul</label>
          <input class="form-control" id="contentTitle" name="title" required maxlength="255" value="${c?.title ?? ''}">
          <div class="invalid-feedback">Judul wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="contentType">Isi</label>
          <select class="form-select" id="contentType" name="content_type" ${c ? 'disabled' : ''}>${options(CONTENT_TYPES, c?.content_type ?? 0)}</select>
          ${c ? html`<div class="form-text">Tidak bisa diubah.</div>` : ''}
        </div>
        ${numberField({ name: 'position', label: 'Urutan', min: 0, value: c?.position ?? 0, feedback: 'Minimal 0.', help: 'Kecil tampil lebih dulu.' })}
        <div class="col-12" id="contentLinkBlock">
          <label class="form-label" for="contentLink">Banner membuka</label>
          <select class="form-select" id="contentLink" name="link">${options(CONTENT_LINKS, c?.link ?? 'products')}</select>
        </div>
        <div class="col-12">
          <div class="form-check form-switch">
            <input class="form-check-input" id="contentVisible" name="visible" type="checkbox" role="switch" ${c?.visible ?? true ? 'checked' : ''}>
            <label class="form-check-label" for="contentVisible">Tampilkan di aplikasi</label>
          </div>
        </div>
      </div>`,
    onOpen: (form) => {
      const type = form.elements.content_type;
      const block = form.querySelector('#contentLinkBlock');
      const sync = () => {
        const banners = type.value === '1';
        block.hidden = !banners;
        form.elements.link.disabled = !banners;
      };
      type.addEventListener('change', sync);
      sync();
    },
    values: (form, values, c) => ({
      ...values,
      screen: c?.screen ?? screen,
      content_type: Number(c?.content_type ?? values.content_type),
      link: Number(c?.content_type ?? values.content_type) === 1 ? values.link : null,
    }),
  },
});

export function renderContents(params, query, isCurrent) {
  screen = screenOf(query);
  return page(params, query, isCurrent);
}
