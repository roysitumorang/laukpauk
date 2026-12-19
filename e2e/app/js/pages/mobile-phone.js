import { request } from '../api.js';
import { encodePassword, getSession, updateUser } from '../auth.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';
import { hideWhatsappCode, waitForWhatsappCode, whatsappCodeHtml } from '../whatsapp-code.js';

const EXPIRED = 'Kode sudah kedaluwarsa sebelum pesan Anda kami terima. Pastikan dikirim dari nomor HP yang benar, lalu minta kode baru.';

// The signed-in seller's mobile phone: confirming it (a new account, or a number the owner changed, must be confirmed
// before anything else) and changing it, both with a code sent from WhatsApp.
export async function renderMobilePhone(_params, query) {
  const next = query.get('next');
  const user = getSession()?.user ?? {};
  const confirmed = !!user.mobile_phone_confirmed_at;
  mount(html`
    <div class="row justify-content-center py-4">
      <div class="col-lg-6">
        <h1 class="h4 mb-3"><i class="fa-solid fa-mobile-screen me-1"></i>Nomor HP</h1>
        <div id="phoneError"></div>
        <div class="card shadow-sm mb-4">
          <div class="card-body">
            <p class="mb-1">Nomor HP Anda: <strong>${user.mobile_phone ?? '-'}</strong>
              ${confirmed
                ? html`<span class="badge text-bg-success ms-1">Terkonfirmasi</span>`
                : html`<span class="badge text-bg-warning ms-1">Belum dikonfirmasi</span>`}</p>
            ${confirmed ? '' : html`
              <p class="small text-secondary mb-3">Konfirmasi nomor HP ini dengan mengirim kode dari WhatsApp atau Telegram-nya sebelum melanjutkan.</p>
              <button class="btn btn-success" type="button" id="confirmPhone"><i class="fa-solid fa-mobile-screen me-1"></i>Konfirmasi nomor HP</button>
              <div class="mt-3" id="confirmCode">${whatsappCodeHtml()}</div>`}
          </div>
        </div>
        <div class="card shadow-sm">
          <div class="card-body">
            <h2 class="h6">Ganti nomor HP</h2>
            <p class="small text-secondary">Kode dikirim dari WhatsApp atau Telegram nomor HP yang baru untuk mengonfirmasinya.</p>
            <form id="changeForm" novalidate>
              <div class="mb-3">
                <label class="form-label" for="newPhone">Nomor HP baru</label>
                <input class="form-control" id="newPhone" name="mobile_phone" type="tel" inputmode="tel" autocomplete="tel" required>
                <div class="invalid-feedback">Wajib diisi.</div>
              </div>
              <div class="mb-3">
                <label class="form-label" for="currentPassword">Kata sandi saat ini</label>
                <input class="form-control" id="currentPassword" name="current_password" type="password" autocomplete="current-password" required>
                <div class="invalid-feedback">Wajib diisi.</div>
              </div>
              <button class="btn btn-success" type="submit"><i class="fa-solid fa-mobile-screen me-1"></i>Minta kode</button>
            </form>
            <div id="changeCode">
              <p class="small mb-3 d-none" id="changeTo">Nomor baru: <strong id="changeNumber"></strong>
                <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeAgain">Ganti</button></p>
              ${whatsappCodeHtml()}
            </div>
          </div>
        </div>
      </div>
    </div>`);

  const showError = (message) => {
    $('#phoneError').innerHTML = String(alertBox(message));
  };
  const done = (updated, message) => {
    if (updated) updateUser(updated);
    toast(message);
    // the guard sends an unconfirmed seller here; once confirmed, back to where they were going
    navigate(next && next.startsWith('/') && next !== '/mobile_phone' ? next : '/mobile_phone', { replace: true });
  };

  if (!confirmed) {
    const button = $('#confirmPhone');
    const codeRoot = $('#confirmCode');
    button.addEventListener('click', async () => {
      $('#phoneError').innerHTML = '';
      setBusy(button, true);
      let otp;
      try {
        otp = await request('POST', '/v1/seller/users/mobile_phone/confirmation');
      } catch (error) {
        showError(errorMessage(error));
        return;
      } finally {
        setBusy(button, false);
      }
      if (!otp) {
        // already confirmed
        const me = await request('GET', '/v1/seller/users/me').catch(() => null);
        done(me, 'Nomor HP sudah terkonfirmasi.');
        return;
      }
      button.classList.add('d-none');
      try {
        const answer = await waitForWhatsappCode(codeRoot, otp, () => request('POST', '/v1/seller/users/mobile_phone/confirm', {
          json: { challenge: otp.challenge }, withStatus: true,
        }));
        if (answer) done(answer.data, 'Nomor HP dikonfirmasi.');
      } catch (error) {
        button.classList.remove('d-none');
        showError(error.status === 410 || error.status === 422 ? EXPIRED : errorMessage(error));
      }
    });
  }

  const form = $('#changeForm');
  const changeRoot = $('#changeCode');
  const showChangeForm = () => {
    hideWhatsappCode(changeRoot);
    $('#changeTo').classList.add('d-none');
    form.classList.remove('d-none');
    form.mobile_phone.select();
  };
  $('#changeAgain').addEventListener('click', () => {
    $('#phoneError').innerHTML = '';
    showChangeForm();
  });
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    const button = form.querySelector('[type=submit]');
    $('#phoneError').innerHTML = '';
    setBusy(button, true);
    let otp;
    try {
      otp = await request('POST', '/v1/seller/users/mobile_phone/change', {
        json: { mobile_phone: form.mobile_phone.value.trim(), current_password: encodePassword(form.current_password.value) },
      });
    } catch (error) {
      const message = errorMessage(error);
      showError({
        'current_password: invalid': 'Kata sandi saat ini salah.',
        'mobile_phone: is invalid': 'Nomor HP tidak valid.',
        'mobile_phone: is the current one': 'Itu nomor HP Anda saat ini.',
        'mobile_phone: already exists': 'Nomor HP itu sudah dipakai akun lain.',
      }[message] ?? message);
      return;
    } finally {
      setBusy(button, false);
    }
    form.current_password.value = '';
    form.classList.add('d-none');
    $('#changeNumber').textContent = form.mobile_phone.value.trim();
    $('#changeTo').classList.remove('d-none');
    try {
      const answer = await waitForWhatsappCode(changeRoot, otp, () => request('POST', '/v1/seller/users/mobile_phone/change/confirm', {
        json: { challenge: otp.challenge }, withStatus: true,
      }));
      if (answer) done(answer.data, 'Nomor HP diganti dan dikonfirmasi.');
    } catch (error) {
      showChangeForm();
      showError(error.status === 410 ? EXPIRED
        : errorMessage(error) === 'mobile_phone: already exists' ? 'Nomor HP itu sudah dipakai akun lain.' : errorMessage(error));
    }
  });
}
