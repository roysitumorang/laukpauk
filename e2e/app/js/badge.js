// The bell badge in the top bar: the signed-in seller's unread notifications (unread_notifications of the profile).
// It is set from each push's data while the app is open, and read from the profile again when the tab gets the
// focus back (pushes can be missed or blocked) and after the seller reads notifications.
import { api } from './api.js';
import { isSignedIn } from './auth.js';
import { $ } from './ui.js';

export function setBadge(count) {
  const badge = $('#inboxBadge');
  if (!badge) return;
  const n = Math.max(0, Number(count) || 0);
  badge.textContent = n > 99 ? '99+' : String(n);
  badge.classList.toggle('d-none', n === 0);
  $('#inboxLink')?.setAttribute('aria-label', n ? `Notifikasi, ${n} belum dibaca` : 'Notifikasi');
}

export async function refreshBadge() {
  if (!isSignedIn()) return;
  const me = await api.get('/v1/seller/users/me').catch(() => null);
  if (me) setBadge(me.unread_notifications);
}

let watching = false;

// Starts reading the badge again whenever the tab comes back into view. Safe to call repeatedly.
export function watchBadge() {
  refreshBadge();
  if (watching) return;
  watching = true;
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') refreshBadge();
  });
  window.addEventListener('focus', refreshBadge);
}
