import { request } from '../api.js';
import { encodePassword, saveSession } from '../auth.js';
import { CODE_DIGITS, codeBoxes, codeBoxesHtml } from '../code-boxes.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';

// seconds before another sign-in code can be asked for; the backend keeps a code younger than its own interval
const RESEND_SECONDS = 60;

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
          <form id="otpForm" class="d-none" novalidate>
            <p class="small mb-3">Masukkan kode ${CODE_DIGITS} digit yang dikirim lewat WhatsApp ke nomor HP akun
              <strong id="otpLogin"></strong>.
              <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeAccount">Ganti</button></p>
            ${codeBoxesHtml('Kode masuk')}
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-right-to-bracket me-1"></i>Masuk</button>
            <div class="text-center mt-2">
              <button class="btn btn-link btn-sm" type="button" id="resendOtp" disabled></button>
            </div>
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

  const otpForm = $('#otpForm');
  const resend = $('#resendOtp');
  const code = codeBoxes(otpForm);
  let timer;
  const countdown = () => {
    clearInterval(timer);
    let left = RESEND_SECONDS;
    const tick = () => {
      // stops once the page is left
      if (!resend.isConnected) return clearInterval(timer);
      resend.disabled = left > 0;
      resend.textContent = left > 0 ? `Kirim ulang kode dalam ${left} detik` : 'Kirim ulang kode';
      if (left-- <= 0) clearInterval(timer);
    };
    tick();
    timer = setInterval(tick, 1000);
  };
  const showError = (message, { otp = false } = {}) => {
    const unlockUrl = `#/unlock?login=${encodeURIComponent(form.login.value.trim())}`;
    $('#loginError').innerHTML = String(message === 'your account has been locked due to too many failed attempts'
      ? alertBox(html`Akun Anda terkunci karena terlalu banyak percobaan masuk yang gagal.
          <a class="alert-link" href="${unlockUrl}">Masukkan kode dari WhatsApp</a> untuk membukanya.`, 'warning')
      : alertBox(message === 'you have one more attempt before your account is locked'
        ? `${otp ? 'Kode' : 'Username atau password'} salah. Satu kali lagi gagal, akun Anda akan terkunci.`
        : message === 'login otp failed'
          ? 'Kode salah, sudah dipakai, atau kedaluwarsa. Periksa pesan WhatsApp terakhir dari kami, atau kirim ulang kode.'
          : message));
  };
  // signs in, with the WhatsApp code when otp is given; answers false when the backend asks for a code (202)
  const signIn = async (otp) => {
    const json = { login: form.login.value.trim(), password: encodePassword(form.password.value) };
    if (otp) json.otp = btoa(otp);
    const data = await request('POST', '/v1/seller/users/sign_in', { auth: false, json });
    if (!data) return false;
    clearInterval(timer);
    saveSession(data);
    navigate(next && next.startsWith('/') ? next : '/transactions', { replace: true });
    return true;
  };
  const backToPassword = () => {
    clearInterval(timer);
    otpForm.classList.add('d-none');
    form.classList.remove('d-none');
    $('#forgotPassword').parentElement.classList.remove('d-none');
    password.select();
  };
  $('#changeAccount').addEventListener('click', () => {
    $('#loginError').innerHTML = '';
    form.password.value = '';
    backToPassword();
    form.login.select();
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
      if (!await signIn()) {
        // the setting asks for a WhatsApp code: the password stays in the hidden form for the next step
        $('#otpLogin').textContent = form.login.value.trim();
        form.classList.add('d-none');
        $('#forgotPassword').parentElement.classList.add('d-none');
        otpForm.classList.remove('d-none');
        otpForm.classList.remove('was-validated');
        code.clear();
        countdown();
      }
    } catch (error) {
      showError(errorMessage(error));
      password.select();
    } finally {
      setBusy(button, false);
    }
  });

  otpForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!code.check()) {
      otpForm.classList.add('was-validated');
      return;
    }
    const button = otpForm.querySelector('[type=submit]');
    $('#loginError').innerHTML = '';
    setBusy(button, true);
    try {
      await signIn(code.code());
    } catch (error) {
      const message = errorMessage(error);
      showError(message, { otp: true });
      if (message === 'your account has been locked due to too many failed attempts' || message === 'login failed') {
        backToPassword();
      } else {
        code.clear();
      }
    } finally {
      setBusy(button, false);
    }
  });

  resend.addEventListener('click', async () => {
    $('#loginError').innerHTML = '';
    setBusy(resend, true);
    try {
      await signIn();
      code.clear();
      toast('Kode baru dikirim lewat WhatsApp.');
      countdown();
    } catch (error) {
      showError(errorMessage(error));
    } finally {
      setBusy(resend, false);
    }
  });
}
