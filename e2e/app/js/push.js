import { initializeApp } from '../vendor/firebase/firebase-app.js';
import { deleteInstallations, getId, getInstallations } from '../vendor/firebase/firebase-installations.js';
import { getMessaging, isSupported, onMessage, onRegistered, register } from '../vendor/firebase/firebase-messaging.js';
import { api } from './api.js';
import { isSignedIn } from './auth.js';
import { setBadge } from './badge.js';
import { html, toast } from './ui.js';

let app;
let messaging;

function saveTarget(fid) {
  if (!fid || !isSignedIn()) return;
  api.post('/v1/seller/notification_targets', { fid }).catch(() => {});
}

// Registers this browser with Firebase Cloud Messaging and sends its Firebase
// Installation ID (FID) to the backend, so the seller receives push notifications.
export async function startPush() {
  const { firebase, vapidKey } = window.APP_CONFIG ?? {};
  if (!firebase || !vapidKey || !isSignedIn()) return;
  try {
    if (!('Notification' in window) || !('serviceWorker' in navigator) || !(await isSupported())) return;
    if (Notification.permission === 'default') await Notification.requestPermission();
    if (Notification.permission !== 'granted') return;
    if (!messaging) {
      app = initializeApp(firebase);
      messaging = getMessaging(app);
      onRegistered(messaging, saveTarget);
      // while the app is open: a toast, which opens the notification's page when it has a link (e.g. "/transactions/<id>")
      onMessage(messaging, ({ notification, data }) => {
        // every backend push carries the seller's unread_notifications: the bell badge follows
        if (data?.unread_notifications !== undefined) setBadge(data.unread_notifications);
        const text = [notification?.title, notification?.body].filter(Boolean).join(': ');
        if (!text) return;
        toast(data?.link?.startsWith('/') ? html`<a class="link-light" href="#${data.link}">${text}</a>` : text, 'info');
      });
    }
    saveTarget(await getId(getInstallations(app)));
    await navigator.serviceWorker.register(`firebase-messaging-sw.js?${new URLSearchParams(firebase)}`);
    const serviceWorkerRegistration = await navigator.serviceWorker.ready;
    await register(messaging, { vapidKey, serviceWorkerRegistration });
  } catch (error) {
    console.warn('Push notifications unavailable:', error);
  }
}

// The backend refused the session: its notification target can't be removed without a JWT, so this browser's
// FID is deleted instead and the old session's pushes stop reaching it (the next sign-in registers a new one).
export async function forgetPush() {
  if (!app) return;
  try {
    await deleteInstallations(getInstallations(app));
  } catch (error) {
    console.warn('Push notifications: installation not deleted:', error);
  }
}

// Before sign-out: removes this browser's FID from the signed-in seller's notification targets.
export async function stopPush() {
  if (!app || !isSignedIn()) return;
  try {
    const fid = await getId(getInstallations(app));
    if (fid) await api.del(`/v1/seller/notification_targets/${encodeURIComponent(fid)}`);
  } catch (error) {
    console.warn('Push notifications: target not removed:', error);
  }
}
