import { api } from '../api.js';
import { rupiah, number } from '../format.js';
import { currentQuery, navigate, setQuery } from '../router.js';
import {
  $, confirmDialog, debounce, fileOf, formModal, formValues, html, loading, mount, onPageClick, pageError,
  pagination, photo, raw, runAction, toast,
} from '../ui.js';

const PATH = '/v1/seller/products';
const VARIANTS_PATH = '/v1/seller/product_variants';
const DISCOUNT_FIXED = 0;
const DISCOUNT_PERCENTAGE = 1;

// Every category for the product form's select (the API pages at most 100 at a time).
async function loadAllCategories() {
  const categories = [];
  for (let page = 1; page <= 50; page++) {
    const data = await api.list('/v1/seller/product_categories', { limit: 100, page, sort_by: 'name' });
    categories.push(...(data?.rows ?? []));
    if (!data?.info || page >= data.info.pages) break;
  }
  return categories;
}

function stockBadge(product) {
  return product.ready_stock
    ? html`<span class="badge text-bg-success-subtle text-success-emphasis">Tersedia</span>`
    : html`<span class="badge text-bg-secondary">Habis</span>`;
}

export async function renderProducts(_params, query, isCurrent) {
  loading();
  const q = query.get('q') || '';
  const page = Number(query.get('page')) || 1;
  let data;
  try {
    data = await api.list(PATH, { q, page, limit: 25, sort_by: 'name' });
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderProducts(_params, currentQuery(), isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const rows = data?.rows ?? [];

  const root = mount(html`
    <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
      <h1 class="h3 mb-0">Produk</h1>
      <button class="btn btn-success" id="addProduct" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah produk</button>
    </div>
    <div class="card shadow-sm">
      <div class="card-body">
        <div class="input-group mb-3 search-box">
          <span class="input-group-text"><i class="fa-solid fa-magnifying-glass"></i></span>
          <input class="form-control" id="search" type="search" placeholder="Cari produk" value="${q}" aria-label="Cari produk">
        </div>
        ${rows.length === 0
          ? html`<p class="text-secondary text-center py-4 mb-0">${q ? 'Tidak ada produk yang cocok.' : 'Belum ada produk.'}</p>`
          : html`<div class="table-responsive"><table class="table table-hover mb-3">
            <thead><tr><th class="col-thumb"></th><th>Nama</th><th>Kategori</th><th class="amount">Harga mulai</th>
              <th>Stok</th><th class="table-actions"></th></tr></thead>
            <tbody>${rows.map((p) => html`<tr class="cursor-pointer" data-open="${p.id}">
              <td>${photo(p.photo, p.name)}</td>
              <td class="fw-medium">${p.pinned ? html`<i class="fa-solid fa-thumbtack text-warning me-1" title="Disematkan"></i>` : ''}${p.name}</td>
              <td>${p.category_name}</td>
              <td class="amount">${p.lowest_selling_price ? rupiah(p.lowest_selling_price) : '–'}</td>
              <td>${stockBadge(p)}</td>
              <td class="table-actions">
                <button class="btn btn-sm btn-outline-secondary" data-edit="${p.id}" type="button" aria-label="Ubah ${p.name}"><i class="fa-solid fa-pen"></i></button>
                <button class="btn btn-sm btn-outline-danger" data-delete="${p.id}" type="button" aria-label="Hapus ${p.name}"><i class="fa-solid fa-trash"></i></button>
              </td></tr>`)}</tbody></table></div>`}
        <div id="pager">${pagination(data?.info)}</div>
      </div>
    </div>`);

  const reload = () => renderProducts(_params, currentQuery(), isCurrent);
  $('#search').addEventListener('input', debounce((event) => setQuery({ q: event.target.value.trim(), page: '' })));
  onPageClick($('#pager'), (n) => setQuery({ page: n }));
  $('#addProduct').addEventListener('click', async () => {
    const saved = await productForm();
    if (saved?.id) navigate(`/products/${saved.id}`);
    else if (saved) reload();
  });
  root.addEventListener('click', async (event) => {
    const edit = event.target.closest('[data-edit]');
    const del = event.target.closest('[data-delete]');
    const open = event.target.closest('[data-open]');
    if (edit) {
      if (await productForm(rows.find((p) => p.id === edit.dataset.edit))) reload();
    } else if (del) {
      const product = rows.find((p) => p.id === del.dataset.delete);
      if (await deleteProduct(del, product)) reload();
    } else if (open) {
      navigate(`/products/${open.dataset.open}`);
    }
  });
}

async function deleteProduct(button, product) {
  const ok = await confirmDialog({
    title: 'Hapus produk?',
    body: html`Produk <strong>${product.name}</strong> dan semua variannya akan dihapus.`,
    confirmText: 'Hapus',
  });
  return ok && (await runAction(button, () => api.del(`${PATH}/${product.id}`), 'Produk dihapus.')) !== undefined;
}

async function productForm(product) {
  const editing = Boolean(product);
  let categories;
  try {
    categories = await loadAllCategories();
  } catch (error) {
    toast(error.message, 'danger');
    return undefined;
  }
  if (categories.length === 0) {
    toast('Tambahkan kategori produk terlebih dahulu.', 'warning');
    return undefined;
  }
  return formModal({
    title: editing ? 'Ubah produk' : 'Tambah produk',
    body: html`
      <div class="mb-3">
        <label class="form-label" for="productCategory">Kategori</label>
        <select class="form-select" id="productCategory" name="category_id" required>
          <option value="">Pilih kategori</option>
          ${categories.map((c) => html`<option value="${c.id}" ${c.id === product?.category_id ? 'selected' : ''}>${c.name}</option>`)}
        </select>
        <div class="invalid-feedback">Kategori wajib dipilih.</div>
      </div>
      <div class="mb-3">
        <label class="form-label" for="productName">Nama</label>
        <input class="form-control" id="productName" name="name" required maxlength="255" value="${product?.name ?? ''}">
        <div class="invalid-feedback">Nama wajib diisi.</div>
      </div>
      <div class="mb-3">
        <label class="form-label" for="productDescription">Deskripsi</label>
        <textarea class="form-control" id="productDescription" name="description" rows="3">${product?.description ?? ''}</textarea>
      </div>
      <div class="d-flex flex-wrap gap-4 mb-3">
        <div class="form-check form-switch">
          <input class="form-check-input" type="checkbox" role="switch" id="productReadyStock" name="ready_stock" ${product?.ready_stock ?? true ? 'checked' : ''}>
          <label class="form-check-label" for="productReadyStock">Stok tersedia</label>
        </div>
        <div class="form-check form-switch">
          <input class="form-check-input" type="checkbox" role="switch" id="productPinned" name="pinned" ${product?.pinned ? 'checked' : ''}>
          <label class="form-check-label" for="productPinned">Sematkan di beranda</label>
        </div>
      </div>
      <div class="mb-1">
        <label class="form-label" for="productPhoto">Foto ${editing ? html`<span class="text-secondary small">(kosongkan jika tidak diganti)</span>` : ''}</label>
        <div class="d-flex align-items-center gap-3">
          ${editing ? photo(product.photo, product.name) : raw('')}
          <input class="form-control" id="productPhoto" name="photo" type="file" accept="image/jpeg,image/png,image/webp">
        </div>
        <div class="form-text">JPG, PNG, atau WEBP.</div>
      </div>`,
    onSubmit: async (form) => {
      const values = formValues(form);
      let saved;
      try {
        saved = editing
          ? await api.save('PUT', `${PATH}/${product.id}`, values, fileOf(form))
          : await api.save('POST', PATH, values, fileOf(form));
      } catch (error) {
        if (!error.saved) throw error;
        // the product itself was saved; only the photo upload failed
        toast(`Produk disimpan, tetapi foto gagal diunggah: ${error.message}`, 'warning');
        return error.saved;
      }
      toast(editing ? 'Produk diperbarui.' : 'Produk ditambahkan.');
      return saved ?? true;
    },
  });
}

function discountText(variant) {
  if (!variant.discount_rate) return '–';
  const rate = variant.discount_type === DISCOUNT_PERCENTAGE ? `${variant.discount_rate}%` : rupiah(variant.discount_rate);
  return variant.discount_minimum_quantity > 0 ? `${rate} (min. ${number(variant.discount_minimum_quantity)})` : rate;
}

export async function renderProduct({ id }, _query, isCurrent) {
  loading();
  let product;
  try {
    product = await api.get(`${PATH}/${encodeURIComponent(id)}`);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderProduct({ id }, _query, isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const variants = product?.variants ?? [];
  const reload = () => renderProduct({ id }, _query, isCurrent);

  const root = mount(html`
    <nav aria-label="breadcrumb"><ol class="breadcrumb">
      <li class="breadcrumb-item"><a href="#/products">Produk</a></li>
      <li class="breadcrumb-item active" aria-current="page">${product.name}</li></ol></nav>
    <div class="card shadow-sm mb-4">
      <div class="card-body d-flex flex-wrap gap-4">
        ${photo(product.photo, product.name, 'thumb-lg')}
        <div class="flex-grow-1">
          <h1 class="h3 mb-1">${product.pinned ? html`<i class="fa-solid fa-thumbtack text-warning me-2" title="Disematkan"></i>` : ''}${product.name}</h1>
          <p class="text-secondary mb-2">${product.category_name} · ${stockBadge(product)}</p>
          <p class="mb-0">${product.description || html`<span class="text-secondary fst-italic">Tanpa deskripsi</span>`}</p>
        </div>
        <div class="d-flex align-items-start gap-2">
          <button class="btn btn-outline-secondary" id="editProduct" type="button"><i class="fa-solid fa-pen me-1"></i>Ubah</button>
          <button class="btn btn-outline-danger" id="deleteProduct" type="button"><i class="fa-solid fa-trash me-1"></i>Hapus</button>
        </div>
      </div>
    </div>
    <div class="card shadow-sm">
      <div class="card-header bg-body d-flex justify-content-between align-items-center">
        <h2 class="h5 mb-0">Varian</h2>
        <button class="btn btn-success btn-sm" id="addVariant" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah varian</button>
      </div>
      <div class="card-body">
        ${variants.length === 0
          ? html`<p class="text-secondary text-center py-3 mb-0">Belum ada varian. Pembeli baru bisa memesan setelah ada varian.</p>`
          : html`<div class="table-responsive"><table class="table mb-0">
            <thead><tr><th>Satuan</th><th class="amount">Berat</th><th class="amount">Harga dasar</th><th class="amount">Harga jual</th>
              <th>Diskon</th><th class="amount">Harga diskon</th><th class="table-actions"></th></tr></thead>
            <tbody>${variants.map((v) => html`<tr>
              <td class="fw-medium">${v.stock_unit}${v.description ? html`<div class="text-secondary small">${v.description}</div>` : ''}</td>
              <td class="amount">${number(v.weight_in_grams)} g</td>
              <td class="amount">${rupiah(v.base_price)}</td>
              <td class="amount">${rupiah(v.selling_price)}</td>
              <td>${discountText(v)}</td>
              <td class="amount">${v.discount_amount ? rupiah(v.sale_price || v.selling_price - v.discount_amount) : '–'}</td>
              <td class="table-actions">
                <button class="btn btn-sm btn-outline-secondary" data-edit-variant="${v.id}" type="button" aria-label="Ubah varian ${v.stock_unit}"><i class="fa-solid fa-pen"></i></button>
                <button class="btn btn-sm btn-outline-danger" data-delete-variant="${v.id}" type="button" aria-label="Hapus varian ${v.stock_unit}"><i class="fa-solid fa-trash"></i></button>
              </td></tr>`)}</tbody></table></div>`}
      </div>
    </div>`);

  $('#editProduct').addEventListener('click', async () => {
    if (await productForm(product)) reload();
  });
  $('#deleteProduct').addEventListener('click', async (event) => {
    if (await deleteProduct(event.currentTarget, product)) navigate('/products');
  });
  $('#addVariant').addEventListener('click', async () => {
    if (await variantForm(product)) reload();
  });
  root.addEventListener('click', async (event) => {
    const edit = event.target.closest('[data-edit-variant]');
    const del = event.target.closest('[data-delete-variant]');
    if (edit) {
      if (await variantForm(product, variants.find((v) => v.id === edit.dataset.editVariant))) reload();
    } else if (del) {
      const variant = variants.find((v) => v.id === del.dataset.deleteVariant);
      const ok = await confirmDialog({
        title: 'Hapus varian?',
        body: html`Varian <strong>${variant.stock_unit}</strong> akan dihapus.`,
        confirmText: 'Hapus',
      });
      if (ok && (await runAction(del, () => api.del(`${VARIANTS_PATH}/${variant.id}`), 'Varian dihapus.')) !== undefined) reload();
    }
  });
}

function variantForm(product, variant) {
  const editing = Boolean(variant);
  const discountType = variant?.discount_type ?? DISCOUNT_FIXED;
  return formModal({
    title: editing ? 'Ubah varian' : 'Tambah varian',
    size: 'modal-lg',
    body: html`
      <div class="row g-3">
        <div class="col-sm-6">
          <label class="form-label" for="variantUnit">Satuan</label>
          <input class="form-control" id="variantUnit" name="stock_unit" required maxlength="255" placeholder="mis. ikat, kg, 500 g" value="${variant?.stock_unit ?? ''}">
          <div class="invalid-feedback">Satuan wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="variantWeight">Berat (gram)</label>
          <input class="form-control" id="variantWeight" name="weight_in_grams" type="number" min="1" step="1" required value="${variant?.weight_in_grams ?? ''}">
          <div class="invalid-feedback">Minimal 1 gram.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="variantBasePrice">Harga dasar (Rp)</label>
          <input class="form-control" id="variantBasePrice" name="base_price" type="number" min="1" step="1" required value="${variant?.base_price ?? ''}">
          <div class="invalid-feedback">Minimal Rp1.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="variantSellingPrice">Harga jual (Rp)</label>
          <input class="form-control" id="variantSellingPrice" name="selling_price" type="number" min="1" step="1" required value="${variant?.selling_price ?? ''}">
          <div class="invalid-feedback">Minimal Rp1, dan tidak kurang dari harga dasar.</div>
        </div>
        <div class="col-sm-4">
          <label class="form-label" for="variantDiscountType">Jenis diskon</label>
          <select class="form-select" id="variantDiscountType" name="discount_type">
            <option value="${DISCOUNT_FIXED}" ${discountType === DISCOUNT_FIXED ? 'selected' : ''}>Nominal (Rp)</option>
            <option value="${DISCOUNT_PERCENTAGE}" ${discountType === DISCOUNT_PERCENTAGE ? 'selected' : ''}>Persen (%)</option>
          </select>
        </div>
        <div class="col-sm-4">
          <label class="form-label" for="variantDiscountRate">Besar diskon</label>
          <input class="form-control" id="variantDiscountRate" name="discount_rate" type="number" min="0" step="1" value="${variant?.discount_rate ?? 0}">
          <div class="invalid-feedback" id="discountRateFeedback">Diskon tidak valid.</div>
        </div>
        <div class="col-sm-4">
          <label class="form-label" for="variantDiscountMinimum">Min. jumlah beli</label>
          <input class="form-control" id="variantDiscountMinimum" name="discount_minimum_quantity" type="number" min="0" step="1" value="${variant?.discount_minimum_quantity ?? 0}">
          <div class="form-text">0 = diskon untuk semua jumlah.</div>
        </div>
        <div class="col-12">
          <label class="form-label" for="variantDescription">Keterangan</label>
          <input class="form-control" id="variantDescription" name="description" value="${variant?.description ?? ''}">
        </div>
      </div>`,
    onOpen: (form) => {
      const check = () => {
        const base = Number(form.base_price.value);
        const selling = Number(form.selling_price.value);
        form.selling_price.setCustomValidity(base && selling && selling < base ? 'kurang dari harga dasar' : '');
        const rate = Number(form.discount_rate.value);
        const percentage = Number(form.discount_type.value) === DISCOUNT_PERCENTAGE;
        let message = '';
        if (percentage && rate > 99) message = 'Persen diskon maksimal 99.';
        else if (!percentage && rate > 0 && selling && rate >= selling) message = 'Diskon harus kurang dari harga jual.';
        form.discount_rate.setCustomValidity(message);
        form.querySelector('#discountRateFeedback').textContent = message || 'Diskon tidak valid.';
      };
      form.addEventListener('input', check);
      check();
    },
    onSubmit: async (form) => {
      const values = { ...formValues(form), product_id: product.id, discount_type: Number(form.discount_type.value) };
      const saved = editing
        ? await api.put(`${VARIANTS_PATH}/${variant.id}`, values)
        : await api.post(VARIANTS_PATH, values);
      toast(editing ? 'Varian diperbarui.' : 'Varian ditambahkan.');
      return saved ?? true;
    },
  });
}
