import { request } from '../api.js';
import { navigate } from '../router.js';
import { CODE_DIGITS, codeBoxes, codeBoxesHtml } from '../code-boxes.js';
import { $, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';

export async function renderUnlock(_params, query) {
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-warning"><i class="fa-solid fa-lock"></i></div>
            <h1 class="h4 mt-2 mb-0">Buka kunci akun</h1>
            <p class="text-secondary small mb-0">Masukkan kode ${CODE_DIGITS} digit yang dikirim lewat WhatsApp ke nomor HP akun Anda.</p>
          </div>
          <div id="unlockError"></div>
          <form id="unlockForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            ${codeBoxesHtml('Kode buka kunci')}
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-lock-open me-1"></i>Buka kunci</button>
          </form>
          <div class="text-center mt-3"><a class="small" href="#/login">Kembali ke halaman masuk</a></div>
        </div>
      </div>
    </div>`);

  const form = $('#unlockForm');
  const code = codeBoxes(form);
  if (form.login.value) code.focus(); else form.login.focus();

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const complete = code.check();
    if (!form.login.checkValidity() || !complete) {
      form.classList.add('was-validated');
      if (complete) form.login.focus();
      return;
    }
    const button = form.querySelector('[type=submit]');
    $('#unlockError').innerHTML = '';
    setBusy(button, true);
    try {
      await request('POST', '/v1/seller/users/unlock', {
        auth: false,
        json: { login: form.login.value.trim(), token: btoa(code.code()) },
      });
      navigate(`/login?login=${encodeURIComponent(form.login.value.trim())}`, { replace: true });
      toast('Kunci akun dibuka. Silakan masuk.');
    } catch (error) {
      const message = errorMessage(error);
      $('#unlockError').innerHTML = String(alertBox(message === 'unlock failed'
        ? 'Kode salah, sudah dipakai, atau kedaluwarsa. Periksa pesan WhatsApp terakhir dari kami, atau minta pemilik toko membuka kunci akun Anda.'
        : message));
      code.clear();
    } finally {
      setBusy(button, false);
    }
  });
}
