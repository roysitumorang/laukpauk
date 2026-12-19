// A product promotion's items: variants priced below their sale price for the promotion's dates, at most
// max_quantity_per_buyer per buyer (in one order) and total_quantity in all. A variant is in one promotion at a time.
import { api } from '../api.js';
import { date, number, rupiah } from '../format.js';
import {
  $, confirmDialog, formModal, html, loading, mount, pageError, photo, runAction, toast,
} from '../ui.js';

const PATH = '/v1/seller/promotions';

export async function renderPromotionDetail(params, query, isCurrent) {
  loading();
  let promotion;
  try {
    promotion = await api.get(`${PATH}/${encodeURIComponent(params.id)}`);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderPromotionDetail(params, query, isCurrent));
    return;
  }
  if (!isCurrent()) return;
  const items = promotion.items ?? [];

  const root = mount(html`
    <a class="btn btn-link px-0 mb-2" href="#/promotions?type=product"><i class="fa-solid fa-arrow-left me-1"></i>Semua promo produk</a>
    <div class="card shadow-sm mb-3"><div class="card-body">
      <h1 class="h3 mb-1">${promotion.name}</h1>
      <div class="text-secondary">${date(promotion.effective_start_date)} – ${date(promotion.effective_end_date)}</div>
      ${promotion.description ? html`<p class="mb-0 mt-2">${promotion.description}</p>` : ''}
    </div></div>
    <div class="card shadow-sm"><div class="card-body">
      <div class="d-flex justify-content-between align-items-center mb-3">
        <h2 class="h5 mb-0">Produk promo</h2>
        <button class="btn btn-sm btn-success" id="addItem" type="button"><i class="fa-solid fa-plus me-1"></i>Tambah produk</button>
      </div>
      ${items.length === 0 ? html`<p class="text-secondary mb-0">Belum ada produk di promo ini.</p>` : html`<div class="table-responsive"><table class="table align-middle mb-0" id="promotionItems">
        <thead><tr><th></th><th>Produk</th><th class="amount">Harga</th><th class="amount">Harga promo</th><th class="amount">Maks./pembeli</th><th class="amount">Terjual</th><th></th></tr></thead>
        <tbody>${items.map((it) => html`<tr>
          <td class="col-thumb">${photo(it.product_photo_url, it.product_name)}</td>
          <td><div class="fw-medium">${it.product_name}</div><div class="text-secondary small">${it.stock_unit}${it.product_ready_stock ? '' : ' · stok habis'}${it.description ? html` · ${it.description}` : ''}</div></td>
          <td class="amount text-nowrap">${rupiah(it.sale_price)}</td>
          <td class="amount text-nowrap"><span class="fw-medium">${rupiah(it.promo_price)}</span><div class="text-secondary small">−${rupiah(it.promotion_discount)}</div></td>
          <td class="amount">${number(it.max_quantity_per_buyer)}</td>
          <td class="amount text-nowrap">${number(it.sold_quantity)} / ${number(it.total_quantity)}</td>
          <td class="table-actions text-nowrap">
            <button class="btn btn-sm btn-outline-secondary" data-edit="${it.id}" type="button" aria-label="Ubah ${it.product_name}"><i class="fa-solid fa-pen"></i></button>
            <button class="btn btn-sm btn-outline-danger" data-delete="${it.id}" type="button" aria-label="Hapus ${it.product_name}"><i class="fa-solid fa-trash"></i></button>
          </td></tr>`)}</tbody></table></div>`}
    </div></div>`);

  const reload = () => renderPromotionDetail(params, query, isCurrent);
  $('#addItem').addEventListener('click', async () => { if (await itemForm(promotion)) reload(); });
  root.addEventListener('click', async (event) => {
    const b = event.target.closest('[data-edit],[data-delete]');
    if (!b) return;
    const item = items.find((it) => it.id === (b.dataset.edit || b.dataset.delete));
    if (!item) return;
    let changed;
    if (b.dataset.edit) changed = await itemForm(promotion, item);
    else if (await confirmDialog({ title: 'Hapus produk promo?', body: html`<strong>${item.product_name} (${item.stock_unit})</strong> dikeluarkan dari promo.`, confirmText: 'Hapus' })) {
      changed = (await runAction(b, () => api.del(`${PATH}/${promotion.id}/items/${item.id}`), 'Produk dikeluarkan dari promo.')) !== undefined;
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

function itemForm(promotion, item) {
  const editing = Boolean(item);
  let variants = [];
  return formModal({
    title: editing ? 'Ubah produk promo' : 'Tambah produk promo',
    body: html`<div class="row g-3">
      <div class="col-12">
        <label class="form-label" for="itemProduct">Produk</label>
        <select class="form-select" id="itemProduct" required><option value="">Memuat produk…</option></select>
        <div class="invalid-feedback">Pilih produk.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="itemVariant">Satuan</label>
        <select class="form-select" id="itemVariant" name="product_variant_id" required><option value="">Pilih produk dulu</option></select>
        <div class="invalid-feedback">Pilih satuan.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="itemDiscount">Potongan per satuan</label>
        <div class="input-group has-validation"><span class="input-group-text">Rp</span>
          <input class="form-control" id="itemDiscount" name="promotion_discount" type="number" min="1" step="1" required value="${item?.promotion_discount ?? ''}">
          <div class="invalid-feedback">Minimal Rp1, dan di bawah harga satuan.</div>
        </div>
        <div class="form-text" id="itemPromoPrice"></div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="itemMax">Maks. per pembeli</label>
        <input class="form-control" id="itemMax" name="max_quantity_per_buyer" type="number" min="1" step="1" required value="${item?.max_quantity_per_buyer ?? 1}">
        <div class="invalid-feedback">Minimal 1.</div>
        <div class="form-text">Satu pesanan per pembeli.</div>
      </div>
      <div class="col-sm-6">
        <label class="form-label" for="itemTotal">Kuota total</label>
        <input class="form-control" id="itemTotal" name="total_quantity" type="number" min="${Math.max(1, item?.sold_quantity ?? 0)}" step="1" required value="${item?.total_quantity ?? ''}">
        <div class="invalid-feedback">Minimal 1${item?.sold_quantity ? `, dan tidak di bawah yang terjual (${item.sold_quantity})` : ''}.</div>
      </div>
      <div class="col-12">
        <label class="form-label" for="itemDescription">Catatan</label>
        <input class="form-control" id="itemDescription" name="description" placeholder="mis. selama persediaan masih ada" value="${item?.description ?? ''}">
      </div>
    </div>`,
    onOpen: async (form) => {
      const productSelect = form.querySelector('#itemProduct');
      const variantSelect = form.querySelector('#itemVariant');
      const discount = form.querySelector('#itemDiscount');
      const hint = form.querySelector('#itemPromoPrice');
      const showPrice = () => {
        const variant = variants.find((v) => v.id === variantSelect.value);
        const price = variant ? (variant.sale_price || variant.selling_price) : 0;
        const promo = price - Number(discount.value || 0);
        discount.max = price ? String(price - 1) : '';
        hint.textContent = variant ? `Harga ${rupiah(price)} → harga promo ${promo > 0 ? rupiah(promo) : '–'}` : '';
      };
      const loadVariants = async (productId, selected) => {
        variantSelect.innerHTML = '<option value="">Memuat…</option>';
        variants = [];
        if (!productId) { variantSelect.innerHTML = '<option value="">Pilih produk dulu</option>'; showPrice(); return; }
        const product = await api.get(`/v1/seller/products/${productId}`);
        variants = product?.variants ?? [];
        variantSelect.innerHTML = variants.length
          ? variants.map((v) => html`<option value="${v.id}" ${v.id === selected ? 'selected' : ''}>${v.stock_unit} · ${rupiah(v.sale_price || v.selling_price)}</option>`).join('')
          : '<option value="">Produk ini belum punya satuan</option>';
        showPrice();
      };
      variantSelect.addEventListener('change', showPrice);
      discount.addEventListener('input', showPrice);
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
        product_variant_id: form.product_variant_id.value,
        promotion_discount: Number(form.promotion_discount.value),
        max_quantity_per_buyer: Number(form.max_quantity_per_buyer.value),
        total_quantity: Number(form.total_quantity.value),
        description: form.description.value.trim(),
      };
      const saved = editing
        ? await api.put(`${PATH}/${promotion.id}/items/${item.id}`, body)
        : await api.post(`${PATH}/${promotion.id}/items`, body);
      toast(editing ? 'Produk promo diperbarui.' : 'Produk ditambahkan ke promo.');
      return saved ?? true;
    },
  });
}
