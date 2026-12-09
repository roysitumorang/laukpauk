import { request } from '../api.js';
import { encodePassword, saveSession } from '../auth.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy } from '../ui.js';
import { hideWhatsappCode, waitForWhatsappCode, whatsappCodeHtml } from '../whatsapp-code.js';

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
          <div id="otpStep">
            <p class="small mb-3 d-none" id="otpAccount">Akun: <strong id="otpLogin"></strong>
              <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeAccount">Ganti</button></p>
            ${whatsappCodeHtml()}
            <div class="text-center mt-2 d-none" id="newOtp">
              <button class="btn btn-outline-success w-100" type="button" id="newOtpButton">Minta kode baru</button>
            </div>
          </div>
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

  const otpStep = $('#otpStep');
  const showError = (message) => {
    const unlockUrl = `#/unlock?login=${encodeURIComponent(form.login.value.trim())}`;
    $('#loginError').innerHTML = String(message === 'your account has been locked due to too many failed attempts'
      ? alertBox(html`Akun Anda terkunci karena terlalu banyak percobaan masuk yang gagal.
          <a class="alert-link" href="${unlockUrl}">Buka kunci lewat WhatsApp</a>.`, 'warning')
      : alertBox(message === 'you have one more attempt before your account is locked'
        ? 'Username atau password salah. Satu kali lagi gagal, akun Anda akan terkunci.'
        : message));
  };
  const showPassword = () => {
    hideWhatsappCode(otpStep);
    $('#otpAccount').classList.add('d-none');
    $('#newOtp').classList.add('d-none');
    form.classList.remove('d-none');
    $('#forgotPassword').parentElement.classList.remove('d-none');
    password.select();
  };
  const finish = (data) => {
    saveSession(data);
    navigate(next && next.startsWith('/') ? next : '/transactions', { replace: true });
  };
  // with setting otp_required_for_login on, a right password answers 202 with a code to send from the account's
  // WhatsApp, and sign_in/whatsapp answers the session once it came
  const waitForCode = async (login, otp) => {
    form.classList.add('d-none');
    $('#forgotPassword').parentElement.classList.add('d-none');
    $('#newOtp').classList.add('d-none');
    $('#otpLogin').textContent = login;
    $('#otpAccount').classList.remove('d-none');
    try {
      const answer = await waitForWhatsappCode(otpStep, otp, () => request('POST', '/v1/seller/users/sign_in/whatsapp', {
        auth: false, json: { login, challenge: otp.challenge }, withStatus: true,
      }));
      if (answer) finish(answer.data);
    } catch (error) {
      if (error.status === 410 || error.status === 422) {
        hideWhatsappCode(otpStep);
        $('#newOtp').classList.remove('d-none');
        $('#loginError').innerHTML = String(alertBox('Kode sudah kedaluwarsa sebelum pesan WhatsApp Anda kami terima. Pastikan dikirim dari nomor HP akun, lalu minta kode baru.'));
      } else {
        showPassword();
        showError(errorMessage(error));
      }
    }
  };
  const signIn = async (button) => {
    $('#loginError').innerHTML = '';
    setBusy(button, true);
    let answer;
    try {
      answer = await request('POST', '/v1/seller/users/sign_in', {
        auth: false,
        json: { login: form.login.value.trim(), password: encodePassword(form.password.value) },
        withStatus: true,
      });
    } catch (error) {
      showPassword();
      showError(errorMessage(error));
      return;
    } finally {
      setBusy(button, false);
    }
    if (answer.status === 202) {
      waitForCode(form.login.value.trim(), answer.data);
    } else {
      finish(answer.data);
    }
  };
  $('#changeAccount').addEventListener('click', () => {
    $('#loginError').innerHTML = '';
    form.password.value = '';
    showPassword();
    form.login.select();
  });
  $('#newOtpButton').addEventListener('click', (event) => signIn(event.currentTarget));

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    await signIn(form.querySelector('[type=submit]'));
  });
}
