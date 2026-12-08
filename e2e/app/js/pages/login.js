import { request } from '../api.js';
import { encodePassword, saveSession } from '../auth.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy } from '../ui.js';

export async function renderLogin(_params, query) {
  const next = query.get('next');
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-success"><i class="fa-solid fa-store"></i></div>
            <h1 class="h4 mt-2 mb-0">Laukpauk Seller</h1>
            <p class="text-secondary small">Masuk untuk mengelola toko</p>
          </div>
          <div id="loginError"></div>
          <form id="loginForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            <div class="mb-3">
              <label class="form-label" for="password">Password</label>
              <div class="input-group has-validation">
                <input class="form-control" id="password" name="password" type="password" autocomplete="current-password" required>
                <button class="btn btn-outline-secondary" type="button" id="togglePassword" aria-label="Tampilkan password">
                  <i class="fa-solid fa-eye"></i></button>
                <div class="invalid-feedback">Wajib diisi.</div>
              </div>
            </div>
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-right-to-bracket me-1"></i>Masuk</button>
          </form>
          <div class="text-center mt-3"><a class="small" id="forgotPassword" href="#/password_reset">Lupa password?</a></div>
        </div>
      </div>
    </div>`);

  const form = $('#loginForm');
  const password = $('#password');
  $('#togglePassword').addEventListener('click', (event) => {
    const show = password.type === 'password';
    password.type = show ? 'text' : 'password';
    event.currentTarget.innerHTML = show ? '<i class="fa-solid fa-eye-slash"></i>' : '<i class="fa-solid fa-eye"></i>';
    event.currentTarget.setAttribute('aria-label', show ? 'Sembunyikan password' : 'Tampilkan password');
  });
  (form.login.value ? password : form.login).focus();
  // carries the typed login over to the password reset page
  $('#forgotPassword').addEventListener('click', (event) => {
    event.preventDefault();
    const login = form.login.value.trim();
    navigate(login ? `/password_reset?login=${encodeURIComponent(login)}` : '/password_reset');
  });

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    const button = form.querySelector('[type=submit]');
    $('#loginError').innerHTML = '';
    setBusy(button, true);
    try {
      const data = await request('POST', '/v1/seller/users/sign_in', {
        auth: false,
        json: { login: form.login.value.trim(), password: encodePassword(form.password.value) },
      });
      saveSession(data);
      navigate(next && next.startsWith('/') ? next : '/transactions', { replace: true });
    } catch (error) {
      const message = errorMessage(error);
      const unlockUrl = `#/unlock?login=${encodeURIComponent(form.login.value.trim())}`;
      $('#loginError').innerHTML = String(message === 'your account has been locked due to too many failed attempts'
        ? alertBox(html`Akun Anda terkunci karena terlalu banyak percobaan masuk yang gagal.
            <a class="alert-link" href="${unlockUrl}">Masukkan kode dari WhatsApp</a> untuk membukanya.`, 'warning')
        : alertBox(message === 'you have one more attempt before your account is locked'
          ? 'Username atau password salah. Satu kali lagi gagal, akun Anda akan terkunci.'
          : message));
      password.select();
    } finally {
      setBusy(button, false);
    }
  });
}
