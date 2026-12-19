import { ApiError, apiUrl } from './api.js';
import { $, html, toast } from './ui.js';

// how often to ask whether the code came from the account's WhatsApp (or Telegram) when its event stream can't be
// opened, and while it is open (the stream says at once when the code came; asking now and then covers a lost event)
const POLL_MS = 2000;
const STREAM_POLL_MS = 15000;

// codeEvents opens the code's event stream (GET /v1/events/codes/:challenge): wait(ms) resolves after ms, or at once
// when the stream says the code is no longer waiting; live tells whether the stream is open. A backend without it
// (404) or a browser without EventSource leaves it closed, so the panel just asks every POLL_MS.
function codeEvents(challenge) {
  let wake = null;
  let live = false;
  let source = null;
  if (window.EventSource) {
    source = new EventSource(apiUrl(`/v1/events/codes/${encodeURIComponent(challenge)}`));
    source.onopen = () => { live = true; };
    source.onerror = () => { live = false; };
    source.addEventListener('code', (event) => {
      live = true;
      let state = 'waiting';
      try { state = JSON.parse(event.data).state; } catch { /* asked anyway below */ }
      if (state !== 'waiting') {
        source.close();
        live = false;
        wake?.();
      }
    });
  }
  return {
    get live() { return live; },
    wait(ms) {
      return new Promise((resolve) => {
        const timer = setTimeout(() => { wake = null; resolve(); }, ms);
        wake = () => { clearTimeout(timer); wake = null; resolve(); };
      });
    },
    close() { source?.close(); },
  };
}

// the app a code is sent from: the backend's channel (MESSAGING_CHANNEL), WhatsApp unless it says telegram
const MESSAGING_APPS = {
  whatsapp: { name: 'WhatsApp', icon: 'fa-whatsapp', button: 'btn-success' },
  telegram: { name: 'Telegram', icon: 'fa-telegram', button: 'btn-primary' },
};

// the panel that shows a code for the user to send from the account's WhatsApp or Telegram; hidden until a code is
// shown, which also names the app
export function whatsappCodeHtml() {
  return html`
    <div class="whatsapp-code text-center d-none">
      <p class="small mb-2">Kirim kode ini dari <span class="messaging-app">WhatsApp</span> nomor HP akun Anda:</p>
      <div class="whatsapp-code-digits mb-3" aria-live="polite"></div>
      <a class="btn btn-success w-100 whatsapp-code-link" target="_blank" rel="noopener">
        <i class="fa-brands fa-whatsapp me-1 messaging-app-icon"></i>Kirim lewat <span class="messaging-app">WhatsApp</span></a>
      <p class="small text-secondary mt-3 mb-0 whatsapp-code-status">
        <span class="spinner-border spinner-border-sm me-1" aria-hidden="true"></span>
        Menunggu pesan <span class="messaging-app">WhatsApp</span> Anda. Kode berlaku sampai <span class="whatsapp-code-until"></span>.</p>
    </div>`;
}

// hides the panel in root, which also stops its polling
export function hideWhatsappCode(root) {
  $('.whatsapp-code', root).classList.add('d-none');
}

/**
 * Shows otp ({ code, challenge, channel, link, expired_at }) in the panel in root and polls until the code came from
 * the account's WhatsApp or Telegram (channel; an older backend answers only whatsapp, the link). poll() asks the backend and answers request()'s { status, data }: 202 means not yet. It
 * resolves with the answer once it isn't 202, with null once the panel is hidden or left, and rejects with the
 * poll's error, or a 410 ApiError once otp expired. A failed connection is just asked again.
 */
export async function waitForWhatsappCode(root, otp, poll) {
  const panel = $('.whatsapp-code', root);
  const until = new Date(otp.expired_at);
  $('.whatsapp-code-digits', panel).textContent = otp.code.replace(/^(\d{3})(\d{3})$/, '$1 $2');
  const app = MESSAGING_APPS[otp.channel] ?? MESSAGING_APPS.whatsapp;
  const link = $('.whatsapp-code-link', panel);
  link.href = otp.link ?? otp.whatsapp;
  link.classList.remove(...Object.values(MESSAGING_APPS).map((a) => a.button));
  link.classList.add(app.button);
  const icon = $('.messaging-app-icon', panel);
  icon.classList.remove(...Object.values(MESSAGING_APPS).map((a) => a.icon));
  icon.classList.add(app.icon);
  for (const name of panel.querySelectorAll('.messaging-app')) name.textContent = app.name;
  // Telegram: the code is copied too, to paste in the chat when Telegram drops it from the link
  link.onclick = otp.channel === 'telegram'
    ? () => {
      navigator.clipboard?.writeText(otp.code).then(
        () => toast('Kode disalin. Jika bot tidak membalas, tempel kodenya di chat.'),
        () => {},
      );
    }
    : null;
  $('.whatsapp-code-until', panel).textContent = until.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  panel.classList.remove('d-none');
  // each code gets its own loop; a newer code shown in the panel ends this one
  const shown = otp.challenge;
  panel.dataset.challenge = shown;
  const showing = () => panel.isConnected && !panel.classList.contains('d-none') && panel.dataset.challenge === shown;
  const events = codeEvents(shown);
  try {
    while (showing()) {
      if (Date.now() >= until.getTime()) throw new ApiError(410, 'code expired');
      try {
        const answer = await poll();
        if (!showing()) return null;
        if (answer.status !== 202) return answer;
      } catch (error) {
        if (error.status !== 0) throw error;
      }
      // not past the code's expiry, which is told at once
      await events.wait(Math.max(0, Math.min(events.live ? STREAM_POLL_MS : POLL_MS, until.getTime() - Date.now())));
    }
    return null;
  } finally {
    events.close();
  }
}
