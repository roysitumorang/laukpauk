import { ApiError } from './api.js';
import { $, html } from './ui.js';

// how often to ask whether the code came from the account's WhatsApp
const POLL_MS = 2000;

// the panel that shows a code for the user to send from the account's WhatsApp; hidden until a code is shown
export function whatsappCodeHtml() {
  return html`
    <div class="whatsapp-code text-center d-none">
      <p class="small mb-2">Kirim kode ini dari WhatsApp nomor HP akun Anda:</p>
      <div class="whatsapp-code-digits mb-3" aria-live="polite"></div>
      <a class="btn btn-success w-100 whatsapp-code-link" target="_blank" rel="noopener">
        <i class="fa-brands fa-whatsapp me-1"></i>Kirim lewat WhatsApp</a>
      <p class="small text-secondary mt-3 mb-0 whatsapp-code-status">
        <span class="spinner-border spinner-border-sm me-1" aria-hidden="true"></span>
        Menunggu pesan WhatsApp Anda. Kode berlaku sampai <span class="whatsapp-code-until"></span>.</p>
    </div>`;
}

// hides the panel in root, which also stops its polling
export function hideWhatsappCode(root) {
  $('.whatsapp-code', root).classList.add('d-none');
}

/**
 * Shows otp ({ code, challenge, whatsapp, expired_at }) in the panel in root and polls until the code came from the
 * account's WhatsApp. poll() asks the backend and answers request()'s { status, data }: 202 means not yet. It
 * resolves with the answer once it isn't 202, with null once the panel is hidden or left, and rejects with the
 * poll's error, or a 410 ApiError once otp expired. A failed connection is just asked again.
 */
export async function waitForWhatsappCode(root, otp, poll) {
  const panel = $('.whatsapp-code', root);
  const until = new Date(otp.expired_at);
  $('.whatsapp-code-digits', panel).textContent = otp.code.replace(/^(\d{3})(\d{3})$/, '$1 $2');
  $('.whatsapp-code-link', panel).href = otp.whatsapp;
  $('.whatsapp-code-until', panel).textContent = until.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  panel.classList.remove('d-none');
  // each code gets its own loop; a newer code shown in the panel ends this one
  const shown = otp.challenge;
  panel.dataset.challenge = shown;
  const showing = () => panel.isConnected && !panel.classList.contains('d-none') && panel.dataset.challenge === shown;
  while (showing()) {
    if (Date.now() >= until.getTime()) throw new ApiError(410, 'code expired');
    try {
      const answer = await poll();
      if (!showing()) return null;
      if (answer.status !== 202) return answer;
    } catch (error) {
      if (error.status !== 0) throw error;
    }
    await new Promise((resolve) => setTimeout(resolve, POLL_MS));
  }
  return null;
}
