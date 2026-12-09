import { request } from '../api.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';
import { hideWhatsappCode, waitForWhatsappCode, whatsappCodeHtml } from '../whatsapp-code.js';

// Unlocks an account locked after too many failed sign-ins: the user sends a code from the account's WhatsApp.
export async function renderUnlock(_params, query) {
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-warning"><i class="fa-solid fa-lock"></i></div>
            <h1 class="h4 mt-2 mb-0">Buka kunci akun</h1>
            <p class="text-secondary small mb-0">Buka kunci dengan mengirim kode dari WhatsApp nomor HP akun Anda.</p>
          </div>
          <div id="unlockError"></div>
          <form id="unlockForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-lock-open me-1"></i>Minta kode</button>
          </form>
          <div id="unlockCode">
            <p class="small mb-3 d-none" id="unlockAccount">Akun: <strong id="unlockLogin"></strong>
              <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeAccount">Ganti</button></p>
            ${whatsappCodeHtml()}
          </div>
          <div class="text-center mt-3"><a class="small" href="#/login">Kembali ke halaman masuk</a></div>
        </div>
      </div>
    </div>`);

  const form = $('#unlockForm');
  const codeRoot = $('#unlockCode');
  form.login.focus();
  const showForm = () => {
    hideWhatsappCode(codeRoot);
    $('#unlockAccount').classList.add('d-none');
    form.classList.remove('d-none');
    form.login.select();
  };
  $('#changeAccount').addEventListener('click', () => {
    $('#unlockError').innerHTML = '';
    showForm();
  });

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    const login = form.login.value.trim();
    const button = form.querySelector('[type=submit]');
    $('#unlockError').innerHTML = '';
    setBusy(button, true);
    let otp;
    try {
      otp = await request('POST', '/v1/seller/users/unlock/request', { auth: false, json: { login } });
    } catch (error) {
      $('#unlockError').innerHTML = String(alertBox(errorMessage(error)));
      return;
    } finally {
      setBusy(button, false);
    }
    form.classList.add('d-none');
    $('#unlockLogin').textContent = login;
    $('#unlockAccount').classList.remove('d-none');
    try {
      const answer = await waitForWhatsappCode(codeRoot, otp, () => request('POST', '/v1/seller/users/unlock', {
        auth: false, json: { login, challenge: otp.challenge }, withStatus: true,
      }));
      if (!answer) return;
      navigate(`/login?login=${encodeURIComponent(login)}`, { replace: true });
      toast('Kunci akun dibuka. Silakan masuk.');
    } catch (error) {
      showForm();
      $('#unlockError').innerHTML = String(alertBox(error.status === 410
        ? 'Kode sudah kedaluwarsa sebelum pesan WhatsApp Anda kami terima. Pastikan dikirim dari nomor HP akun, lalu minta kode baru.'
        : errorMessage(error)));
    }
  });
}
