import { request } from '../api.js';
import { navigate } from '../router.js';
import { $, $$, alertBox, errorMessage, html, mount, setBusy, toast } from '../ui.js';

const DIGITS = 6;

export async function renderUnlock(_params, query) {
  mount(html`
    <div class="d-flex justify-content-center align-items-center py-5">
      <div class="card shadow-sm w-100 login-card">
        <div class="card-body p-4">
          <div class="text-center mb-4">
            <div class="display-6 text-warning"><i class="fa-solid fa-lock"></i></div>
            <h1 class="h4 mt-2 mb-0">Buka kunci akun</h1>
            <p class="text-secondary small mb-0">Masukkan kode ${DIGITS} digit yang dikirim lewat WhatsApp ke nomor HP akun Anda.</p>
          </div>
          <div id="unlockError"></div>
          <form id="unlockForm" novalidate>
            <div class="mb-3">
              <label class="form-label" for="login">Username, email, atau nomor HP</label>
              <input class="form-control" id="login" name="login" autocomplete="username" value="${query.get('login') ?? ''}" required>
              <div class="invalid-feedback">Wajib diisi.</div>
            </div>
            <fieldset class="mb-3">
              <legend class="form-label fs-6">Kode buka kunci</legend>
              <div class="code-boxes" id="codeBoxes">
                ${Array.from({ length: DIGITS }, (_, i) => html`<input class="form-control code-box" type="text" inputmode="numeric"
                  pattern="[0-9]" maxlength="${DIGITS}" autocomplete="${i === 0 ? 'one-time-code' : 'off'}"
                  aria-label="Digit ${i + 1} dari ${DIGITS}" required>`)}
              </div>
              <div class="text-danger small mt-1 d-none" id="codeFeedback">Isi ke-${DIGITS} digit kode.</div>
            </fieldset>
            <button class="btn btn-success w-100" type="submit"><i class="fa-solid fa-lock-open me-1"></i>Buka kunci</button>
          </form>
          <div class="text-center mt-3"><a class="small" href="#/login">Kembali ke halaman masuk</a></div>
        </div>
      </div>
    </div>`);

  const form = $('#unlockForm');
  const boxes = $$('.code-box', form);
  const code = () => boxes.map((box) => box.value).join('');
  // puts digits into the boxes from the given one on, for typing, pasting or a code autofilled into one box
  const fill = (start, text) => {
    const digits = text.replace(/\D/g, '').slice(0, DIGITS - start);
    digits.split('').forEach((digit, i) => { boxes[start + i].value = digit; });
    boxes[Math.min(start + digits.length, DIGITS - 1)].focus();
    $('#codeFeedback').classList.add('d-none');
  };
  boxes.forEach((box, i) => {
    box.addEventListener('input', () => {
      const value = box.value;
      box.value = '';
      fill(i, value);
    });
    box.addEventListener('paste', (event) => {
      event.preventDefault();
      fill(i, event.clipboardData.getData('text'));
    });
    box.addEventListener('keydown', (event) => {
      if (event.key === 'Backspace' && !box.value && i > 0) {
        event.preventDefault();
        boxes[i - 1].value = '';
        boxes[i - 1].focus();
      } else if (event.key === 'ArrowLeft' && i > 0) {
        event.preventDefault();
        boxes[i - 1].focus();
      } else if (event.key === 'ArrowRight' && i < DIGITS - 1) {
        event.preventDefault();
        boxes[i + 1].focus();
      }
    });
    box.addEventListener('focus', () => box.select());
  });
  (form.login.value ? boxes[0] : form.login).focus();

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const complete = code().length === DIGITS;
    $('#codeFeedback').classList.toggle('d-none', complete);
    if (!form.login.checkValidity() || !complete) {
      form.classList.add('was-validated');
      if (!complete) boxes.find((box) => !box.value).focus();
      return;
    }
    const button = form.querySelector('[type=submit]');
    $('#unlockError').innerHTML = '';
    setBusy(button, true);
    try {
      await request('POST', '/v1/seller/users/unlock', {
        auth: false,
        json: { login: form.login.value.trim(), token: btoa(code()) },
      });
      navigate(`/login?login=${encodeURIComponent(form.login.value.trim())}`, { replace: true });
      toast('Kunci akun dibuka. Silakan masuk.');
    } catch (error) {
      const message = errorMessage(error);
      $('#unlockError').innerHTML = String(alertBox(message === 'unlock failed'
        ? 'Kode salah, sudah dipakai, atau kedaluwarsa. Periksa pesan WhatsApp terakhir dari kami, atau minta pemilik toko membuka kunci akun Anda.'
        : message));
      for (const box of boxes) box.value = '';
      boxes[0].focus();
    } finally {
      setBusy(button, false);
    }
  });
}
