// A recipe's ingredients (product variants) and steps.
import { api } from '../api.js';
import { number } from '../format.js';
import {
  $, confirmDialog, formModal, html, loading, mount, pageError, photo, runAction, toast,
} from '../ui.js';

const ITEMS = '/v1/seller/recipe_items';
const GUIDES = '/v1/seller/recipe_guides';

export async function renderRecipeDetail(params, query, isCurrent) {
  loading();
  let recipe;
  try {
    recipe = await api.get(`/v1/seller/recipes/${encodeURIComponent(params.id)}`);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderRecipeDetail(params, query, isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const items = recipe.items ?? [];
  const guides = recipe.guides ?? [];

  const root = mount(html`
    <a class="btn btn-link px-0 mb-2" href="#/recipes"><i class="fa-solid fa-arrow-left me-1"></i>Semua resep</a>
    <div class="card shadow-sm mb-3"><div class="card-body d-flex gap-3 align-items-start">
      ${photo(recipe.photo_url, recipe.name, 'thumb-lg')}
      <div>
        <h1 class="h3 mb-1">${recipe.name}</h1>
        <p class="text-secondary mb-2">${recipe.description}</p>
        <a href="${recipe.instagram_link}" target="_blank" rel="noopener"><i class="fa-brands fa-instagram me-1"></i>Instagram</a>
        <a class="ms-3" href="${recipe.facebook_link}" target="_blank" rel="noopener"><i class="fa-brands fa-facebook me-1"></i>Facebook</a>
      </div>
    </div></div>
    <div class="row g-3">
      <div class="col-lg-6"><div class="card shadow-sm h-100"><div class="card-body">
        <div class="d-flex justify-content-between align-items-center mb-3">
          <h2 class="h5 mb-0">Bahan</h2>
          <button class="btn btn-sm btn-success" id="addItem" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah bahan</button>
        </div>
        ${items.length === 0 ? html`<p class="text-secondary mb-0">Belum ada bahan.</p>` : html`<table class="table align-middle mb-0"><tbody>
          ${items.map((it) => html`<tr>
            <td class="col-thumb">${photo(it.product_photo_url, it.product_name)}</td>
            <td><div class="fw-medium">${it.product_name}</div><div class="text-secondary small">${it.note}</div></td>
            <td class="amount text-nowrap">${number(it.quantity)} ${it.product_variant_stock_unit}</td>
            <td class="table-actions text-nowrap">
              <button class="btn btn-sm btn-outline-secondary" data-edit-item="${it.id}" type="button" aria-label="Ubah bahan ${it.product_name}"><i class="fa-solid fa-pen"></i></button>
              <button class="btn btn-sm btn-outline-danger" data-delete-item="${it.id}" type="button" aria-label="Hapus bahan ${it.product_name}"><i class="fa-solid fa-trash"></i></button>
            </td></tr>`)}
        </tbody></table>`}
      </div></div></div>
      <div class="col-lg-6"><div class="card shadow-sm h-100"><div class="card-body">
        <div class="d-flex justify-content-between align-items-center mb-3">
          <h2 class="h5 mb-0">Langkah</h2>
          <button class="btn btn-sm btn-success" id="addGuide" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah langkah</button>
        </div>
        ${guides.length === 0 ? html`<p class="text-secondary mb-0">Belum ada langkah.</p>` : html`<ol class="list-group list-group-numbered">
          ${guides.map((g, i) => html`<li class="list-group-item d-flex gap-2 align-items-start">
            <div class="me-auto guide-text">${g.instruction}</div>
            <span class="text-nowrap">
              <button class="btn btn-sm btn-outline-secondary" data-edit-guide="${g.id}" type="button" aria-label="Ubah langkah ${i + 1}"><i class="fa-solid fa-pen"></i></button>
              <button class="btn btn-sm btn-outline-danger" data-delete-guide="${g.id}" type="button" aria-label="Hapus langkah ${i + 1}"><i class="fa-solid fa-trash"></i></button>
            </span></li>`)}
        </ol>`}
      </div></div></div>
    </div>`);

  const reload = () => renderRecipeDetail(params, query, isCurrent);
  $('#addItem').addEventListener('click', async () => { if (await itemForm(recipe)) reload(); });
  $('#addGuide').addEventListener('click', async () => { if (await guideForm(recipe)) reload(); });
  root.addEventListener('click', async (event) => {
    const b = event.target.closest('[data-edit-item],[data-delete-item],[data-edit-guide],[data-delete-guide]');
    if (!b) return;
    const item = items.find((it) => it.id === (b.dataset.editItem || b.dataset.deleteItem));
    const guide = guides.find((g) => g.id === (b.dataset.editGuide || b.dataset.deleteGuide));
    let changed;
    if (b.dataset.editItem) changed = await itemForm(recipe, item);
    else if (b.dataset.editGuide) changed = await guideForm(recipe, guide);
    else if (b.dataset.deleteItem && await confirmDialog({ title: 'Hapus bahan?', body: html`<strong>${item.product_name}</strong> dihapus dari resep.`, confirmText: 'Hapus' })) {
      changed = (await runAction(b, () => api.del(`${ITEMS}/${item.id}`), 'Bahan dihapus.')) !== undefined;
    } else if (b.dataset.deleteGuide && await confirmDialog({ title: 'Hapus langkah?', body: 'Langkah ini dihapus dari resep.', confirmText: 'Hapus' })) {
      changed = (await runAction(b, () => api.del(`${GUIDES}/${guide.id}`), 'Langkah dihapus.')) !== undefined;
    }
    if (changed) reload();
  });
}

async function loadProducts() {
  const all = [];
  for (let page = 1; ; page++) {
    const data = await api.list('/v1/seller/products', { page, limit: 100, sort_by: 'name' });
    all.push(...(data?.rows ?? []));
    if (!data?.info || page >= data.info.pages) return all;
  }
}

function itemForm(recipe, item) {
  const editing = Boolean(item);
  return formModal({
    title: editing ? 'Ubah bahan' : 'Tambah bahan',
    body: html`<div class="row g-3">
      <div class="col-12">
        <label class="form-label" for="itemProduct">Produk</label>
        <select class="form-select" id="itemProduct" required><option value="">Memuat produk…</option></select>
        <div class="invalid-feedback">Pilih produk.</div>
      </div>
      <div class="col-sm-7">
        <label class="form-label" for="itemVariant">Satuan</label>
        <select class="form-select" id="itemVariant" name="product_variant_id" required><option value="">Pilih produk dulu</option></select>
        <div class="invalid-feedback">Pilih satuan.</div>
      </div>
      <div class="col-sm-5">
        <label class="form-label" for="itemQuantity">Jumlah</label>
        <input class="form-control" id="itemQuantity" name="quantity" type="number" min="1" step="1" required value="${item?.quantity ?? 1}">
        <div class="invalid-feedback">Minimal 1.</div>
      </div>
      <div class="col-12">
        <label class="form-label" for="itemNote">Catatan</label>
        <input class="form-control" id="itemNote" name="note" placeholder="mis. iris tipis" value="${item?.note ?? ''}">
      </div>
    </div>`,
    onOpen: async (form) => {
      const productSelect = form.querySelector('#itemProduct');
      const variantSelect = form.querySelector('#itemVariant');
      const loadVariants = async (productId, selected) => {
        variantSelect.innerHTML = '<option value="">Memuat…</option>';
        if (!productId) { variantSelect.innerHTML = '<option value="">Pilih produk dulu</option>'; return; }
        const product = await api.get(`/v1/seller/products/${productId}`);
        const variants = product?.variants ?? [];
        variantSelect.innerHTML = variants.length
          ? variants.map((v) => html`<option value="${v.id}" ${v.id === selected ? 'selected' : ''}>${v.stock_unit}</option>`).join('')
          : '<option value="">Produk ini belum punya satuan</option>';
      };
      try {
        const products = await loadProducts();
        productSelect.innerHTML = html`<option value="">Pilih produk</option>${products.map((p) => html`<option value="${p.id}" ${p.id === item?.product_id ? 'selected' : ''}>${p.name}</option>`)}`.toString();
        if (item) await loadVariants(item.product_id, item.product_variant_id);
      } catch (error) {
        productSelect.innerHTML = '<option value="">Gagal memuat produk</option>';
      }
      productSelect.addEventListener('change', () => loadVariants(productSelect.value).catch(() => {
        variantSelect.innerHTML = '<option value="">Gagal memuat satuan</option>';
      }));
    },
    onSubmit: async (form) => {
      const body = {
        recipe_id: recipe.id,
        product_variant_id: form.product_variant_id.value,
        quantity: Number(form.quantity.value),
        note: form.note.value.trim(),
      };
      const saved = editing ? await api.put(`${ITEMS}/${item.id}`, body) : await api.post(ITEMS, body);
      toast(editing ? 'Bahan diperbarui.' : 'Bahan ditambahkan.');
      return saved ?? true;
    },
  });
}

function guideForm(recipe, guide) {
  const editing = Boolean(guide);
  return formModal({
    title: editing ? 'Ubah langkah' : 'Tambah langkah',
    body: html`<label class="form-label" for="guideInstruction">Langkah</label>
      <textarea class="form-control" id="guideInstruction" name="instruction" rows="4" required>${guide?.instruction ?? ''}</textarea>
      <div class="invalid-feedback">Wajib diisi.</div>`,
    onSubmit: async (form) => {
      const body = { recipe_id: recipe.id, instruction: form.instruction.value };
      const saved = editing ? await api.put(`${GUIDES}/${guide.id}`, body) : await api.post(GUIDES, body);
      toast(editing ? 'Langkah diperbarui.' : 'Langkah ditambahkan.');
      return saved ?? true;
    },
  });
}
