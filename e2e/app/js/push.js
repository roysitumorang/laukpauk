import { initializeApp } from '../vendor/firebase/firebase-app.js';
import { getMessaging, isSupported, onMessage, onRegistered, register } from '../vendor/firebase/firebase-messaging.js';
import { api } from './api.js';
import { isSignedIn } from './auth.js';
import { toast } from './ui.js';

const FID_KEY = 'laukpauk.seller.fid';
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
      messaging = getMessaging(initializeApp(firebase));
      onRegistered(messaging, (fid) => {
        try { localStorage.setItem(FID_KEY, fid); } catch { /* storage unavailable */ }
        saveTarget(fid);
      });
      onMessage(messaging, ({ notification }) => {
        const text = [notification?.title, notification?.body].filter(Boolean).join(': ');
        if (text) toast(text, 'info');
      });
    }
    // a seller signing in on a browser that is already registered gets its FID too
    try { saveTarget(localStorage.getItem(FID_KEY)); } catch { /* storage unavailable */ }
    const serviceWorkerRegistration = await navigator.serviceWorker.register(
      `firebase-messaging-sw.js?${new URLSearchParams(firebase)}`,
    );
    await register(messaging, { vapidKey, serviceWorkerRegistration });
  } catch (error) {
    console.warn('Push notifications unavailable:', error);
  }
}
