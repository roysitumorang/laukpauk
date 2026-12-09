import { request } from '../api.js';
import { encodePassword } from '../auth.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';
import { hideWhatsappCode, waitForWhatsappCode, whatsappCodeHtml } from '../whatsapp-code.js';

// Resets a forgotten password: the user types the new one, then sends a code from the account's WhatsApp.
export async function renderPasswordReset(_params, query) {
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-success"><i class="fa-solid fa-key"></i></div>
            <h1 class="h4 mt-2 mb-0">Lupa password</h1>
            <p class="text-secondary small mb-0">Buat password baru, lalu kirim kode dari WhatsApp nomor HP akun Anda.</p>
          </div>
          <div id="resetError"></div>
          <form id="resetForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            <div class="mb-3">
              <label class="form-label" for="password">Password baru</label>
              <input class="form-control" id="password" name="password" type="password" minlength="8" autocomplete="new-password" required>
              <div class="invalid-feedback">Minimal 8 karakter.</div>
            </div>
            <div class="mb-3">
              <label class="form-label" for="passwordConfirmation">Ulangi password baru</label>
              <input class="form-control" id="passwordConfirmation" name="password_confirmation" type="password" autocomplete="new-password" required>
              <div class="invalid-feedback">Harus sama dengan password baru.</div>
            </div>
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-key me-1"></i>Minta kode</button>
          </form>
          <div id="resetCode">
            <p class="small mb-3 d-none" id="resetAccount">Akun: <strong id="resetLogin"></strong>
              <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeAccount">Ganti</button></p>
            ${whatsappCodeHtml()}
          </div>
          <div class="text-center mt-3"><a class="small" href="#/login">Kembali ke halaman masuk</a></div>
        </div>
      </div>
    </div>`);

  const form = $('#resetForm');
  const codeRoot = $('#resetCode');
  (form.login.value ? form.password : form.login).focus();
  const confirmation = form.password_confirmation;
  const matchConfirmation = () => confirmation.setCustomValidity(
    confirmation.value === form.password.value ? '' : 'Harus sama dengan password baru.');
  form.password.addEventListener('input', matchConfirmation);
  confirmation.addEventListener('input', matchConfirmation);
  const showForm = () => {
    hideWhatsappCode(codeRoot);
    $('#resetAccount').classList.add('d-none');
    form.classList.remove('d-none');
    form.login.select();
  };
  $('#changeAccount').addEventListener('click', () => {
    $('#resetError').innerHTML = '';
    showForm();
  });

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    matchConfirmation();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    const login = form.login.value.trim();
    const password = encodePassword(form.password.value);
    const button = form.querySelector('[type=submit]');
    $('#resetError').innerHTML = '';
    setBusy(button, true);
    let otp;
    try {
      otp = await request('POST', '/v1/seller/users/password_reset', { auth: false, json: { login } });
    } catch (error) {
      $('#resetError').innerHTML = String(alertBox(errorMessage(error)));
      return;
    } finally {
      setBusy(button, false);
    }
    form.classList.add('d-none');
    $('#resetLogin').textContent = login;
    $('#resetAccount').classList.remove('d-none');
    try {
      const answer = await waitForWhatsappCode(codeRoot, otp, () => request('POST', '/v1/seller/users/password_reset/confirm', {
        auth: false, json: { login, challenge: otp.challenge, password }, withStatus: true,
      }));
      if (!answer) return;
      navigate(`/login?login=${encodeURIComponent(login)}`, { replace: true });
      toast('Password diganti. Silakan masuk dengan password baru.');
    } catch (error) {
      showForm();
      $('#resetError').innerHTML = String(alertBox(error.status === 410
        ? 'Kode sudah kedaluwarsa sebelum pesan WhatsApp Anda kami terima. Pastikan dikirim dari nomor HP akun, lalu minta kode baru.'
        : errorMessage(error)));
    }
  });
}
