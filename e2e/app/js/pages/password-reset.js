import { request } from '../api.js';
import { encodePassword } from '../auth.js';
import { CODE_DIGITS, codeBoxes, codeBoxesHtml } from '../code-boxes.js';
import { navigate } from '../router.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';

// seconds before another code can be asked for; the backend ignores asks sooner than its own interval
const RESEND_SECONDS = 60;

export async function renderPasswordReset(_params, query) {
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-success"><i class="fa-solid fa-key"></i></div>
            <h1 class="h4 mt-2 mb-0">Lupa password</h1>
            <p class="text-secondary small mb-0" id="resetNote">Kami kirim kode ${CODE_DIGITS} digit lewat WhatsApp ke nomor HP akun Anda.</p>
          </div>
          <div id="resetError"></div>
          <form id="requestForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            <button class="btn btn-success w-100" type="submit"><i class="fa-brands fa-whatsapp me-1"></i>Kirim kode</button>
          </form>
          <form id="resetForm" class="d-none" novalidate>
            <p class="small mb-3">Akun: <strong id="resetLogin"></strong>
              <button class="btn btn-link btn-sm p-0 align-baseline ms-1" type="button" id="changeLogin">Ganti</button></p>
            ${codeBoxesHtml('Kode dari WhatsApp')}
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
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-floppy-disk me-1"></i>Simpan password baru</button>
            <div class="text-center mt-2">
              <button class="btn btn-link btn-sm" type="button" id="resend" disabled></button>
            </div>
          </form>
          <div class="text-center mt-3"><a class="small" href="#/login">Kembali ke halaman masuk</a></div>
        </div>
      </div>
    </div>`);

  const requestForm = $('#requestForm');
  const resetForm = $('#resetForm');
  const resend = $('#resend');
  const code = codeBoxes(resetForm);
  let login = '';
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
  const sendCode = async (button) => {
    $('#resetError').innerHTML = '';
    setBusy(button, true);
    try {
      await request('POST', '/v1/seller/users/password_reset', { auth: false, json: { login } });
      return true;
    } catch (error) {
      $('#resetError').innerHTML = String(alertBox(errorMessage(error)));
      return false;
    } finally {
      setBusy(button, false);
    }
  };
  requestForm.login.focus();

  requestForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!requestForm.checkValidity()) {
      requestForm.classList.add('was-validated');
      return;
    }
    login = requestForm.login.value.trim();
    if (!await sendCode(requestForm.querySelector('[type=submit]'))) return;
    $('#resetLogin').textContent = login;
    $('#resetNote').textContent = `Bila akun ini ada, kode ${CODE_DIGITS} digit sudah dikirim lewat WhatsApp ke nomor HP-nya.`;
    requestForm.classList.add('d-none');
    resetForm.classList.remove('d-none');
    code.focus();
    countdown();
  });

  $('#changeLogin').addEventListener('click', () => {
    clearInterval(timer);
    resetForm.classList.add('d-none');
    resetForm.classList.remove('was-validated');
    requestForm.classList.remove('d-none');
    $('#resetError').innerHTML = '';
    $('#resetNote').textContent = `Kami kirim kode ${CODE_DIGITS} digit lewat WhatsApp ke nomor HP akun Anda.`;
    requestForm.login.select();
  });

  resend.addEventListener('click', async () => {
    if (await sendCode(resend)) {
      code.clear();
      toast('Kode baru dikirim lewat WhatsApp.');
      countdown();
    }
  });

  const confirmation = resetForm.password_confirmation;
  const matchConfirmation = () => confirmation.setCustomValidity(
    confirmation.value === resetForm.password.value ? '' : 'Harus sama dengan password baru.');
  resetForm.password.addEventListener('input', matchConfirmation);
  confirmation.addEventListener('input', matchConfirmation);

  resetForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    matchConfirmation();
    const complete = code.check();
    if (!resetForm.password.checkValidity() || !confirmation.checkValidity() || !complete) {
      resetForm.classList.add('was-validated');
      if (complete) (resetForm.password.checkValidity() ? confirmation : resetForm.password).focus();
      return;
    }
    const button = resetForm.querySelector('[type=submit]');
    $('#resetError').innerHTML = '';
    setBusy(button, true);
    try {
      await request('POST', '/v1/seller/users/password_reset/confirm', {
        auth: false,
        json: { login, token: btoa(code.code()), password: encodePassword(resetForm.password.value) },
      });
      clearInterval(timer);
      navigate(`/login?login=${encodeURIComponent(login)}`, { replace: true });
      toast('Password diganti. Silakan masuk dengan password baru.');
    } catch (error) {
      const message = errorMessage(error);
      $('#resetError').innerHTML = String(alertBox(message === 'password reset failed'
        ? 'Kode salah, sudah dipakai, atau kedaluwarsa. Periksa pesan WhatsApp terakhir dari kami, atau kirim ulang kode.'
        : message));
      code.clear();
    } finally {
      setBusy(button, false);
    }
  });
}
