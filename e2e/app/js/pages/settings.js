import { api, forgetSetting } from '../api.js';
import { durationToMinutes, fromDatetimeLocal, minutesToDuration, toDatetimeLocal } from '../format.js';
import {
  $, alertBox, errorMessage, fileOf, html, loading, mount, pageError, photo, setBusy, toast,
} from '../ui.js';

const PATH = '/v1/seller/setting';

const DEFAULT_PHOTOS = [
  { key: 'product_default_photo', label: 'Produk' },
  { key: 'product_category_default_photo', label: 'Kategori produk' },
  { key: 'banner_default_photo', label: 'Banner' },
  { key: 'voucher_default_photo', label: 'Voucher' },
  { key: 'recipe_default_photo', label: 'Resep' },
  { key: 'seller_default_photo', label: 'Penjual' },
  { key: 'buyer_default_photo', label: 'Pembeli' },
];

function toggle(name, label, checked, help = '') {
  return html`<div class="form-check form-switch mb-2">
    <input class="form-check-input" type="checkbox" role="switch" id="${name}" name="${name}" ${checked ? 'checked' : ''} data-toggles="${name}">
    <label class="form-check-label" for="${name}">${label}</label>
    ${help ? html`<div class="form-text mt-0">${help}</div>` : ''}</div>`;
}

function numberField(name, label, value, { min = 0, max = '', step = 1, suffix = '', prefix = '', help = '', col = 'col-md-6' } = {}) {
  return html`<div class="${col}">
    <label class="form-label" for="${name}">${label}</label>
    <div class="input-group has-validation">
      ${prefix ? html`<span class="input-group-text">${prefix}</span>` : ''}
      <input class="form-control" type="number" id="${name}" name="${name}" min="${min}" max="${max}" step="${step}" required value="${value ?? 0}">
      ${suffix ? html`<span class="input-group-text">${suffix}</span>` : ''}
      <div class="invalid-feedback">Nilai minimal ${min}${max ? html`, maksimal ${max}` : ''}.</div>
    </div>
    ${help ? html`<div class="form-text">${help}</div>` : ''}</div>`;
}

function defaultPhotoField({ key, label }, value) {
  return html`<div class="col-sm-6 col-lg-4">
    <label class="form-label" for="${key}">${label}</label>
    <div class="mb-2">${photo(value, label, 'thumb-lg')}</div>
    <input class="form-control" id="${key}" name="${key}" type="file" accept="image/jpeg,image/png,image/webp">
  </div>`;
}

function section(title, icon, body) {
  return html`<div class="card shadow-sm mb-4">
    <div class="card-header bg-body"><h2 class="h5 mb-0"><i class="fa-solid ${icon} me-2 text-success"></i>${title}</h2></div>
    <div class="card-body">${body}</div></div>`;
}

export async function renderSettings(_params, _query, isCurrent) {
  loading();
  let s;
  try {
    s = await api.get(PATH);
  } catch (error) {
    if (isCurrent()) pageError(error, () => renderSettings(_params, _query, isCurrent));
    return;
  }
  if (!isCurrent()) return;

  mount(html`
    <h1 class="h3 mb-3">Pengaturan</h1>
    <div id="settingsError"></div>
    <form id="settingsForm" novalidate>
      ${section('Toko', 'fa-store', html`
        <div class="row g-3">
          <div class="col-md-6">
            <label class="form-label" for="whatsapp_phone_number">Nomor WhatsApp</label>
            <input class="form-control" id="whatsapp_phone_number" name="whatsapp_phone_number" type="tel" required value="${s.whatsapp_phone_number}" placeholder="+62812…">
            <div class="invalid-feedback">Wajib diisi.</div>
          </div>
          <div class="col-md-6">
            <label class="form-label" for="telegram_phone_number">Nomor Telegram</label>
            <input class="form-control" id="telegram_phone_number" name="telegram_phone_number" type="tel" value="${s.telegram_phone_number ?? ''}" placeholder="+62812…">
            <div class="form-text">Untuk "Hubungi Kami" di aplikasi pembeli saat kode dikirim lewat Telegram${s.messaging_channel === 'telegram' ? html` <span class="badge text-bg-primary">aktif</span>` : ''}. Boleh kosong.</div>
          </div>
          <div class="col-md-6">
            <label class="form-label" for="privacy_policy_url">URL kebijakan privasi</label>
            <input class="form-control" id="privacy_policy_url" name="privacy_policy_url" type="url" required value="${s.privacy_policy_url ?? ''}" placeholder="https://…">
            <div class="invalid-feedback">Wajib diisi dengan URL http(s).</div>
          </div>
          <div class="col-md-6">
            <label class="form-label" for="bank_account_number">Nomor rekening</label>
            <input class="form-control" id="bank_account_number" name="bank_account_number" required value="${s.bank_account_number ?? ''}">
            <div class="form-text">Untuk pembeli yang membayar lewat transfer bank.</div>
            <div class="invalid-feedback">Wajib diisi.</div>
          </div>
          <div class="col-md-6">
            <label class="form-label" for="bank_account_holder">Atas nama rekening</label>
            <input class="form-control" id="bank_account_holder" name="bank_account_holder" required value="${s.bank_account_holder ?? ''}">
            <div class="invalid-feedback">Wajib diisi.</div>
          </div>
          ${numberField('minimum_payout_amount', 'Minimal penarikan dompet', s.minimum_payout_amount, { min: 1, prefix: 'Rp', help: 'Jumlah terkecil yang bisa ditarik pembeli dari dompetnya ke rekening.' })}
          <div class="col-12">
            ${toggle('vacation_mode', 'Mode libur', s.vacation_mode, 'Toko tidak menerima pesanan sampai tanggal berakhirnya.')}
            <div class="row g-3" data-when="vacation_mode">
              <div class="col-md-6">
                <label class="form-label" for="vacation_end_date">Libur sampai</label>
                <input class="form-control" id="vacation_end_date" name="vacation_end_date" type="datetime-local" value="${toDatetimeLocal(s.vacation_end_date)}">
                <div class="invalid-feedback">Wajib diisi saat mode libur aktif.</div>
              </div>
            </div>
          </div>
          <div class="col-12">${toggle('otp_required_for_login', `Wajib kode ${s.messaging_channel === 'telegram' ? 'Telegram' : 'WhatsApp'} saat masuk (penjual & pembeli)`, s.otp_required_for_login)}</div>
          ${numberField('deleted_mobile_phone_block_in_days', 'Blokir nomor HP akun yang dihapus', s.deleted_mobile_phone_block_in_days, { suffix: 'hari', help: 'Selama ini, nomor HP pembeli yang menghapus akunnya tidak bisa dipakai mendaftar lagi. 0 = tidak diblokir.' })}
          ${numberField('best_selling_products_count', 'Produk terlaris di dashboard', s.best_selling_products_count ?? 10, { min: 1, max: 50, suffix: 'produk', help: html`Jumlah produk di tabel "Produk terlaris" pada <a href="#/dashboard">dashboard</a>.` })}
        </div>`)}

      ${section('Pengiriman', 'fa-truck', html`
        <div class="row g-3">
          <div class="col-md-6">
            <label class="form-label" for="delivery_origin_latitude">Latitude asal pengiriman</label>
            <input class="form-control" id="delivery_origin_latitude" name="delivery_origin_latitude" inputmode="decimal" required pattern="-?\\d{1,2}(\\.\\d+)?" value="${s.delivery_origin_latitude}">
            <div class="invalid-feedback">Contoh: 3.5952</div>
          </div>
          <div class="col-md-6">
            <label class="form-label" for="delivery_origin_longitude">Longitude asal pengiriman</label>
            <input class="form-control" id="delivery_origin_longitude" name="delivery_origin_longitude" inputmode="decimal" required pattern="-?\\d{1,3}(\\.\\d+)?" value="${s.delivery_origin_longitude}">
            <div class="invalid-feedback">Contoh: 98.6722</div>
          </div>
          ${numberField('delivery_cost_per_km', 'Ongkos kirim per km', s.delivery_cost_per_km, { prefix: 'Rp' })}
          ${numberField('delivery_max_distance_km', 'Jarak kirim maksimal', s.delivery_max_distance_km, { suffix: 'km' })}
          ${numberField('maximum_delivery_time', 'Waktu pengiriman maksimal', durationToMinutes(s.maximum_delivery_time), { min: 1, suffix: 'menit' })}
        </div>`)}

      ${section('Pembayaran & pembatalan', 'fa-wallet', html`
        <div class="row g-3">
          ${numberField('payment_terms', 'Batas waktu pembayaran', durationToMinutes(s.payment_terms), { min: 1, suffix: 'menit' })}
          <div class="col-12">
            ${toggle('transaction_auto_cancellation_enabled', 'Batalkan otomatis pesanan yang dibuat dalam rentang waktu ini', s.transaction_auto_cancellation_enabled)}
            <div class="row g-3" data-when="transaction_auto_cancellation_enabled">
              <div class="col-md-6">
                <label class="form-label" for="transaction_auto_cancellation_window_min">Mulai</label>
                <input class="form-control" id="transaction_auto_cancellation_window_min" name="transaction_auto_cancellation_window_min" type="datetime-local" value="${toDatetimeLocal(s.transaction_auto_cancellation_window_min)}">
                <div class="invalid-feedback">Wajib diisi.</div>
              </div>
              <div class="col-md-6">
                <label class="form-label" for="transaction_auto_cancellation_window_max">Sampai</label>
                <input class="form-control" id="transaction_auto_cancellation_window_max" name="transaction_auto_cancellation_window_max" type="datetime-local" value="${toDatetimeLocal(s.transaction_auto_cancellation_window_max)}">
                <div class="invalid-feedback">Wajib diisi, dan setelah waktu mulai.</div>
              </div>
            </div>
          </div>
        </div>`)}

      ${section('Voucher, hadiah & poin', 'fa-gift', html`
        ${toggle('voucher_enabled', 'Voucher aktif', s.voucher_enabled)}
        ${toggle('gift_enabled', 'Hadiah aktif', s.gift_enabled, html`Keranjang yang mencapai minimal belanja dapat <a href="#/gifts">hadiah</a> terlama yang berlaku, dan hadiahnya ikut ke pesanan.`)}
        <div class="row g-3 mb-3">
          ${numberField('points_accumulation_window_in_days', 'Masa kumpul poin belanja', s.points_accumulation_window_in_days, { suffix: 'hari' })}
        </div>
        ${toggle('referral_points_enabled', 'Poin referal aktif', s.referral_points_enabled)}
        <div class="row g-3" data-when="referral_points_enabled">
          ${numberField('referral_points_minimum_shopping_cost', 'Minimal belanja untuk poin referal', s.referral_points_minimum_shopping_cost, { prefix: 'Rp' })}
          ${numberField('referrer_points_amount', 'Jumlah poin referal', s.referrer_points_amount, { help: 'Untuk pemilik kode referal.' })}
          <div class="col-md-6">
            <label class="form-label" for="referrer_points_slots">Pembagian poin per transaksi</label>
            <input class="form-control" id="referrer_points_slots" name="referrer_points_slots" value="${(s.referrer_points_slots ?? []).join(', ')}" placeholder="mis. 5000, 3000, 2000">
            <div class="form-text">Pisahkan dengan koma. Totalnya harus sama dengan jumlah poin referal.</div>
            <div class="invalid-feedback" id="slotsFeedback">Tidak valid.</div>
          </div>
          ${numberField('referee_points', 'Poin untuk pengguna kode referal', s.referee_points, { help: 'Untuk pembeli yang memakai kode referal; 0 jika tidak ada.' })}
        </div>`)}

      ${section('Foto bawaan', 'fa-image', html`
        <p class="form-text mt-0">Dipakai saat data disimpan tanpa foto. Kosongkan jika tidak diganti; JPG, PNG, atau WEBP, maksimal 4 MB.</p>
        <div class="row g-3">${DEFAULT_PHOTOS.map((item) => defaultPhotoField(item, s[`${item.key}_url`]))}</div>`)}

      <div class="d-flex justify-content-end gap-2 mb-4">
        <button class="btn btn-outline-secondary" type="reset" id="resetSettings">Batalkan perubahan</button>
        <button class="btn btn-success" type="submit"><i class="fa-solid fa-floppy-disk me-1"></i>Simpan pengaturan</button>
      </div>
    </form>`);

  const form = $('#settingsForm');
  const sync = () => {
    for (const block of form.querySelectorAll('[data-when]')) {
      const on = form.elements[block.dataset.when].checked;
      block.classList.toggle('d-none', !on);
      for (const input of block.querySelectorAll('input')) input.disabled = !on;
    }
    form.vacation_end_date.required = form.vacation_mode.checked;
    form.transaction_auto_cancellation_window_min.required = form.transaction_auto_cancellation_enabled.checked;
    form.transaction_auto_cancellation_window_max.required = form.transaction_auto_cancellation_enabled.checked;
    const min = form.transaction_auto_cancellation_window_min.value;
    const max = form.transaction_auto_cancellation_window_max.value;
    form.transaction_auto_cancellation_window_max.setCustomValidity(min && max && max <= min ? 'setelah mulai' : '');
    const slots = parseSlots(form.referrer_points_slots.value);
    let slotsError = '';
    if (form.referral_points_enabled.checked) {
      if (slots === null) slotsError = 'Isi angka lebih dari 0, dipisahkan koma.';
      else if (slots.length === 0) slotsError = 'Wajib diisi.';
      else if (slots.reduce((a, b) => a + b, 0) !== Number(form.referrer_points_amount.value)) slotsError = 'Totalnya harus sama dengan jumlah poin referal.';
    }
    form.referrer_points_slots.setCustomValidity(slotsError);
    $('#slotsFeedback').textContent = slotsError || 'Tidak valid.';
  };
  form.addEventListener('input', sync);
  form.addEventListener('change', sync);
  form.addEventListener('reset', () => setTimeout(sync));
  sync();

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    sync();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      form.querySelector(':invalid')?.focus();
      return;
    }
    const button = form.querySelector('[type=submit]');
    $('#settingsError').innerHTML = '';
    setBusy(button, true);
    try {
      const values = collect(form, s);
      for (const { key } of DEFAULT_PHOTOS) {
        const file = fileOf(form, key);
        if (file) values[key] = (await api.uploadPhoto('setting', file)).filename;
      }
      const saved = await api.post(PATH, values);
      forgetSetting();
      toast('Pengaturan disimpan.');
      renderSettings(_params, _query, isCurrent);
      return saved;
    } catch (error) {
      $('#settingsError').innerHTML = String(alertBox(errorMessage(error)));
      window.scrollTo({ top: 0, behavior: 'smooth' });
    } finally {
      setBusy(button, false);
    }
    return undefined;
  });
}

function parseSlots(value) {
  const parts = value.split(',').map((part) => part.trim()).filter(Boolean);
  const slots = parts.map(Number);
  return slots.every((n) => Number.isInteger(n) && n > 0) ? slots : null;
}

// The whole setting goes back: fields a disabled section hides keep their current values.
function collect(form, current) {
  const f = form.elements;
  const vacation = f.vacation_mode.checked;
  const autoCancellation = f.transaction_auto_cancellation_enabled.checked;
  const referral = f.referral_points_enabled.checked;
  return {
    ...current,
    whatsapp_phone_number: f.whatsapp_phone_number.value.trim(),
    telegram_phone_number: f.telegram_phone_number.value.trim(),
    bank_account_number: f.bank_account_number.value.trim(),
    bank_account_holder: f.bank_account_holder.value.trim(),
    privacy_policy_url: f.privacy_policy_url.value.trim(),
    minimum_payout_amount: Number(f.minimum_payout_amount.value),
    vacation_mode: vacation,
    vacation_end_date: vacation ? fromDatetimeLocal(f.vacation_end_date.value) : null,
    otp_required_for_login: f.otp_required_for_login.checked,
    deleted_mobile_phone_block_in_days: Number(f.deleted_mobile_phone_block_in_days.value),
    best_selling_products_count: Number(f.best_selling_products_count.value),
    delivery_origin_latitude: f.delivery_origin_latitude.value.trim(),
    delivery_origin_longitude: f.delivery_origin_longitude.value.trim(),
    delivery_cost_per_km: Number(f.delivery_cost_per_km.value),
    delivery_max_distance_km: Number(f.delivery_max_distance_km.value),
    maximum_delivery_time: minutesToDuration(f.maximum_delivery_time.value),
    payment_terms: minutesToDuration(f.payment_terms.value),
    transaction_auto_cancellation_enabled: autoCancellation,
    transaction_auto_cancellation_window_min: autoCancellation ? fromDatetimeLocal(f.transaction_auto_cancellation_window_min.value) : current.transaction_auto_cancellation_window_min,
    transaction_auto_cancellation_window_max: autoCancellation ? fromDatetimeLocal(f.transaction_auto_cancellation_window_max.value) : current.transaction_auto_cancellation_window_max,
    voucher_enabled: f.voucher_enabled.checked,
    gift_enabled: f.gift_enabled.checked,
    points_accumulation_window_in_days: Number(f.points_accumulation_window_in_days.value),
    referral_points_enabled: referral,
    referral_points_minimum_shopping_cost: referral ? Number(f.referral_points_minimum_shopping_cost.value) : current.referral_points_minimum_shopping_cost,
    referrer_points_amount: referral ? Number(f.referrer_points_amount.value) : current.referrer_points_amount,
    referrer_points_slots: referral ? parseSlots(f.referrer_points_slots.value) : current.referrer_points_slots,
    referee_points: referral ? Number(f.referee_points.value) : current.referee_points,
  };
}
