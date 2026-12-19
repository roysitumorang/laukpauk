// A search box with a select of matching active buyers, for forms that address a buyer (notifications, points).
import { api } from '../api.js';
import { debounce, html } from '../ui.js';
import { phone } from '../format.js';

export function buyerPickerField({ name = 'user_id', label = 'Pembeli', selected }) {
  return html`<div class="col-12">
    <label class="form-label" for="buyerSearch">${label}</label>
    <input class="form-control mb-2" id="buyerSearch" type="search" placeholder="Cari nama, username, atau nomor HP" autocomplete="off">
    <select class="form-select" id="buyerSelect" name="${name}" required aria-label="${label}">
      ${selected ? html`<option value="${selected.id}" selected>${buyerLabel(selected)}</option>` : html`<option value="">Ketik untuk mencari pembeli…</option>`}
    </select>
    <div class="invalid-feedback">Pilih pembeli.</div>
  </div>`;
}

export const buyerLabel = (u) => `${u.name}${u.username ? ` (@${u.username})` : ''} · ${phone(u.mobile_phone)}`;

export function wireBuyerPicker(form) {
  const search = form.querySelector('#buyerSearch');
  const select = form.querySelector('#buyerSelect');
  search.addEventListener('input', debounce(async () => {
    const q = search.value.trim();
    if (!q) return;
    try {
      const data = await api.list('/v1/seller/users', { role: 'buyer', status: 'active', q, limit: 10 });
      const rows = data?.rows ?? [];
      const current = select.value;
      select.innerHTML = rows.length
        ? rows.map((u) => html`<option value="${u.id}" ${u.id === current ? 'selected' : ''}>${buyerLabel(u)}</option>`).join('')
        : '<option value="">Tidak ada pembeli yang cocok</option>';
      select.dispatchEvent(new Event('change', { bubbles: true }));
    } catch {
      select.innerHTML = '<option value="">Gagal mencari pembeli</option>';
    }
  }, 300));
}
